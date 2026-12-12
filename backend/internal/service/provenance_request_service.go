package service

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/url"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
)

// 请求溯源：定时把上游 provenance-access/<id>/requests 的记录同步到本地，
// 再把本地 usage_logs 与之比对，得出每个请求实际落在上游哪个账号上。

const (
	ProvenanceMatchMatched   = "matched"
	ProvenanceMatchUnmatched = "unmatched"
	// ProvenanceMatchPending: the log is newer than the upstream snapshot, so it
	// cannot be judged yet (it would otherwise show as a false "unmatched").
	ProvenanceMatchPending = "pending"
	// ProvenanceMatchDisabled: request matching is not configured.
	ProvenanceMatchDisabled = "disabled"

	ProvenanceMatchByRequestID   = "request_id"
	ProvenanceMatchByFingerprint = "fingerprint"

	provenanceSyncOverlap       = 10 * time.Minute
	provenancePageRetries       = 3
	provenancePagePause         = 200 * time.Millisecond
	provenanceMaxResponseBytes  = 8 << 20
	provenanceDefaultInterval   = 90 * time.Second
	provenanceDefaultWindow     = 120 * time.Second
	provenanceDefaultRetention  = 3
	provenanceDefaultHTTPTimout = 30 * time.Second
)

// ProvenanceRequestRecord is one synced upstream request record.
type ProvenanceRequestRecord struct {
	UpstreamID       string
	Source           string
	RequestID        string
	At               time.Time
	Model            string
	InputTokens      int64
	OutputTokens     int64
	CacheWriteTokens int64
	CacheReadTokens  int64
	DurationMs       int64
	AccountLabel     string
	MaskedEmail      string
}

// ProvenanceFingerprint is the token tuple used for fuzzy matching.
type ProvenanceFingerprint struct {
	InputTokens      int64
	OutputTokens     int64
	CacheWriteTokens int64
	CacheReadTokens  int64
}

// ProvenanceSyncState tracks incremental sync progress per token source.
type ProvenanceSyncState struct {
	Source        string
	Watermark     *time.Time
	AsOf          *time.Time
	AvailableFrom *time.Time
	LastSyncedAt  *time.Time
	LastError     string
}

// ProvenanceRequestRepository persists synced records and sync state.
type ProvenanceRequestRepository interface {
	UpsertRecords(ctx context.Context, records []ProvenanceRequestRecord) error
	FindByRequestIDs(ctx context.Context, requestIDs []string) ([]ProvenanceRequestRecord, error)
	FindByFingerprints(ctx context.Context, from, to time.Time, fps []ProvenanceFingerprint) ([]ProvenanceRequestRecord, error)
	ListSyncStates(ctx context.Context) ([]ProvenanceSyncState, error)
	SaveSyncState(ctx context.Context, state ProvenanceSyncState) error
	DeleteBefore(ctx context.Context, before time.Time) (int64, error)
	// WithSyncLock runs fn only if this process wins a cluster-wide lock; ran=false otherwise.
	WithSyncLock(ctx context.Context, fn func(ctx context.Context) error) (ran bool, err error)
}

// ProvenanceMatch is the matching outcome for one usage log.
type ProvenanceMatch struct {
	Status       string     `json:"status"`
	MatchBy      string     `json:"match_by,omitempty"`
	AccountLabel string     `json:"account_label,omitempty"`
	MaskedEmail  string     `json:"masked_email,omitempty"`
	UpstreamID   string     `json:"upstream_id,omitempty"`
	UpstreamAt   *time.Time `json:"upstream_at,omitempty"`
}

// ProvenanceRequestService syncs upstream records and matches usage logs.
type ProvenanceRequestService struct {
	repo     ProvenanceRequestRepository
	baseURL  string
	tokens   []string
	interval time.Duration
	window   time.Duration
	keepDays int
	client   *http.Client
	now      func() time.Time
	pause    time.Duration

	stopOnce sync.Once
	stop     chan struct{}
	wg       sync.WaitGroup
}

