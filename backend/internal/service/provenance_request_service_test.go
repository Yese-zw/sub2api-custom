package service

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/stretchr/testify/require"
)

type memProvenanceRepo struct {
	mu      sync.Mutex
	records map[string]ProvenanceRequestRecord
	states  map[string]ProvenanceSyncState
}

func newMemProvenanceRepo() *memProvenanceRepo {
	return &memProvenanceRepo{records: map[string]ProvenanceRequestRecord{}, states: map[string]ProvenanceSyncState{}}
}

func (m *memProvenanceRepo) UpsertRecords(_ context.Context, recs []ProvenanceRequestRecord) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	for _, r := range recs {
		m.records[r.UpstreamID] = r
	}
	return nil
}

func (m *memProvenanceRepo) FindByRequestIDs(_ context.Context, ids []string) ([]ProvenanceRequestRecord, error) {
	want := map[string]bool{}
	for _, id := range ids {
		want[id] = true
	}
	var out []ProvenanceRequestRecord
	for _, r := range m.records {
		if r.RequestID != "" && want[r.RequestID] {
			out = append(out, r)
		}
	}
	return out, nil
}

func (m *memProvenanceRepo) FindByFingerprints(_ context.Context, from, to time.Time, fps []ProvenanceFingerprint) ([]ProvenanceRequestRecord, error) {
	want := map[ProvenanceFingerprint]bool{}
	for _, fp := range fps {
		want[fp] = true
	}
	var out []ProvenanceRequestRecord
	for _, r := range m.records {
		fp := ProvenanceFingerprint{r.InputTokens, r.OutputTokens, r.CacheWriteTokens, r.CacheReadTokens}
		if want[fp] && !r.At.Before(from) && !r.At.After(to) {
			out = append(out, r)
		}
	}
	return out, nil
}

func (m *memProvenanceRepo) ListSyncStates(context.Context) ([]ProvenanceSyncState, error) {
	var out []ProvenanceSyncState
	for _, s := range m.states {
		out = append(out, s)
	}
	return out, nil
}

func (m *memProvenanceRepo) SaveSyncState(_ context.Context, st ProvenanceSyncState) error {
	m.states[st.Source] = st
	return nil
}

func (m *memProvenanceRepo) DeleteBefore(_ context.Context, before time.Time) (int64, error) {
	var n int64
	for id, r := range m.records {
		if r.At.Before(before) {
			delete(m.records, id)
			n++
		}
	}
	return n, nil
}

func (m *memProvenanceRepo) WithSyncLock(ctx context.Context, fn func(context.Context) error) (bool, error) {
	return true, fn(ctx)
}

var provenanceBase = time.Date(2026, 12, 12, 4, 0, 0, 0, time.UTC)

func syncedState(repo *memProvenanceRepo, token string, asOf time.Time) {
	repo.states[ProvenanceSourceID(token)] = ProvenanceSyncState{
		Source: ProvenanceSourceID(token), Watermark: &asOf, AsOf: &asOf, LastSyncedAt: &asOf,
	}
}

func newTestProvenanceService(repo *memProvenanceRepo, url string, tokens string) *ProvenanceRequestService {
	svc := NewProvenanceRequestService(repo, config.ProvenanceConfig{RequestsURL: url, RequestTokens: tokens, MatchWindowSeconds: 120})
	svc.now = func() time.Time { return provenanceBase.Add(time.Hour) }
	svc.pause = 0
	return svc
}

