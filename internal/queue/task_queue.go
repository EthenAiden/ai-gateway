package queue

import (
	"context"
	"encoding/json"
	"time"

	"github.com/segmentio/kafka-go"
)

// TaskQueue 任务队列管理器
type TaskQueue struct {
	writer          *kafka.Writer
	reader          *kafka.Reader
	dlqWriter       *kafka.Writer
	brokers         []string
	topic           string
	deadLetterTopic string
}

// Task 任务结构
type Task struct {
	ID          string                 `json:"id"`
	Type        string                 `json:"type"` // inpainting, text, etc
	Payload     map[string]interface{} `json:"payload"`
	Priority    int                    `json:"priority"`
	RetryCount  int                    `json:"retry_count"`
	MaxRetry    int                    `json:"max_retry"`
	CreatedAt   time.Time              `json:"created_at"`
	ScheduledAt time.Time              `json:"scheduled_at"`
}

// NewTaskQueue 创建任务队列实例
func NewTaskQueue(brokers []string, topic, groupID, dlqTopic string) *TaskQueue {
	writer := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        topic,
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
		Async:        false,
	}

	reader := kafka.NewReader(kafka.ReaderConfig{
		Brokers:        brokers,
		Topic:          topic,
		GroupID:        groupID,
		MinBytes:       10e3,
		MaxBytes:       10e6,
		CommitInterval: time.Second,
	})

	dlqWriter := &kafka.Writer{
		Addr:         kafka.TCP(brokers...),
		Topic:        dlqTopic,
		Balancer:     &kafka.LeastBytes{},
		RequiredAcks: kafka.RequireAll,
	}

	return &TaskQueue{
		writer:          writer,
		reader:          reader,
		dlqWriter:       dlqWriter,
		brokers:         brokers,
		topic:           topic,
		deadLetterTopic: dlqTopic,
	}
}

// Publish 发布任务到队列
func (q *TaskQueue) Publish(ctx context.Context, task *Task) error {
	data, err := json.Marshal(task)
	if err != nil {
		return err
	}

	return q.writer.WriteMessages(ctx, kafka.Message{
		Key:   []byte(task.ID),
		Value: data,
		Time:  time.Now(),
	})
}

// Consume 消费任务
func (q *TaskQueue) Consume(ctx context.Context, handler func(*Task) error) error {
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		default:
			msg, err := q.reader.FetchMessage(ctx)
			if err != nil {
				continue
			}

			var task Task
			if err := json.Unmarshal(msg.Value, &task); err != nil {
				q.reader.CommitMessages(ctx, msg)
				continue
			}

			// 处理任务
			if err := handler(&task); err != nil {
				// 重试逻辑
				if task.RetryCount < task.MaxRetry {
					task.RetryCount++
					task.ScheduledAt = time.Now().Add(q.calculateBackoff(task.RetryCount))
					q.Publish(ctx, &task)
				} else {
					// 发送到死信队列
					q.sendToDLQ(ctx, &task)
				}
			}

			q.reader.CommitMessages(ctx, msg)
		}
	}
}

// calculateBackoff 计算指数退避时间
func (q *TaskQueue) calculateBackoff(retryCount int) time.Duration {
	backoff := time.Duration(1<<uint(retryCount)) * time.Second
	if backoff > 60*time.Second {
		backoff = 60 * time.Second
	}
	return backoff
}

// sendToDLQ 发送到死信队列
func (q *TaskQueue) sendToDLQ(ctx context.Context, task *Task) error {
	data, err := json.Marshal(task)
	if err != nil {
		return err
	}

	return q.dlqWriter.WriteMessages(ctx, kafka.Message{
		Key:   []byte(task.ID),
		Value: data,
		Time:  time.Now(),
	})
}

// Close 关闭队列连接
func (q *TaskQueue) Close() error {
	q.writer.Close()
	q.reader.Close()
	q.dlqWriter.Close()
	return nil
}