// NewProvenanceRequestService builds the service from config (not started).
func NewProvenanceRequestService(repo ProvenanceRequestRepository, cfg config.ProvenanceConfig) *ProvenanceRequestService {
	interval := time.Duration(cfg.SyncIntervalSeconds) * time.Second
	if interval <= 0 {
		interval = provenanceDefaultInterval
	}
	window := time.Duration(cfg.MatchWindowSeconds) * time.Second
	if window <= 0 {
		window = provenanceDefaultWindow
	}
	keep := cfg.RetentionDays
	if keep <= 0 {
		keep = provenanceDefaultRetention
	}
	timeout := time.Duration(cfg.TimeoutSeconds) * time.Second
	if timeout <= 0 {
		timeout = provenanceDefaultHTTPTimout
	}
	return &ProvenanceRequestService{
		repo:     repo,
		baseURL:  strings.TrimSpace(cfg.RequestsURL),
		tokens:   cfg.RequestTokenList(),
		interval: interval,
		window:   window,
		keepDays: keep,
		client:   &http.Client{Timeout: timeout},
		now:      time.Now,
		pause:    provenancePagePause,
		stop:     make(chan struct{}),
	}
}

// ProvideProvenanceRequestService wires and starts the background sync.
func ProvideProvenanceRequestService(repo ProvenanceRequestRepository, cfg *config.Config) *ProvenanceRequestService {
	var pc config.ProvenanceConfig
	if cfg != nil {
		pc = cfg.Provenance
	}
	svc := NewProvenanceRequestService(repo, pc)
	svc.Start()
	return svc
}

// Enabled reports whether request matching is configured.
func (s *ProvenanceRequestService) Enabled() bool {
	return s != nil && s.repo != nil && s.baseURL != "" && len(s.tokens) > 0
}

// Start launches the periodic sync loop (no-op when disabled).
func (s *ProvenanceRequestService) Start() {
	if !s.Enabled() {
		return
	}
	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		timer := time.NewTimer(5 * time.Second)
		defer timer.Stop()
		for {
			select {
			case <-s.stop:
				return
			case <-timer.C:
			}
			s.runOnce()
			timer.Reset(s.interval)
		}
	}()
}

// Stop ends the sync loop and waits for an in-flight run.
func (s *ProvenanceRequestService) Stop() {
	if s == nil {
		return
	}
	s.stopOnce.Do(func() { close(s.stop) })
	s.wg.Wait()
}

func (s *ProvenanceRequestService) runOnce() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go func() {
		select {
		case <-s.stop:
			cancel()
		case <-ctx.Done():
		}
	}()
	ran, err := s.repo.WithSyncLock(ctx, s.SyncAll)
	if err != nil && !errors.Is(err, context.Canceled) {
		slog.Warn("provenance request sync failed", "error", err)
	}
	_ = ran
}