func TestProvenanceMatch_RequestIDThenFingerprintThenUnmatchedAndPending(t *testing.T) {
	repo := newMemProvenanceRepo()
	_ = repo.UpsertRecords(context.Background(), []ProvenanceRequestRecord{
		{UpstreamID: "u1", RequestID: "client:same", At: provenanceBase, Model: "claude-sonnet-5-5", InputTokens: 1, OutputTokens: 1, AccountLabel: "账号 1", MaskedEmail: "a***@x.com"},
		{UpstreamID: "u2", RequestID: "client:other", At: provenanceBase.Add(30 * time.Second), Model: "claude-sonnet-5-5", InputTokens: 23, OutputTokens: 461, CacheWriteTokens: 487, CacheReadTokens: 26181, AccountLabel: "账号 2"},
		// same fingerprint but out of the window: must not match
		{UpstreamID: "u3", At: provenanceBase.Add(-10 * time.Minute), InputTokens: 5, OutputTokens: 5, AccountLabel: "账号 3"},
	})
	syncedState(repo, "tok", provenanceBase.Add(20*time.Minute))
	svc := newTestProvenanceService(repo, "http://x", "tok")

	logs := []UsageLog{
		{ID: 1, RequestID: "client:same", CreatedAt: provenanceBase.Add(time.Second), InputTokens: 999},
		{ID: 2, RequestID: "client:local", CreatedAt: provenanceBase.Add(31 * time.Second), Model: "claude-sonnet-5-5", InputTokens: 23, OutputTokens: 461, CacheCreationTokens: 487, CacheReadTokens: 26181},
		{ID: 3, RequestID: "client:x", CreatedAt: provenanceBase, InputTokens: 5, OutputTokens: 5},
		{ID: 4, RequestID: "client:new", CreatedAt: provenanceBase.Add(30 * time.Minute), InputTokens: 7},
	}
	got, asOf, err := svc.MatchUsageLogs(context.Background(), logs)
	require.NoError(t, err)
	require.NotNil(t, asOf)

	require.Equal(t, ProvenanceMatchMatched, got[1].Status)
	require.Equal(t, ProvenanceMatchByRequestID, got[1].MatchBy)
	require.Equal(t, "账号 1", got[1].AccountLabel)
	require.Equal(t, ProvenanceMatchMatched, got[2].Status)
	require.Equal(t, ProvenanceMatchByFingerprint, got[2].MatchBy)
	require.Equal(t, "账号 2", got[2].AccountLabel)
	require.Equal(t, ProvenanceMatchUnmatched, got[3].Status)
	require.Equal(t, ProvenanceMatchPending, got[4].Status)
}

func TestProvenanceMatch_EachUpstreamRecordUsedOnceNearestWins(t *testing.T) {
	repo := newMemProvenanceRepo()
	_ = repo.UpsertRecords(context.Background(), []ProvenanceRequestRecord{
		{UpstreamID: "u1", At: provenanceBase, InputTokens: 10, OutputTokens: 20, AccountLabel: "账号 1"},
	})
	syncedState(repo, "tok", provenanceBase.Add(time.Hour))
	svc := newTestProvenanceService(repo, "http://x", "tok")

	logs := []UsageLog{
		{ID: 1, CreatedAt: provenanceBase.Add(50 * time.Second), InputTokens: 10, OutputTokens: 20},
		{ID: 2, CreatedAt: provenanceBase.Add(2 * time.Second), InputTokens: 10, OutputTokens: 20},
	}
	got, _, err := svc.MatchUsageLogs(context.Background(), logs)
	require.NoError(t, err)
	require.Equal(t, ProvenanceMatchMatched, got[2].Status)
	require.Equal(t, ProvenanceMatchUnmatched, got[1].Status)
}

func TestProvenanceMatch_NothingSyncedYetIsPendingAndDisabledIsDisabled(t *testing.T) {
	repo := newMemProvenanceRepo()
	logs := []UsageLog{{ID: 1, CreatedAt: provenanceBase, InputTokens: 1}}

	got, _, err := newTestProvenanceService(repo, "http://x", "tok").MatchUsageLogs(context.Background(), logs)
	require.NoError(t, err)
	require.Equal(t, ProvenanceMatchPending, got[1].Status)

	got, _, err = newTestProvenanceService(repo, "", "").MatchUsageLogs(context.Background(), logs)
	require.NoError(t, err)
	require.Equal(t, ProvenanceMatchDisabled, got[1].Status)
}

