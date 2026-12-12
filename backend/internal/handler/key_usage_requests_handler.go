package handler

import (
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/pkg/pagination"
	"github.com/Wei-Shaw/sub2api/internal/pkg/timezone"
	"github.com/Wei-Shaw/sub2api/internal/pkg/usagestats"
	middleware2 "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
)

const (
	keyUsageRequestsDefaultPageSize = 20
	keyUsageRequestsMaxPageSize     = 100
)

// KeyUsageRequestsHandler serves GET /v1/usage/requests: the caller API key's
// own request records, each matched against synced upstream provenance records.
type KeyUsageRequestsHandler struct {
	usageService      *service.UsageService
	provenanceService *service.ProvenanceRequestService
}

// NewKeyUsageRequestsHandler builds the handler.
func NewKeyUsageRequestsHandler(usageService *service.UsageService, provenanceService *service.ProvenanceRequestService) *KeyUsageRequestsHandler {
	return &KeyUsageRequestsHandler{usageService: usageService, provenanceService: provenanceService}
}

// KeyUsageRequestItem is one row in the response.
type KeyUsageRequestItem struct {
	ID                  int64                   `json:"id"`
	RequestID           string                  `json:"request_id"`
	CreatedAt           time.Time               `json:"created_at"`
	Model               string                  `json:"model"`
	Stream              bool                    `json:"stream"`
	InputTokens         int                     `json:"input_tokens"`
	OutputTokens        int                     `json:"output_tokens"`
	CacheCreationTokens int                     `json:"cache_creation_tokens"`
	CacheReadTokens     int                     `json:"cache_read_tokens"`
	TotalTokens         int                     `json:"total_tokens"`
	Cost                float64                 `json:"cost"` // 标准费用（按标准价计算，未乘倍率）
	ActualCost          float64                 `json:"actual_cost"`
	DurationMs          *int                    `json:"duration_ms"`
	Provenance          service.ProvenanceMatch `json:"provenance"`
}

// List handles GET /v1/usage/requests.
func (h *KeyUsageRequestsHandler) List(c *gin.Context) {
	apiKey, ok := middleware2.GetAPIKeyFromContext(c)
	if !ok {
		keyUsageRequestsError(c, http.StatusUnauthorized, "authentication_error", "Invalid API key")
		return
	}
	if h.usageService == nil {
		keyUsageRequestsError(c, http.StatusServiceUnavailable, "api_error", "usage service unavailable")
		return
	}

	page, pageSize, ok := parseKeyUsageRequestsPaging(c)
	if !ok {
		keyUsageRequestsError(c, http.StatusBadRequest, "invalid_request_error",
			"Invalid page or page_size (page >= 1, 1 <= page_size <= 100)")
		return
	}
	startTime, endTime, ok := parseKeyUsageRequestsRange(c)
	if !ok {
		keyUsageRequestsError(c, http.StatusBadRequest, "invalid_request_error",
			"Invalid start_date / end_date (YYYY-MM-DD) or timezone")
		return
	}

	ctx := c.Request.Context()
	logs, result, err := h.usageService.ListWithFilters(ctx,
		pagination.PaginationParams{Page: page, PageSize: pageSize, SortBy: "created_at", SortOrder: "desc"},
		usagestats.UsageLogFilters{APIKeyID: apiKey.ID, StartTime: startTime, EndTime: endTime, ExactTotal: true},
	)
	if err != nil {
		keyUsageRequestsError(c, http.StatusInternalServerError, "api_error", "failed to load request records")
		return
	}

	matches, asOf, err := h.provenanceService.MatchUsageLogs(ctx, logs)
	if err != nil {
		// Records still render; provenance is shown as pending rather than wrong.
		matches = map[int64]service.ProvenanceMatch{}
		for _, l := range logs {
			matches[l.ID] = service.ProvenanceMatch{Status: service.ProvenanceMatchPending}
		}
	}

	items := make([]KeyUsageRequestItem, 0, len(logs))
	for _, l := range logs {
		model := l.RequestedModel
		if strings.TrimSpace(model) == "" {
			model = l.Model
		}
		items = append(items, KeyUsageRequestItem{
			ID:                  l.ID,
			RequestID:           l.RequestID,
			CreatedAt:           l.CreatedAt,
			Model:               model,
			Stream:              l.Stream,
			InputTokens:         l.InputTokens,
			OutputTokens:        l.OutputTokens,
			CacheCreationTokens: l.CacheCreationTokens,
			CacheReadTokens:     l.CacheReadTokens,
			TotalTokens:         l.InputTokens + l.OutputTokens + l.CacheCreationTokens + l.CacheReadTokens,
			Cost:                l.TotalCost,
			ActualCost:          l.ActualCost,
			DurationMs:          l.DurationMs,
			Provenance:          matches[l.ID],
		})
	}

	resp := gin.H{
		"items":     items,
		"page":      page,
		"page_size": pageSize,
		"total":     int64(0),
		"pages":     0,
		"provenance": gin.H{
			"enabled": h.provenanceService.Enabled(),
			"as_of":   asOf,
		},
	}
	if result != nil {
		resp["total"] = result.Total
		resp["pages"] = result.Pages
	}
	c.JSON(http.StatusOK, resp)
}

func parseKeyUsageRequestsPaging(c *gin.Context) (int, int, bool) {
	page, pageSize := 1, keyUsageRequestsDefaultPageSize
	if raw := strings.TrimSpace(c.Query("page")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 {
			return 0, 0, false
		}
		page = v
	}
	if raw := strings.TrimSpace(c.Query("page_size")); raw != "" {
		v, err := strconv.Atoi(raw)
		if err != nil || v < 1 || v > keyUsageRequestsMaxPageSize {
			return 0, 0, false
		}
		pageSize = v
	}
	return page, pageSize, true
}

// parseKeyUsageRequestsRange reads optional start_date / end_date (inclusive
// calendar days) in the optional IANA timezone; no dates means all records.
func parseKeyUsageRequestsRange(c *gin.Context) (*time.Time, *time.Time, bool) {
	loc := timezone.Location()
	if tz := strings.TrimSpace(c.Query("timezone")); tz != "" {
		l, err := time.LoadLocation(tz)
		if err != nil {
			return nil, nil, false
		}
		loc = l
	}
	var start, end *time.Time
	if s := strings.TrimSpace(c.Query("start_date")); s != "" {
		t, err := time.ParseInLocation("2006-01-02", s, loc)
		if err != nil {
			return nil, nil, false
		}
		start = &t
	}
	if s := strings.TrimSpace(c.Query("end_date")); s != "" {
		t, err := time.ParseInLocation("2006-01-02", s, loc)
		if err != nil {
			return nil, nil, false
		}
		t = t.AddDate(0, 0, 1)
		end = &t
	}
	if start != nil && end != nil && !start.Before(*end) {
		return nil, nil, false
	}
	return start, end, true
}

func keyUsageRequestsError(c *gin.Context, status int, errType, message string) {
	c.JSON(status, gin.H{"type": "error", "error": gin.H{"type": errType, "message": message}})
}