// SyncAll pulls new records for every token and prunes expired ones.
func (s *ProvenanceRequestService) SyncAll(ctx context.Context) error {
	states, err := s.repo.ListSyncStates(ctx)
	if err != nil {
		return fmt.Errorf("load provenance sync state: %w", err)
	}
	bySource := make(map[string]ProvenanceSyncState, len(states))
	for _, st := range states {
		bySource[st.Source] = st
	}
	var errs []error
	for _, token := range s.tokens {
		source := ProvenanceSourceID(token)
		state := bySource[source]
		state.Source = source
		if err := s.syncSource(ctx, token, &state); err != nil {
			state.LastError = truncateProvenanceError(err)
			errs = append(errs, err)
		} else {
			state.LastError = ""
		}
		if saveErr := s.repo.SaveSyncState(ctx, state); saveErr != nil {
			errs = append(errs, saveErr)
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
	}
	if _, err := s.repo.DeleteBefore(ctx, s.now().AddDate(0, 0, -s.keepDays)); err != nil {
		errs = append(errs, err)
	}
	return errors.Join(errs...)
}

// syncSource walks every page of [watermark-overlap, snapshot] newest-first.
// Both bounds are fixed for the whole run so pages don't shift while new
// records arrive; the watermark only advances after the run completes.
func (s *ProvenanceRequestService) syncSource(ctx context.Context, token string, state *ProvenanceSyncState) error {
	params := url.Values{}
	// 只拉保留期内的数据：首次回填从「现在 - 保留天数」开始，增量时也不早于这个下限。
	floor := s.now().AddDate(0, 0, -s.keepDays)
	from := floor
	if state.Watermark != nil {
		if w := state.Watermark.Add(-provenanceSyncOverlap); w.After(floor) {
			from = w
		}
	}
	params.Set("from", from.UTC().Format(time.RFC3339))
	params.Set("to", s.now().UTC().Format(time.RFC3339))

	var newest time.Time
	for page := 1; ; page++ {
		params.Set("page", strconv.Itoa(page))
		resp, err := s.fetchPageWithRetry(ctx, token, params)
		if err != nil {
			return err
		}
		if page == 1 {
			state.AsOf = resp.AsOf
			state.AvailableFrom = resp.AvailableFrom
		}
		records := resp.records(ProvenanceSourceID(token))
		if len(records) > 0 {
			if err := s.repo.UpsertRecords(ctx, records); err != nil {
				return fmt.Errorf("store provenance records: %w", err)
			}
			for _, r := range records {
				if r.At.After(newest) {
					newest = r.At
				}
			}
		}
		if len(resp.Items) == 0 || page >= resp.Pages {
			break
		}
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(s.pause):
		}
	}
	if !newest.IsZero() && (state.Watermark == nil || newest.After(*state.Watermark)) {
		state.Watermark = &newest
	}
	synced := s.now()
	state.LastSyncedAt = &synced
	return nil
}

func (s *ProvenanceRequestService) fetchPageWithRetry(ctx context.Context, token string, params url.Values) (*provenanceRequestsPage, error) {
	var lastErr error
	for attempt := 0; attempt < provenancePageRetries; attempt++ {
		if attempt > 0 {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-time.After(time.Duration(attempt) * time.Second):
			}
		}
		page, err := s.fetchPage(ctx, token, params)
		if err == nil {
			return page, nil
		}
		lastErr = err
	}
	return nil, lastErr
}

func (s *ProvenanceRequestService) fetchPage(ctx context.Context, token string, params url.Values) (*provenanceRequestsPage, error) {
	u, err := url.Parse(s.baseURL)
	if err != nil {
		return nil, fmt.Errorf("invalid provenance requests url: %w", err)
	}
	q := u.Query()
	for k, v := range params {
		q[k] = v
	}
	u.RawQuery = q.Encode()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u.String(), nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/json")
	resp, err := s.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request provenance records: %w", err)
	}
	defer func() { _ = resp.Body.Close() }()
	body, err := io.ReadAll(io.LimitReader(resp.Body, provenanceMaxResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("read provenance records: %w", err)
	}
	if len(body) > provenanceMaxResponseBytes {
		return nil, errors.New("provenance records response too large")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("provenance records upstream returned status %d", resp.StatusCode)
	}
	var page provenanceRequestsPage
	if err := json.Unmarshal(body, &page); err != nil {
		return nil, fmt.Errorf("decode provenance records: %w", err)
	}
	return &page, nil
}

// ---- upstream wire format ----

type provenanceRequestsPage struct {
	Items         []provenanceRequestItem `json:"items"`
	Total         int                     `json:"total"`
	Page          int                     `json:"page"`
	Pages         int                     `json:"pages"`
	AsOf          *time.Time              `json:"asOf"`
	AvailableFrom *time.Time              `json:"availableFrom"`
}

type provenanceRequestItem struct {
	ID             string  `json:"id"`
	RequestID      string  `json:"requestId"`
	At             string  `json:"at"`
	Model          string  `json:"model"`
	Input          float64 `json:"input"`
	Output         float64 `json:"output"`
	CacheWrite     float64 `json:"cacheWrite"`
	CacheRead      float64 `json:"cacheRead"`
	DurationMs     float64 `json:"durationMs"`
	AccountLabel   *string `json:"accountLabel"`
	AccountDisplay *struct {
		Label       string `json:"label"`
		MaskedEmail string `json:"maskedEmail"`
	} `json:"accountDisplay"`
}

