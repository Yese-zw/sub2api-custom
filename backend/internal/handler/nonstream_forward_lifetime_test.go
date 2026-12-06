//go:build unit

package handler

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/Wei-Shaw/sub2api/internal/config"
	"github.com/Wei-Shaw/sub2api/internal/pkg/tlsfingerprint"
	middleware "github.com/Wei-Shaw/sub2api/internal/server/middleware"
	"github.com/Wei-Shaw/sub2api/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/require"
)

type forwardLifetimeTestKey struct{}

func TestForwardLifetimeStreamingFollowsRequest(t *testing.T) {
	parent, cancel := context.WithCancel(context.WithValue(context.Background(), forwardLifetimeTestKey{}, "v"))
	defer cancel()
	lifetime, release := newForwardLifetime(parent, true, time.Minute)
	defer release()

	require.Nil(t, lifetime.done)
	bound := lifetime.bind(parent)
	require.Equal(t, "v", bound.Value(forwardLifetimeTestKey{}))
	cancel()
	require.ErrorIs(t, bound.Err(), context.Canceled, "streaming forwards stop with the client")
	require.ErrorIs(t, lifetime.slotContext(parent).Err(), context.Canceled)
}

func TestForwardLifetimeNonStreamingSurvivesClientGoneUntilGrace(t *testing.T) {
	parent, cancel := context.WithCancel(context.WithValue(context.Background(), forwardLifetimeTestKey{}, "v"))
	defer cancel()
	lifetime, release := newForwardLifetime(parent, false, 80*time.Millisecond)
	defer release()

	// failover 兜底会替换请求 context 的 value：bind 读取的是传入的当前 context。
	replaced := context.WithValue(parent, forwardLifetimeTestKey{}, "replaced")
	bound := lifetime.bind(replaced)
	require.Equal(t, "replaced", bound.Value(forwardLifetimeTestKey{}))

	cancel()
	require.NoError(t, bound.Err(), "client disconnect must not cancel a non-streaming upstream forward")
	require.NoError(t, lifetime.slotContext(parent).Err(), "slots stay held while upstream still runs")

	select {
	case <-bound.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("forward lifetime must end after the grace period")
	}
	require.ErrorIs(t, context.Cause(lifetime.done), errNonStreamingClientGoneGraceExpired)
}

func TestForwardLifetimeReleaseCancelsAndStopsTimer(t *testing.T) {
	parent, cancel := context.WithCancel(context.Background())
	lifetime, release := newForwardLifetime(parent, false, time.Hour)
	require.NoError(t, lifetime.done.Err())

	release()
	require.ErrorIs(t, lifetime.done.Err(), context.Canceled)
	require.ErrorIs(t, context.Cause(lifetime.done), context.Canceled)

	// 请求结束后客户端连接再关闭：不得重新起定时器或 panic。
	cancel()
	release()
	require.ErrorIs(t, context.Cause(lifetime.done), context.Canceled)
}

func TestForwardLifetimeZeroGraceCancelsImmediatelyOnClientGone(t *testing.T) {
	parent, cancel := context.WithCancel(context.Background())
	lifetime, release := newForwardLifetime(parent, false, 0)
	defer release()
	cancel()
	select {
	case <-lifetime.done.Done():
	case <-time.After(2 * time.Second):
		t.Fatal("zero grace must cancel as soon as the client is gone")
	}
	require.ErrorIs(t, context.Cause(lifetime.done), errNonStreamingClientGoneGraceExpired)
}

// clientGoneUpstream 模拟"上游生成期间客户端断开"：DoWithTLS 内先取消客户端请求，
// 再按真实 transport 语义检查上游请求 context——已取消就返回错误、读不到 usage。
type clientGoneUpstream struct {
	service.HTTPUpstream
	disconnectClient func()
	upstreamCtxErr   error
	calls            int
	bodyRead         bool
	body             string
}

type clientGoneBody struct {
	io.Reader
	onEOF func()
}

func (b *clientGoneBody) Read(p []byte) (int, error) {
	n, err := b.Reader.Read(p)
	if err == io.EOF {
		b.onEOF()
	}
	return n, err
}

func (b *clientGoneBody) Close() error { return nil }

