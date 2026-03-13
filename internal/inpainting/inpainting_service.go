package inpainting

import (
	"bytes"
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"time"

	"github.com/google/uuid"
	"golang.org/x/image/webp"
)

// InpaintingService 图像重绘服务
type InpaintingService struct {
	sdEndpoint   string
	maxRetry     int
	retryBackoff time.Duration
	timeout      time.Duration
	client       *http.Client
}

// InpaintRequest 重绘请求
type InpaintRequest struct {
	ImageData   string      `json:"image_data"`   // base64编码的图像
	MaskData    string      `json:"mask_data"`    // base64编码的掩码
	Prompt      string      `json:"prompt"`       // 提示词
	Coordinates Coordinates `json:"coordinates"`  // 框选坐标
	Width       int         `json:"width"`
	Height      int         `json:"height"`
}

// Coordinates 框选坐标
type Coordinates struct {
	X      int `json:"x"`
	Y      int `json:"y"`
	Width  int `json:"width"`
	Height int `json:"height"`
}

// InpaintResponse 重绘响应
type InpaintResponse struct {
	TaskID    string `json:"task_id"`
	Status    string `json:"status"`
	ImageData string `json:"image_data,omitempty"`
	Error     string `json:"error,omitempty"`
}

// NewInpaintingService 创建图像重绘服务实例
func NewInpaintingService(endpoint string, maxRetry int, backoff, timeout time.Duration) *InpaintingService {
	return &InpaintingService{
		sdEndpoint:   endpoint,
		maxRetry:     maxRetry,
		retryBackoff: backoff,
		timeout:      timeout,
		client: &http.Client{
			Timeout: timeout,
		},
	}
}

// GenerateMask 根据坐标生成掩码图像
func (s *InpaintingService) GenerateMask(imgData []byte, coords Coordinates) ([]byte, error) {
	// 解码原始图像
	img, format, err := image.Decode(bytes.NewReader(imgData))
	if err != nil {
		return nil, err
	}

	// 创建掩码图像（白色背景）
	bounds := img.Bounds()
	mask := image.NewRGBA(bounds)
	draw.Draw(mask, bounds, &image.Uniform{image.White}, image.Point{}, draw.Src)

	// 在指定区域绘制黑色（需要重绘的区域）
	rect := image.Rect(coords.X, coords.Y, coords.X+coords.Width, coords.Y+coords.Height)
	draw.Draw(mask, rect, &image.Uniform{image.Black}, image.Point{}, draw.Src)

	// 编码掩码图像
	var buf bytes.Buffer
	switch format {
	case "png":
		err = png.Encode(&buf, mask)
	case "jpeg", "jpg":
		err = jpeg.Encode(&buf, mask, nil)
	default:
		err = png.Encode(&buf, mask)
	}

	if err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}

// ProcessInpainting 处理图像重绘任务（带重试）
func (s *InpaintingService) ProcessInpainting(ctx context.Context, req *InpaintRequest) (*InpaintResponse, error) {
	taskID := uuid.New().String()
	
	var lastErr error
	for i := 0; i <= s.maxRetry; i++ {
		if i > 0 {
			// 指数退避
			backoff := time.Duration(1<<uint(i-1)) * s.retryBackoff
			select {
			case <-time.After(backoff):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}

		resp, err := s.callSDAPI(ctx, req)
		if err == nil {
			resp.TaskID = taskID
			return resp, nil
		}
		lastErr = err
	}

	return &InpaintResponse{
		TaskID: taskID,
		Status: "failed",
		Error:  lastErr.Error(),
	}, lastErr
}

// callSDAPI 调用Stable Diffusion API
func (s *InpaintingService) callSDAPI(ctx context.Context, req *InpaintRequest) (*InpaintResponse, error) {
	payload := map[string]interface{}{
		"init_images":     []string{req.ImageData},
		"mask":            req.MaskData,
		"prompt":          req.Prompt,
		"width":           req.Width,
		"height":          req.Height,
		"denoising_strength": 0.75,
		"inpainting_fill": 1,
	}

	data, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}

	httpReq, err := http.NewRequestWithContext(ctx, "POST", s.sdEndpoint+"/sdapi/v1/img2img", bytes.NewReader(data))
	if err != nil {
		return nil, err
	}
	httpReq.Header.Set("Content-Type", "application/json")

	resp, err := s.client.Do(httpReq)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("SD API error: %s", string(body))
	}

	var result map[string]interface{}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}

	images, ok := result["images"].([]interface{})
	if !ok || len(images) == 0 {
		return nil, errors.New("no image returned from SD API")
	}

	return &InpaintResponse{
		Status:    "completed",
		ImageData: images[0].(string),
	}, nil
}

// DecodeImage 解码多种格式的图像
func (s *InpaintingService) DecodeImage(data []byte) (image.Image, string, error) {
	img, format, err := image.Decode(bytes.NewReader(data))
	if err == nil {
		return img, format, nil
	}

	// 尝试WebP格式
	img, err = webp.Decode(bytes.NewReader(data))
	if err == nil {
		return img, "webp", nil
	}

	return nil, "", errors.New("unsupported image format")
}

// EncodeToBase64 将图像编码为base64
func (s *InpaintingService) EncodeToBase64(img image.Image, format string) (string, error) {
	var buf bytes.Buffer
	var err error

	switch format {
	case "png":
		err = png.Encode(&buf, img)
	case "jpeg", "jpg":
		err = jpeg.Encode(&buf, img, &jpeg.Options{Quality: 90})
	default:
		err = png.Encode(&buf, img)
	}

	if err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(buf.Bytes()), nil
}

