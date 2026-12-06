package handler

import (
	"context"
	"errors"
	"sync"
	"time"
)

// nonStreamingClientGoneGrace 是同步（非流式）请求在客户端断开后，继续等待上游完成的最长时间。
//
// 同步请求要等上游生成完整回答才返回响应头，耗时可达数分钟。客户端（或其前置代理）
// 先超时断开时，若随之取消上游请求，上游通常已开始推理并计费，而网关读不到 usage、
// 不写使用记录，造成"上游扣费、用户未扣费"的漏计费。流式路径已有断开后继续 drain
// 上游入账的逻辑，同步路径在此补齐：断开后仍保持上游请求，最多再等这段宽限时间。
const nonStreamingClientGoneGrace = 10 * time.Minute

// errNonStreamingClientGoneGraceExpired 是宽限期耗尽时 forward 生命周期的取消原因。
var errNonStreamingClientGoneGraceExpired = errors.New("client disconnected and non-streaming upstream grace period expired")

// forwardLifetime 是本次请求转发上游、持有并发槽位所用的生命周期。
//
//   - 流式请求：done 为 nil，跟随请求 context，客户端断开即取消（流式路径自行 drain 入账）。
//   - 同步请求：客户端断开（请求 context 取消）后不立即取消，而是在宽限期后取消；
//     release 调用后立即取消并回收定时器。
//
// done 只承载取消语义；请求级 value 始终通过 bind 从当前的 c.Request.Context() 读取
// （failover 兜底分组会替换请求 context 的 value）。
type forwardLifetime struct {
	done context.Context
}

// newForwardLifetime 为请求创建 forward 生命周期；release 必须在 handler 返回前调用。
func newForwardLifetime(parent context.Context, stream bool, grace time.Duration) (forwardLifetime, func()) {
	if parent == nil || stream {
		return forwardLifetime{}, func() {}
	}
	done, cancel := context.WithCancelCause(context.WithoutCancel(parent))
	var (
		mu       sync.Mutex
		timer    *time.Timer
		released bool
	)
	stop := context.AfterFunc(parent, func() {
		mu.Lock()
		defer mu.Unlock()
		if released {
			return
		}
		if grace <= 0 {
			cancel(errNonStreamingClientGoneGraceExpired)
			return
		}
		timer = time.AfterFunc(grace, func() { cancel(errNonStreamingClientGoneGraceExpired) })
	})
	release := func() {
		_ = stop()
		mu.Lock()
		released = true
		if timer != nil {
			timer.Stop()
		}
		mu.Unlock()
		cancel(context.Canceled)
	}
	return forwardLifetime{done: done}, release
}

// bind 返回读取 values 的 value、按 forward 生命周期取消的 context；流式请求原样返回 values。
func (l forwardLifetime) bind(values context.Context) context.Context {
	if l.done == nil || values == nil {
		return values
	}
	return forwardLifetimeContext{Context: l.done, values: values}
}

// slotContext 返回并发槽位"断开即释放"兜底所监听的 context：同步请求在上游仍运行时
// 继续占用槽位，流式请求跟随请求 context。
func (l forwardLifetime) slotContext(request context.Context) context.Context {
	if l.done == nil {
		return request
	}
	return l.done
}

// forwardLifetimeContext 读取 values 的 value，取消/截止语义来自内嵌的生命周期 context。
type forwardLifetimeContext struct {
	context.Context
	values context.Context
}

func (c forwardLifetimeContext) Value(key any) any {
	return c.values.Value(key)
}
