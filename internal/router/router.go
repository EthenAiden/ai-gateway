package router

import (
	"math/rand"
	"sync"

	"ai-gateway/internal/discovery"
)

// Router 智能路由器
type Router struct {
	discovery *discovery.ServiceDiscovery
	mu        sync.RWMutex
}

// NewRouter 创建路由器实例
func NewRouter(sd *discovery.ServiceDiscovery) *Router {
	return &Router{
		discovery: sd,
	}
}

// Route 根据任务类型和权重路由到具体服务
func (r *Router) Route(taskType string) (*discovery.ServiceInfo, error) {
	services := r.discovery.GetServices(taskType)
	if len(services) == 0 {
		return nil, ErrNoAvailableService
	}

	// 加权随机路由
	return r.weightedRandom(services), nil
}

// weightedRandom 加权随机选择服务
func (r *Router) weightedRandom(services []discovery.ServiceInfo) *discovery.ServiceInfo {
	totalWeight := 0
	for _, s := range services {
		totalWeight += s.Weight
	}

	if totalWeight == 0 {
		return &services[0]
	}

	random := rand.Intn(totalWeight)
	for _, s := range services {
		random -= s.Weight
		if random < 0 {
			return &s
		}
	}

	return &services[len(services)-1]
}

// RouteWithFallback 带故障切换的路由
func (r *Router) RouteWithFallback(taskType string, excludeNames []string) (*discovery.ServiceInfo, error) {
	services := r.discovery.GetServices(taskType)
	if len(services) == 0 {
		return nil, ErrNoAvailableService
	}

	// 过滤掉已失败的服务
	available := make([]discovery.ServiceInfo, 0)
	for _, s := range services {
		excluded := false
		for _, name := range excludeNames {
			if s.Name == name {
				excluded = true
				break
			}
		}
		if !excluded {
			available = append(available, s)
		}
	}

	if len(available) == 0 {
		return nil, ErrNoAvailableService
	}

	return r.weightedRandom(available), nil
}

var ErrNoAvailableService = &RouterError{Message: "no available service"}

// RouterError 路由错误
type RouterError struct {
	Message string
}

func (e *RouterError) Error() string {
	return e.Message
}

