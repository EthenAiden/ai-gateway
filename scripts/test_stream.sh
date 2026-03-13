#!/bin/bash

# 测试文本流式接口
echo "=== 测试文本流式接口 ==="
curl -X POST http://localhost:8080/api/v1/chat/stream \
  -H "Content-Type: application/json" \
  -d '{
    "model": "gpt-3.5-turbo",
    "messages": [
      {"role": "user", "content": "介绍一下人工智能"}
    ],
    "stream": true
  }'

echo -e "\n\n=== 测试完成 ==="