func (p *provenanceRequestsPage) records(source string) []ProvenanceRequestRecord {
	out := make([]ProvenanceRequestRecord, 0, len(p.Items))
	for _, it := range p.Items {
		id := strings.TrimSpace(it.ID)
		at, err := time.Parse(time.RFC3339Nano, strings.TrimSpace(it.At))
		if id == "" || err != nil {
			continue
		}
		rec := ProvenanceRequestRecord{
			UpstreamID:       id,
			Source:           source,
			RequestID:        strings.TrimSpace(it.RequestID),
			At:               at,
			Model:            it.Model,
			InputTokens:      int64(math.Round(it.Input)),
			OutputTokens:     int64(math.Round(it.Output)),
			CacheWriteTokens: int64(math.Round(it.CacheWrite)),
			CacheReadTokens:  int64(math.Round(it.CacheRead)),
			DurationMs:       int64(math.Round(it.DurationMs)),
		}
		if it.AccountDisplay != nil {
			rec.AccountLabel = it.AccountDisplay.Label
			rec.MaskedEmail = it.AccountDisplay.MaskedEmail
		}
		if rec.AccountLabel == "" && it.AccountLabel != nil {
			rec.AccountLabel = *it.AccountLabel
		}
		out = append(out, rec)
	}
	return out
}

// ---- matching ----

// MatchUsageLogs maps usage log ID → match result. Request-ID matches win;
// the rest are matched on (input, output, cache write, cache read) within
// the time window, nearest first, each upstream record used at most once.
func (s *ProvenanceRequestService) MatchUsageLogs(ctx context.Context, logs []UsageLog) (map[int64]ProvenanceMatch, *time.Time, error) {
	result := make(map[int64]ProvenanceMatch, len(logs))
	if len(logs) == 0 {
		return result, nil, nil
	}
	if !s.Enabled() {
		for _, l := range logs {
			result[l.ID] = ProvenanceMatch{Status: ProvenanceMatchDisabled}
		}
		return result, nil, nil
	}

	asOf, err := s.snapshotAsOf(ctx)
	if err != nil {
		return nil, nil, err
	}

	used := map[string]bool{}
	// 1) exact request id
	ids := make([]string, 0, len(logs))
	for _, l := range logs {
		if rid := strings.TrimSpace(l.RequestID); rid != "" {
			ids = append(ids, rid)
		}
	}
	if len(ids) > 0 {
		recs, err := s.repo.FindByRequestIDs(ctx, ids)
		if err != nil {
			return nil, nil, err
		}
		byRID := make(map[string]ProvenanceRequestRecord, len(recs))
		for _, r := range recs {
			byRID[r.RequestID] = r
		}
		for _, l := range logs {
			if r, ok := byRID[strings.TrimSpace(l.RequestID)]; ok && !used[r.UpstreamID] {
				used[r.UpstreamID] = true
				result[l.ID] = matchedFrom(r, ProvenanceMatchByRequestID)
			}
		}
	}

	// 2) fingerprint within the time window
	var pending []UsageLog
	var minAt, maxAt time.Time
	fpSet := map[ProvenanceFingerprint]bool{}
	for _, l := range logs {
		if _, done := result[l.ID]; done {
			continue
		}
		fp := usageLogFingerprint(l)
		if fp == (ProvenanceFingerprint{}) {
			continue // all-zero tokens are too ambiguous to match
		}
		pending = append(pending, l)
		fpSet[fp] = true
		if minAt.IsZero() || l.CreatedAt.Before(minAt) {
			minAt = l.CreatedAt
		}
		if l.CreatedAt.After(maxAt) {
			maxAt = l.CreatedAt
		}
	}
	if len(pending) > 0 {
		fps := make([]ProvenanceFingerprint, 0, len(fpSet))
		for fp := range fpSet {
			fps = append(fps, fp)
		}
		cands, err := s.repo.FindByFingerprints(ctx, minAt.Add(-s.window), maxAt.Add(s.window), fps)
		if err != nil {
			return nil, nil, err
		}
		byFP := map[ProvenanceFingerprint][]ProvenanceRequestRecord{}
		for _, c := range cands {
			fp := ProvenanceFingerprint{c.InputTokens, c.OutputTokens, c.CacheWriteTokens, c.CacheReadTokens}
			byFP[fp] = append(byFP[fp], c)
		}
		type pair struct {
			logIdx int
			rec    ProvenanceRequestRecord
			score  float64
		}
		var pairs []pair
		for i, l := range pending {
			for _, c := range byFP[usageLogFingerprint(l)] {
				d := c.At.Sub(l.CreatedAt)
				if d < 0 {
					d = -d
				}
				if d > s.window {
					continue
				}
				score := d.Seconds()
				if !provenanceModelMatches(l, c.Model) {
					score += s.window.Seconds() // prefer same-model candidates
				}
				pairs = append(pairs, pair{i, c, score})
			}
		}
		sort.SliceStable(pairs, func(a, b int) bool { return pairs[a].score < pairs[b].score })
		for _, p := range pairs {
			l := pending[p.logIdx]
			if _, done := result[l.ID]; done || used[p.rec.UpstreamID] {
				continue
			}
			used[p.rec.UpstreamID] = true
			result[l.ID] = matchedFrom(p.rec, ProvenanceMatchByFingerprint)
		}
	}

	for _, l := range logs {
		if _, done := result[l.ID]; done {
			continue
		}
		if asOf == nil || l.CreatedAt.After(asOf.Add(-time.Minute)) {
			result[l.ID] = ProvenanceMatch{Status: ProvenanceMatchPending}
		} else {
			result[l.ID] = ProvenanceMatch{Status: ProvenanceMatchUnmatched}
		}
	}
	return result, asOf, nil
}