func (u *clientGoneUpstream) DoWithTLS(req *http.Request, _ string, _ int64, _ int, _ *tlsfingerprint.Profile) (*http.Response, error) {
	u.calls++
	u.disconnectClient()
	if err := req.Context().Err(); err != nil {
		u.upstreamCtxErr = err
		return nil, err
	}
	contentType := "application/json"
	if strings.HasPrefix(u.body, "event:") {
		contentType = "text/event-stream"
	}
	return &http.Response{
		StatusCode: http.StatusOK,
		Header:     http.Header{"Content-Type": []string{contentType}},
		Body:       &clientGoneBody{Reader: strings.NewReader(u.body), onEOF: func() { u.bodyRead = true }},
	}, nil
}

func TestGatewayMessagesNonStreamingKeepsUpstreamAfterClientDisconnect(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for _, tt := range []struct {
		name   string
		stream bool
	}{
		{name: "non-streaming keeps upstream for billing", stream: false},
		// 流式路径本就在客户端断开后继续 drain 上游入账，行为不变。
		{name: "streaming keeps draining upstream", stream: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			groupID := int64(9700)
			group := &service.Group{
				ID: groupID, Hydrated: true, Platform: service.PlatformAnthropic, Status: service.StatusActive,
				RateMultiplier: 1, SubscriptionType: service.SubscriptionTypeStandard,
			}
			rate := 0.1
			account := &service.Account{
				ID: 9701, Platform: service.PlatformAnthropic, Type: service.AccountTypeAPIKey,
				Status: service.StatusActive, Schedulable: true, Concurrency: 1, RateMultiplier: &rate,
				Credentials:   map[string]any{"api_key": "test-key"},
				Extra:         map[string]any{"anthropic_passthrough": true},
				AccountGroups: []service.AccountGroup{{AccountID: 9701, GroupID: groupID}},
			}
			ctx, cancel := context.WithTimeout(context.Background(), 4*time.Second)
			t.Cleanup(cancel)
			body := `{"id":"msg_1","type":"message","role":"assistant","model":"claude-sonnet-4.5","content":[{"type":"text","text":"ok"}],"stop_reason":"end_turn","usage":{"input_tokens":3,"output_tokens":5}}`
			if tt.stream {
				body = compatStreamUsagePartialStream + compatStreamUsageCompletion
			}
			upstream := &clientGoneUpstream{disconnectClient: cancel, body: body}
			cfg := &config.Config{RunMode: config.RunModeSimple}
			snapshot := service.NewSchedulerSnapshotService(&fakeSchedulerCache{accounts: []*service.Account{account}}, nil, nil, nil, nil)
			gw := service.NewGatewayService(
				nil, &fakeGroupRepo{group: group}, nil, nil, nil, nil, nil, &stickyWritebackCache{}, cfg,
				snapshot, nil, service.NewBillingService(cfg, nil), nil, nil, nil, upstream,
				&service.DeferredService{}, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil, nil,
			)
			billingCache := service.NewBillingCacheService(nil, nil, nil, nil, nil, nil, cfg, nil)
			t.Cleanup(billingCache.Stop)
			h := &GatewayHandler{
				gatewayService: gw, billingCacheService: billingCache, cfg: cfg, maxAccountSwitches: 1,
				concurrencyHelper: NewConcurrencyHelper(service.NewConcurrencyService(&fakeConcurrencyCache{}), SSEPingFormatClaude, 0),
			}
			requestBody := `{"model":"claude-sonnet-4.5","max_tokens":16,"stream":false,"messages":[{"role":"user","content":"client gone test"}]}`
			if tt.stream {
				requestBody = strings.Replace(requestBody, `"stream":false`, `"stream":true`, 1)
			}
			rec := httptest.NewRecorder()
			c, _ := gin.CreateTestContext(rec)
			c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", strings.NewReader(requestBody)).WithContext(ctx)
			c.Request.Header.Set("Content-Type", "application/json")
			key := &service.APIKey{ID: 9702, UserID: 9703, GroupID: &groupID, Group: group, User: &service.User{ID: 9703, Balance: 100}}
			c.Set(string(middleware.ContextKeyAPIKey), key)
			c.Set(string(middleware.ContextKeyUser), middleware.AuthSubject{UserID: 9703})

			h.Messages(c)

			require.Equal(t, 1, upstream.calls, "a disconnected client must not trigger failover to another account")
			require.ErrorIs(t, ctx.Err(), context.Canceled)
			require.NoError(t, upstream.upstreamCtxErr, "the upstream request must outlive the client")
			require.True(t, upstream.bodyRead, "the upstream body (with usage) must be read for billing")
		})
	}
}