func TestProvenanceSync_PagesAllTokensAndAdvancesWatermark(t *testing.T) {
	type call struct{ token, from, to, page string }
	var mu sync.Mutex
	var calls []call
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		token := r.Header.Get("Authorization")[len("Bearer "):]
		mu.Lock()
		calls = append(calls, call{token, q.Get("from"), q.Get("to"), q.Get("page")})
		mu.Unlock()
		page, _ := strconv.Atoi(q.Get("page"))
		at := provenanceBase.Add(-time.Duration(page) * time.Minute).Format(time.RFC3339Nano)
		fmt.Fprintf(w, `{"scope":"self","total":3,"page":%d,"pages":2,"pageSize":25,"asOf":"%s","availableFrom":"2026-12-04T00:00:00Z","items":[{"id":"%s-%d","requestId":"client:%d","at":"%s","model":"m","input":1,"output":2,"cacheWrite":3,"cacheRead":4,"durationMs":5,"accountDisplay":{"label":"账号 %d","maskedEmail":"e***@x.com"},"accountLabel":"账号 %d"}]}`,
			page, provenanceBase.Format(time.RFC3339), token, page, page, at, page, page)
	}))
	defer upstream.Close()

	repo := newMemProvenanceRepo()
	svc := newTestProvenanceService(repo, upstream.URL, "tokA, tokB,tokA")
	require.NoError(t, svc.SyncAll(context.Background()))

	require.Len(t, calls, 4, "2 pages × 2 distinct tokens")
	require.Len(t, repo.records, 4)
	require.Equal(t, "账号 1", repo.records["tokA-1"].AccountLabel)
	require.Equal(t, "e***@x.com", repo.records["tokB-2"].MaskedEmail)
	require.Equal(t, svc.now().AddDate(0, 0, -svc.keepDays).UTC().Format(time.RFC3339), calls[0].from, "first sync starts at the retention floor")

	st := repo.states[ProvenanceSourceID("tokA")]
	require.NotNil(t, st.Watermark)
	require.True(t, st.Watermark.Equal(provenanceBase.Add(-time.Minute)))
	require.Empty(t, st.LastError)

	calls = nil
	require.NoError(t, svc.SyncAll(context.Background()))
	require.Equal(t, provenanceBase.Add(-time.Minute-provenanceSyncOverlap).UTC().Format(time.RFC3339), calls[0].from)
}

func TestProvenanceSync_RecordsErrorAndKeepsWatermark(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer upstream.Close()

	repo := newMemProvenanceRepo()
	svc := newTestProvenanceService(repo, upstream.URL, "tok")
	err := svc.SyncAll(context.Background())
	require.Error(t, err)
	st := repo.states[ProvenanceSourceID("tok")]
	require.Nil(t, st.Watermark)
	require.Contains(t, st.LastError, "401")
	require.NotContains(t, st.LastError, "tok ")
}

func TestProvenanceSync_DefaultRetentionIsThreeDaysAndPrunesOlderRecords(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"items":[],"page":1,"pages":1}`))
	}))
	defer upstream.Close()

	repo := newMemProvenanceRepo()
	svc := NewProvenanceRequestService(repo, config.ProvenanceConfig{RequestsURL: upstream.URL, RequestTokens: "tok"})
	now := provenanceBase
	svc.now = func() time.Time { return now }
	svc.pause = 0
	require.Equal(t, 3, svc.keepDays)

	_ = repo.UpsertRecords(context.Background(), []ProvenanceRequestRecord{
		{UpstreamID: "old", At: now.Add(-73 * time.Hour)},
		{UpstreamID: "fresh", At: now.Add(-71 * time.Hour)},
	})
	require.NoError(t, svc.SyncAll(context.Background()))
	require.NotContains(t, repo.records, "old")
	require.Contains(t, repo.records, "fresh")
}
