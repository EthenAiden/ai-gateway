package sse

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"net/http"

	"github.com/cloudwego/hertz/pkg/app"
)

// StreamHandler SSE流式响应处理器
type StreamHandler struct {
	client *http.Client
}

// NewStreamHandler 创建SSE处理器实例
func NewStreamHandler() *StreamHandler {
	return &StreamHandler{
		client: &http.Client{
			Timeout: 0, // 不设置超时，支持长连接
		},
	}
}

// ProxyStream 代理流式响应到客户端
func (h *StreamHandler) ProxyStream(ctx context.Context, c *app.RequestContext, targetURL string, body io.Reader) error {
	// 创建到后端服务的请求
	req, err := http.NewRequestWithContext(ctx, "POST", targetURL, body)
	if err != nil {
		return err
	}

	// 复制请求头
	for k, v := range c.Request.Header.Header() {
		req.Header.Set(string(k), string(v))
	}
	req.Header.Set("Accept", "text/event-stream")

	// 发送请求
	resp, err := h.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	// 设置SSE响应头
	c.Response.Header.Set("Content-Type", "text/event-stream")
	c.Response.Header.Set("Cache-Control", "no-cache")
	c.Response.Header.Set("Connection", "keep-alive")
	c.Response.Header.Set("X-Accel-Buffering", "no")

	// 流式转发响应
	c.SetStatusCode(resp.StatusCode)
	scanner := bufio.NewScanner(resp.Body)
	for scanner.Scan() {
		line := scanner.Text()
		
		// 写入响应
		if _, err := c.Write([]byte(line + "\n")); err != nil {
			return err
		}
		
		// 立即刷新缓冲区
		c.Flush()
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	return nil
}

// SendEvent 发送SSE事件
func (h *StreamHandler) SendEvent(c *app.RequestContext, event, data string) error {
	if event != "" {
		if _, err := c.Write([]byte(fmt.Sprintf("event: %s\n", event))); err != nil {
			return err
		}
	}
	if _, err := c.Write([]byte(fmt.Sprintf("data: %s\n\n", data))); err != nil {
		return err
	}
	c.Flush()
	return nil
}

// SendError 发送错误事件
func (h *StreamHandler) SendError(c *app.RequestContext, errMsg string) error {
	return h.SendEvent(c, "error", errMsg)
}

// SendComplete 发送完成事件
func (h *StreamHandler) SendComplete(c *app.RequestContext) error {
	return h.SendEvent(c, "complete", "")
}

