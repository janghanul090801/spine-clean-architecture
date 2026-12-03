package interceptor

import (
	"strings"
	"sync"
	"time"

	"github.com/NARUBROWN/spine/core"
	"github.com/NARUBROWN/spine/pkg/httperr"
	spinectx "github.com/NARUBROWN/spine/pkg/spine"
	"golang.org/x/time/rate"
)

type RateLimitInterceptor struct {
	visitors map[string]*rate.Limiter
	mu       sync.RWMutex
	rate     rate.Limit
	burst    int
}

func NewRateLimitInterceptor() *RateLimitInterceptor {
	rps := 10
	burst := 20

	rl := &RateLimitInterceptor{
		visitors: make(map[string]*rate.Limiter),
		rate:     rate.Limit(rps),
		burst:    burst,
	}

	// 3분마다
	go rl.cleanupVisitors()

	return rl
}

func (rl *RateLimitInterceptor) getVisitor(ip string) *rate.Limiter {
	rl.mu.RLock()
	limiter, exists := rl.visitors[ip]
	rl.mu.RUnlock()

	if !exists {
		limiter = rate.NewLimiter(rl.rate, rl.burst)
		rl.mu.Lock()
		rl.visitors[ip] = limiter
		rl.mu.Unlock()
	}

	return limiter
}

func (rl *RateLimitInterceptor) cleanupVisitors() {
	for {
		time.Sleep(3 * time.Minute)
		rl.mu.Lock()
		rl.visitors = make(map[string]*rate.Limiter)
		rl.mu.Unlock()
	}
}

func (rl *RateLimitInterceptor) PreHandle(ctx spinectx.Ctx, _ core.HandlerMeta) error {
	ip := "unknown"
	if request, ok := ctx.HTTPRequestContext(); ok {
		if forwarded := request.Header("X-Forwarded-For"); forwarded != "" {
			ips := strings.Split(forwarded, ",")
			if len(ips) > 0 {
				ip = strings.TrimSpace(ips[0])
			}
		} else if realIP := request.Header("X-Real-IP"); realIP != "" {
			ip = realIP
		}
	}

	limiter := rl.getVisitor(ip)

	if !limiter.Allow() {
		return &httperr.HTTPError{
			Status:  429,
			Message: "Rate limit exceeded",
		}
	}

	return nil
}

func (*RateLimitInterceptor) PostHandle(spinectx.Ctx, core.HandlerMeta) {}

func (*RateLimitInterceptor) BeforeResponse(spinectx.Ctx, core.HandlerMeta, error) error {
	return nil
}

func (*RateLimitInterceptor) AfterCompletion(spinectx.Ctx, core.HandlerMeta, error) {}
