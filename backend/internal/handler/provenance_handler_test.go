package handler

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type provenanceEnvelope struct {
	Code int                       `json:"code"`
	Data ProvenanceAccountsPayload `json:"data"`
}

func callProvenance(t *testing.T, h *ProvenanceHandler) (int, provenanceEnvelope) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequest(http.MethodGet, "/api/v1/public/provenance/accounts", nil)
	h.GetAccounts(c)
	var env provenanceEnvelope
	if w.Code == http.StatusOK {
		require.NoError(t, json.Unmarshal(w.Body.Bytes(), &env))
	}
	return w.Code, env
}

func TestProvenanceHandler_NotConfigured(t *testing.T) {
	code, _ := callProvenance(t, NewProvenanceHandler(config.ProvenanceConfig{}))
	require.Equal(t, http.StatusServiceUnavailable, code)
}

func TestProvenanceHandler_ProxiesWithBearerTokenAndWhitelistsFields(t *testing.T) {
	var gotAuth string
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		_, _ = w.Write([]byte(`{"mode":"本地缓存","accounts":[{"id":"abc","label":"账号 1","maskedEmail":"a***@x.com","state":"正常","platform":"Anthropic","type":"OAuth","plan":"Claude Ultra","schedulable":null,"secretField":"leak","quotas":[{"label":"5h","percent":23.5,"resetAt":"2026-12-12T08:00:00Z"}]},{"id":"def","label":"账号 2","state":"受限","quotas":null}]}`))
	}))
	defer upstream.Close()

	h := NewProvenanceHandler(config.ProvenanceConfig{UpstreamURL: upstream.URL, Token: "spt_test", CacheTTLSeconds: 60})
	code, env := callProvenance(t, h)

	require.Equal(t, http.StatusOK, code)
	require.Equal(t, "Bearer spt_test", gotAuth)
	require.Equal(t, "本地缓存", env.Data.Mode)
	require.Len(t, env.Data.Accounts, 2)
	require.Equal(t, "账号 1", env.Data.Accounts[0].Label)
	require.Nil(t, env.Data.Accounts[0].Schedulable)
	require.Equal(t, 23.5, env.Data.Accounts[0].Quotas[0].Percent)
	require.NotNil(t, env.Data.Accounts[1].Quotas, "nil quotas are normalized to an empty list")
	require.False(t, env.Data.Stale)
}

func TestProvenanceHandler_CachesWithinTTLAndServesStaleOnFailure(t *testing.T) {
	var hits atomic.Int32
	var fail atomic.Bool
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if fail.Load() {
			w.WriteHeader(http.StatusInternalServerError)
			return
		}
		_, _ = w.Write([]byte(`{"accounts":[{"id":"abc","label":"账号 1","state":"正常","quotas":[]}]}`))
	}))
	defer upstream.Close()

	now := time.Date(2026, 12, 12, 0, 0, 0, 0, time.UTC)
	h := NewProvenanceHandler(config.ProvenanceConfig{UpstreamURL: upstream.URL, Token: "t", CacheTTLSeconds: 60})
	h.now = func() time.Time { return now }

	_, _ = callProvenance(t, h)
	_, _ = callProvenance(t, h)
	require.Equal(t, int32(1), hits.Load(), "second call inside TTL is served from cache")

	now = now.Add(2 * time.Minute)
	fail.Store(true)
	code, env := callProvenance(t, h)
	require.Equal(t, http.StatusOK, code)
	require.True(t, env.Data.Stale)
	require.Len(t, env.Data.Accounts, 1)
	require.Equal(t, int32(2), hits.Load())
}

func TestProvenanceHandler_UpstreamErrorWithoutCache(t *testing.T) {
	upstream := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusUnauthorized)
	}))
	defer upstream.Close()

	code, _ := callProvenance(t, NewProvenanceHandler(config.ProvenanceConfig{UpstreamURL: upstream.URL, Token: "bad"}))
	require.Equal(t, http.StatusBadGateway, code)
}
