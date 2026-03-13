package handler

import (
	"bytes"
	"context"
	"time"

	"ai-gateway/internal/inpainting"
	"ai-gateway/internal/limiter"
	"ai-gateway/internal/model"
	"ai-gateway/internal/queue"
	"ai-gateway/internal/repository"
	"ai-gateway/internal/router"
	"ai-gateway/internal/sse"

	"github.com/cloudwego/hertz/pkg/app"
	"github.com/google/uuid"
)

// GatewayHandler 网关处理器
type GatewayHandler struct {
	router            *router.Router
	limiter           *limiter.Limiter
	sseHandler        *sse.StreamHandler
	taskQueue         *queue.TaskQueue
	inpaintingService *inpainting.InpaintingService
	repo              *repository.Repository
}

// NewGatewayHandler 创建网关处理器实例
func NewGatewayHandler(
	r *router.Router,
	l *limiter.Limiter,
	sh *sse.StreamHandler,
	tq *queue.TaskQueue,
	is *inpainting.InpaintingService,
	repo *repository.Repository,
) *GatewayHandler {
	return &GatewayHandler{
		router:            r,
		limiter:           l,
		sseHandler:        sh,
		taskQueue:         tq,
		inpaintingService: is,
		repo:              repo,
	}
}

// HandleTextStream 处理文本流式请求
func (h *GatewayHandler) HandleTextStream(ctx context.Context, c *app.RequestContext) {
	traceID := uuid.New().String()
	c.Response.Header.Set("X-Trace-ID", traceID)

	// 并发限流检查
	release, err := h.limiter.CheckConcurrent(ctx)
	if err != nil {
		c.JSON(429, map[string]string{"error": "concurrent limit exceeded"})
		return
	}
	defer release()

	// Token限流检查（简化处理，实际应从请求中解析）
	if err := h.limiter.CheckToken(ctx, 100); err != nil {
		c.JSON(429, map[string]string{"error": "token limit exceeded"})
		return
	}

	// 路由到文本模型服务
	service, err := h.router.Route("text")
	if err != nil {
		c.JSON(503, map[string]string{"error": "no available service"})
		return
	}

	startTime := time.Now()

	// 代理流式响应
	body := bytes.NewReader(c.Request.Body())
	if err := h.sseHandler.ProxyStream(ctx, c, service.Endpoint+"/v1/chat/completions", body); err != nil {
		h.logRequest(ctx, traceID, "text", service.Name, service.Endpoint, 0, time.Since(startTime), "failed", err.Error())
		return
	}

	h.logRequest(ctx, traceID, "text", service.Name, service.Endpoint, 100, time.Since(startTime), "success", "")
}

// HandleInpainting 处理图像重绘请求
func (h *GatewayHandler) HandleInpainting(ctx context.Context, c *app.RequestContext) {
	traceID := uuid.New().String()
	c.Response.Header.Set("X-Trace-ID", traceID)

	var req inpainting.InpaintRequest
	if err := c.BindJSON(&req); err != nil {
		c.JSON(400, map[string]string{"error": "invalid request"})
		return
	}

	// 创建异步任务
	taskID := uuid.New().String()
	task := &queue.Task{
		ID:       taskID,
		Type:     "inpainting",
		Priority: 1,
		MaxRetry: 3,
		Payload: map[string]interface{}{
			"image_data":  req.ImageData,
			"mask_data":   req.MaskData,
			"prompt":      req.Prompt,
			"coordinates": req.Coordinates,
			"width":       req.Width,
			"height":      req.Height,
		},
		CreatedAt:   time.Now(),
		ScheduledAt: time.Now(),
	}

	// 发布到Kafka队列
	if err := h.taskQueue.Publish(ctx, task); err != nil {
		c.JSON(500, map[string]string{"error": "failed to queue task"})
		return
	}

	// 保存任务记录
	taskRecord := &model.TaskRecord{
		TaskID:     taskID,
		TraceID:    traceID,
		TaskType:   "inpainting",
		Status:     "pending",
		Priority:   task.Priority,
		MaxRetry:   task.MaxRetry,
		RetryCount: 0,
	}
	h.repo.CreateTaskRecord(ctx, taskRecord)

	c.JSON(202, map[string]string{
		"task_id":  taskID,
		"trace_id": traceID,
		"status":   "pending",
	})
}

// HandleTaskStatus 查询任务状态
func (h *GatewayHandler) HandleTaskStatus(ctx context.Context, c *app.RequestContext) {
	taskID := c.Param("task_id")

	task, err := h.repo.GetTaskByID(ctx, taskID)
	if err != nil {
		c.JSON(404, map[string]string{"error": "task not found"})
		return
	}

	c.JSON(200, task)
}

// logRequest 记录请求日志
func (h *GatewayHandler) logRequest(ctx context.Context, traceID, taskType, modelName, endpoint string, tokens int, duration time.Duration, status, errMsg string) {
	log := &model.RequestLog{
		TraceID:      traceID,
		TaskType:     taskType,
		ModelName:    modelName,
		Endpoint:     endpoint,
		TokensUsed:   tokens,
		Duration:     duration.Milliseconds(),
		Status:       status,
		ErrorMessage: errMsg,
	}
	h.repo.CreateRequestLog(ctx, log)
}

