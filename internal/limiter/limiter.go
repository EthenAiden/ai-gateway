package limiter

import (
	"context"
	"errors"

	sentinel "github.com/alibaba/sentinel-golang/api"
	"github.com/alibaba/sentinel-golang/core/base"
	"github.com/alibaba/sentinel-golang/core/flow"
)

// Limiter 限流器
type Limiter struct {
	tokenQPSLimit   int
	concurrentLimit int
}

// NewLimiter 创建限流器实例
func NewLimiter(tokenQPS, concurrent int) (*Limiter, error) {
	// 初始化Sentinel
	if err := sentinel.InitDefault(); err != nil {
		return nil, err
	}

	limiter := &Limiter{
		tokenQPSLimit:   tokenQPS,
		concurrentLimit: concurrent,
	}

	// 配置Token限流规则
	if err := limiter.setupTokenRule(); err != nil {
		return nil, err
	}

	// 配置并发限流规则
	if err := limiter.setupConcurrentRule(); err != nil {
		return nil, err
	}

	return limiter, nil
}

// setupTokenRule 设置Token限流规则
func (l *Limiter) setupTokenRule() error {
	_, err := flow.LoadRules([]*flow.Rule{
		{
			Resource:               "token_limit",
			TokenCalculateStrategy: flow.Direct,
			ControlBehavior:        flow.Reject,
			Threshold:              float64(l.tokenQPSLimit),
			StatIntervalInMs:       1000,
		},
	})
	return err
}

// setupConcurrentRule 设置并发限流规则
func (l *Limiter) setupConcurrentRule() error {
	_, err := flow.LoadRules([]*flow.Rule{
		{
			Resource:               "concurrent_limit",
			TokenCalculateStrategy: flow.Direct,
			ControlBehavior:        flow.Throttling,
			Threshold:              float64(l.concurrentLimit),
			MaxQueueingTimeMs:      5000,
		},
	})
	return err
}

// CheckToken 检查Token限流
func (l *Limiter) CheckToken(ctx context.Context, tokens int) error {
	entry, err := sentinel.Entry("token_limit", sentinel.WithTrafficType(base.Inbound), sentinel.WithArgs(tokens))
	if err != nil {
		return ErrTokenLimitExceeded
	}
	defer entry.Exit()
	return nil
}

// CheckConcurrent 检查并发限流
func (l *Limiter) CheckConcurrent(ctx context.Context) (func(), error) {
	entry, err := sentinel.Entry("concurrent_limit", sentinel.WithTrafficType(base.Inbound))
	if err != nil {
		return nil, ErrConcurrentLimitExceeded
	}
	return func() { entry.Exit() }, nil
}

var (
	ErrTokenLimitExceeded      = errors.New("token limit exceeded")
	ErrConcurrentLimitExceeded = errors.New("concurrent limit exceeded")
)

