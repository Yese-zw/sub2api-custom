package handler

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/response"
	"github.com/gin-gonic/gin"
	"golang.org/x/sync/singleflight"
)

// provenanceMaxBodyBytes caps the upstream response we are willing to buffer.
const provenanceMaxBodyBytes = 16 << 20

// ProvenanceQuota is one usage window of an upstream account (e.g. "5h", "7d", "F").
type ProvenanceQuota struct {
	Label   string  `json:"label"`
	Percent float64 `json:"percent"`
	ResetAt string  `json:"resetAt,omitempty"`
}

// ProvenanceAccount mirrors the upstream account shape. Only these whitelisted
// fields are forwarded, so anything new the upstream adds is not leaked to the
// public page by accident.
type ProvenanceAccount struct {
	ID          string            `json:"id"`
	Label       string            `json:"label"`
	MaskedEmail string            `json:"maskedEmail"`
	State       string            `json:"state"`
	SampledAt   string            `json:"sampledAt,omitempty"`
	CreatedAt   string            `json:"createdAt,omitempty"`
	Platform    string            `json:"platform"`
	Type        string            `json:"type"`
	Plan        string            `json:"plan"`
	Schedulable *bool             `json:"schedulable"`
	Quotas      []ProvenanceQuota `json:"quotas"`
}

// ProvenanceAccountsPayload is the body returned by the public endpoint.
type ProvenanceAccountsPayload struct {
	Accounts  []ProvenanceAccount `json:"accounts"`
	Mode      string              `json:"mode,omitempty"`
	FetchedAt time.Time           `json:"fetched_at"`
	// Stale is true when the upstream failed and the last good snapshot is served.
	Stale bool `json:"stale"`
}

// ProvenanceHandler proxies the configured upstream "provenance-access" account
// list. The access token stays server-side; responses are cached for
// CacheTTLSeconds and concurrent misses collapse into one upstream request.
type ProvenanceHandler struct {
	cfg    config.ProvenanceConfig
	client *http.Client
	ttl    time.Duration
	now    func() time.Time

	group singleflight.Group
	mu    sync.RWMutex
	cache *ProvenanceAccountsPayload
}

// NewProvenanceHandler builds the proxy from config.
func NewProvenanceHandler(cfg config.ProvenanceConfig) *ProvenanceHandler {
	timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = 15 * time.Second
	}
	ttl := time.Duration(cfg.CacheTTLSeconds) * time.Second
	if ttl < 0 {
		ttl = 0
	}
	return &ProvenanceHandler{
		cfg:    cfg,
		client: &http.Client{Timeout: timeout},
		ttl:    ttl,
		now:    time.Now,
	}
}

// GetAccounts handles GET /api/v1/public/provenance/accounts.
func (h *ProvenanceHandler) GetAccounts(c *gin.Context) {
	if !h.cfg.Enabled() {
		response.Error(c, http.StatusServiceUnavailable, "request provenance is not configured")
		return
	}

	if cached := h.fresh(); cached != nil {
		response.Success(c, cached)
		return
	}

	result, err, _ := h.group.Do("accounts", func() (any, error) {
		// Re-check inside the flight: a concurrent caller may have just refreshed it.
		if cached := h.fresh(); cached != nil {
			return cached, nil
		}
		ctx, cancel := context.WithTimeout(context.Background(), h.client.Timeout)
		defer cancel()
		payload, err := h.fetch(ctx)
		if err != nil {
			return nil, err
		}
		h.mu.Lock()
		h.cache = payload
		h.mu.Unlock()
		return payload, nil
	})
	if err != nil {
		// Serve the last good snapshot rather than an empty page when the upstream blips.
		h.mu.RLock()
		last := h.cache
		h.mu.RUnlock()
		if last != nil {
			stale := *last
			stale.Stale = true
			response.Success(c, &stale)
			return
		}
		response.Error(c, http.StatusBadGateway, "failed to load request provenance data")
		return
	}
	response.Success(c, result)
}

func (h *ProvenanceHandler) fresh() *ProvenanceAccountsPayload {
	h.mu.RLock()
	defer h.mu.RUnlock()
	if h.cache == nil || h.ttl == 0 || h.now().Sub(h.cache.FetchedAt) >= h.ttl {
		return nil
	}
	return h.cache
}

func (h *ProvenanceHandler) fetch(ctx context.Context) (*ProvenanceAccountsPayload, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, h.cfg.UpstreamURL, nil)
	if err != nil {
		return nil, fmt.Errorf("build provenance request: %w", err)
	}
	req.Header.Set("Authorization", "Bearer "+strings.TrimSpace(h.cfg.Token))
	req.Header.Set("Accept", "application/json")

	resp, err := h.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request provenance upstream: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()

	body, err := io.ReadAll(io.LimitReader(resp.Body, provenanceMaxBodyBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read provenance upstream: %w", err)
	}
	if len(body) > provenanceMaxBodyBytes {
		return nil, errors.New("provenance upstream response too large")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("provenance upstream returned status %d", resp.StatusCode)
	}

	var upstream struct {
		Accounts []ProvenanceAccount `json:"accounts"`
		Mode     string              `json:"mode"`
	}
	if err := json.Unmarshal(body, &upstream); err != nil {
		return nil, fmt.Errorf("decode provenance upstream: %w", err)
	}
	if upstream.Accounts == nil {
		upstream.Accounts = []ProvenanceAccount{}
	}
	for i := range upstream.Accounts {
		if upstream.Accounts[i].Quotas == nil {
			upstream.Accounts[i].Quotas = []ProvenanceQuota{}
		}
	}
	return &ProvenanceAccountsPayload{
		Accounts:  upstream.Accounts,
		Mode:      upstream.Mode,
		FetchedAt: h.now(),
	}, nil
}
