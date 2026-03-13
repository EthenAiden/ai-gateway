package discovery

import (
	"context"
	"encoding/json"
	"fmt"
	"sync"
	"time"

	clientv3 "go.etcd.io/etcd/client/v3"
)

// ServiceInfo 服务信息
type ServiceInfo struct {
	Name     string `json:"name"`
	Endpoint string `json:"endpoint"`
	Weight   int    `json:"weight"`
	Type     string `json:"type"` // text, image, agent
}

// ServiceDiscovery 服务发现管理器
type ServiceDiscovery struct {
	client   *clientv3.Client
	services map[string][]ServiceInfo
	mu       sync.RWMutex
	prefix   string
}

// NewServiceDiscovery 创建服务发现实例
func NewServiceDiscovery(endpoints []string, dialTimeout time.Duration) (*ServiceDiscovery, error) {
	client, err := clientv3.New(clientv3.Config{
		Endpoints:   endpoints,
		DialTimeout: dialTimeout,
	})
	if err != nil {
		return nil, err
	}

	sd := &ServiceDiscovery{
		client:   client,
		services: make(map[string][]ServiceInfo),
		prefix:   "/ai-gateway/services/",
	}

	return sd, nil
}

// Register 注册服务到etcd
func (sd *ServiceDiscovery) Register(ctx context.Context, service ServiceInfo, ttl int64) error {
	lease, err := sd.client.Grant(ctx, ttl)
	if err != nil {
		return err
	}

	data, err := json.Marshal(service)
	if err != nil {
		return err
	}

	key := fmt.Sprintf("%s%s/%s", sd.prefix, service.Type, service.Name)
	_, err = sd.client.Put(ctx, key, string(data), clientv3.WithLease(lease.ID))
	if err != nil {
		return err
	}

	// 保持心跳
	ch, err := sd.client.KeepAlive(ctx, lease.ID)
	if err != nil {
		return err
	}

	go func() {
		for range ch {
			// 心跳保持
		}
	}()

	return nil
}

// Watch 监听服务变化
func (sd *ServiceDiscovery) Watch(ctx context.Context) {
	watchChan := sd.client.Watch(ctx, sd.prefix, clientv3.WithPrefix())

	for watchResp := range watchChan {
		for _, event := range watchResp.Events {
			var service ServiceInfo
			if err := json.Unmarshal(event.Kv.Value, &service); err != nil {
				continue
			}

			sd.mu.Lock()
			switch event.Type {
			case clientv3.EventTypePut:
				sd.addService(service)
			case clientv3.EventTypeDelete:
				sd.removeService(service)
			}
			sd.mu.Unlock()
		}
	}
}

// GetServices 获取指定类型的所有服务
func (sd *ServiceDiscovery) GetServices(serviceType string) []ServiceInfo {
	sd.mu.RLock()
	defer sd.mu.RUnlock()
	return sd.services[serviceType]
}

// addService 添加服务
func (sd *ServiceDiscovery) addService(service ServiceInfo) {
	services := sd.services[service.Type]
	for i, s := range services {
		if s.Name == service.Name {
			services[i] = service
			return
		}
	}
	sd.services[service.Type] = append(services, service)
}

// removeService 移除服务
func (sd *ServiceDiscovery) removeService(service ServiceInfo) {
	services := sd.services[service.Type]
	for i, s := range services {
		if s.Name == service.Name {
			sd.services[service.Type] = append(services[:i], services[i+1:]...)
			return
		}
	}
}

// Close 关闭连接
func (sd *ServiceDiscovery) Close() error {
	return sd.client.Close()
}