// snapshotAsOf is the oldest per-source snapshot time: anything newer may not
// be synced from every token yet. nil means no source has synced so far.
func (s *ProvenanceRequestService) snapshotAsOf(ctx context.Context) (*time.Time, error) {
	states, err := s.repo.ListSyncStates(ctx)
	if err != nil {
		return nil, err
	}
	have := map[string]ProvenanceSyncState{}
	for _, st := range states {
		have[st.Source] = st
	}
	var oldest *time.Time
	for _, token := range s.tokens {
		st, ok := have[ProvenanceSourceID(token)]
		if !ok || st.Watermark == nil || st.LastSyncedAt == nil {
			return nil, nil
		}
		ref := st.LastSyncedAt
		if st.AsOf != nil && st.AsOf.Before(*ref) {
			ref = st.AsOf
		}
		if oldest == nil || ref.Before(*oldest) {
			t := *ref
			oldest = &t
		}
	}
	return oldest, nil
}

func matchedFrom(r ProvenanceRequestRecord, by string) ProvenanceMatch {
	at := r.At
	return ProvenanceMatch{
		Status:       ProvenanceMatchMatched,
		MatchBy:      by,
		AccountLabel: r.AccountLabel,
		MaskedEmail:  r.MaskedEmail,
		UpstreamID:   r.UpstreamID,
		UpstreamAt:   &at,
	}
}

func usageLogFingerprint(l UsageLog) ProvenanceFingerprint {
	return ProvenanceFingerprint{
		InputTokens:      int64(l.InputTokens),
		OutputTokens:     int64(l.OutputTokens),
		CacheWriteTokens: int64(l.CacheCreationTokens),
		CacheReadTokens:  int64(l.CacheReadTokens),
	}
}

func provenanceModelMatches(l UsageLog, upstreamModel string) bool {
	m := strings.TrimSpace(upstreamModel)
	if m == "" {
		return true
	}
	if strings.EqualFold(m, l.Model) || strings.EqualFold(m, l.RequestedModel) {
		return true
	}
	return l.UpstreamModel != nil && strings.EqualFold(m, *l.UpstreamModel)
}

// ProvenanceSourceID identifies a token without storing it.
func ProvenanceSourceID(token string) string {
	sum := sha256.Sum256([]byte(strings.TrimSpace(token)))
	return hex.EncodeToString(sum[:8])
}

func truncateProvenanceError(err error) string {
	msg := err.Error()
	if len(msg) > 500 {
		msg = msg[:500]
	}
	return msg
}
