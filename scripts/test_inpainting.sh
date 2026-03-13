#!/bin/bash

# 测试图像重绘接口
echo "=== 测试图像重绘接口 ==="

# 创建测试任务
RESPONSE=$(curl -s -X POST http://localhost:8080/api/v1/inpainting \
  -H "Content-Type: application/json" \
  -d '{
    "image_data": "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
    "mask_data": "iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAYAAAAfFcSJAAAADUlEQVR42mNk+M9QDwADhgGAWjR9awAAAABJRU5ErkJggg==",
    "prompt": "a beautiful sunset over mountains",
    "coordinates": {
      "x": 100,
      "y": 100,
      "width": 200,
      "height": 200
    },
    "width": 512,
    "height": 512
  }')

echo "创建任务响应: $RESPONSE"

# 提取 task_id
TASK_ID=$(echo $RESPONSE | grep -o '"task_id":"[^"]*"' | cut -d'"' -f4)

if [ -z "$TASK_ID" ]; then
  echo "错误: 无法获取 task_id"
  exit 1
fi

echo "任务 ID: $TASK_ID"

# 轮询查询任务状态
echo -e "\n=== 查询任务状态 ==="
for i in {1..10}; do
  echo "第 $i 次查询..."
  STATUS=$(curl -s http://localhost:8080/api/v1/task/$TASK_ID)
  echo "任务状态: $STATUS"
  
  # 检查是否完成
  if echo "$STATUS" | grep -q '"status":"completed"'; then
    echo "任务已完成！"
    break
  fi
  
  if echo "$STATUS" | grep -q '"status":"failed"'; then
    echo "任务失败！"
    break
  fi
  
  sleep 2
done

echo -e "\n=== 测试完成 ==="

