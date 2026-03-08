# 任务管理系统 API 测试文档

## 基础信息

- **基础 URL**: `http://localhost:8080/api`
- **Content-Type**: `application/json`
- **CORS**: 已启用，允许跨域请求

---

## 1. 健康检查

### GET /api/health
检查服务运行状态。

**curl 示例:**
```bash
curl -X GET http://localhost:8080/api/health
```

**预期响应:**
```json
{
  "status": "ok",
  "service": "task-manager",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

---

## 2. 获取所有任务

### GET /api/tasks
获取任务列表中的所有任务。

**curl 示例:**
```bash
curl -X GET http://localhost:8080/api/tasks
```

**预期响应:**
```json
[
  {
    "id": 1,
    "title": "完成API文档",
    "description": "编写完整的API测试文档",
    "status": "pending",
    "priority": "high",
    "created_at": "2024-01-15T10:00:00Z",
    "updated_at": "2024-01-15T10:00:00Z"
  },
  {
    "id": 2,
    "title": "前端页面开发",
    "description": "开发任务管理前端界面",
    "status": "in_progress",
    "priority": "medium",
    "created_at": "2024-01-15T10:05:00Z",
    "updated_at": "2024-01-15T10:05:00Z"
  }
]
```

---

## 3. 创建任务

### POST /api/tasks
创建一个新的任务。

**请求参数:**

| 字段 | 类型 | 必填 | 说明 |
|------|------|------|------|
| title | string | 是 | 任务标题 |
| description | string | 否 | 任务描述 |
| status | string | 否 | 状态: `pending`(默认), `in_progress`, `completed` |
| priority | string | 否 | 优先级: `high`, `medium`(默认), `low` |

**curl 示例 - 创建基本任务:**
```bash
curl -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "测试任务"
  }'
```

**curl 示例 - 创建完整任务:**
```bash
curl -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "title": "完成单元测试",
    "description": "为所有API端点编写单元测试用例",
    "status": "pending",
    "priority": "high"
  }'
```

**预期响应 (201 Created):**
```json
{
  "id": 3,
  "title": "完成单元测试",
  "description": "为所有API端点编写单元测试用例",
  "status": "pending",
  "priority": "high",
  "created_at": "2024-01-15T10:30:00Z",
  "updated_at": "2024-01-15T10:30:00Z"
}
```

**错误响应 (400 Bad Request):**
```bash
curl -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "description": "缺少标题的任务"
  }'
```

```json
{
  "error": "Title is required"
}
```

---

## 4. 获取单个任务

### GET /api/tasks/{id}
根据 ID 获取特定任务的详细信息。

**curl 示例 - 获取存在的任务:**
```bash
curl -X GET http://localhost:8080/api/tasks/1
```

**预期响应:**
```json
{
  "id": 1,
  "title": "完成API文档",
  "description": "编写完整的API测试文档",
  "status": "pending",
  "priority": "high",
  "created_at": "2024-01-15T10:00:00Z",
  "updated_at": "2024-01-15T10:00:00Z"
}
```

**curl 示例 - 获取不存在的任务:**
```bash
curl -X GET http://localhost:8080/api/tasks/999
```

**预期响应 (404 Not Found):**
```json
{
  "error": "Task not found"
}
```

**curl 示例 - 无效的任务ID:**
```bash
curl -X GET http://localhost:8080/api/tasks/abc
```

**预期响应 (400 Bad Request):**
```json
{
  "error": "Invalid task ID"
}
```

---

## 5. 更新任务

### PUT /api/tasks/{id}
更新指定任务的信息。支持部分更新，只需提供需要修改的字段。

**curl 示例 - 更新任务状态为进行中:**
```bash
curl -X PUT http://localhost:8080/api/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{
    "status": "in_progress"
  }'
```

**curl 示例 - 更新多个字段:**
```bash
curl -X PUT http://localhost:8080/api/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{
    "title": "完成API文档（已更新）",
    "description": "更新后的描述内容",
    "status": "completed",
    "priority": "low"
  }'
```

**curl 示例 - 仅更新优先级:**
```bash
curl -X PUT http://localhost:8080/api/tasks/2 \
  -H "Content-Type: application/json" \
  -d '{
    "priority": "high"
  }'
```

**预期响应:**
```json
{
  "id": 1,
  "title": "完成API文档（已更新）",
  "description": "更新后的描述内容",
  "status": "completed",
  "priority": "low",
  "created_at": "2024-01-15T10:00:00Z",
  "updated_at": "2024-01-15T10:35:00Z"
}
```

**错误响应 - 任务不存在:**
```bash
curl -X PUT http://localhost:8080/api/tasks/999 \
  -H "Content-Type: application/json" \
  -d '{"status": "completed"}'
```

```json
{
  "error": "Task not found"
}
```

---

## 6. 删除任务

### DELETE /api/tasks/{id}
删除指定的任务。

**curl 示例 - 删除任务:**
```bash
curl -X DELETE http://localhost:8080/api/tasks/3
```

**预期响应 (200 OK):**
```json
{
  "message": "Task deleted successfully"
}
```

**curl 示例 - 删除不存在的任务:**
```bash
curl -X DELETE http://localhost:8080/api/tasks/999
```

**预期响应 (404 Not Found):**
```json
{
  "error": "Task not found"
}
```

---

## 状态码说明

| 状态码 | 含义 | 场景 |
|--------|------|------|
| 200 | OK | 请求成功（GET, PUT, DELETE） |
| 201 | Created | 资源创建成功（POST） |
| 400 | Bad Request | 请求参数错误 |
| 404 | Not Found | 资源不存在 |
| 405 | Method Not Allowed | HTTP方法不允许 |

---

## 枚举值定义

### 任务状态 (status)
- `pending` - 待办
- `in_progress` - 进行中
- `completed` - 已完成

### 优先级 (priority)
- `high` - 高优先级
- `medium` - 中优先级（默认）
- `low` - 低优先级

---

## 快速测试脚本

将以下命令保存为 `test-api.sh` 并执行：

```bash
#!/bin/bash

echo "=== 任务管理系统 API 测试 ==="

# 健康检查
echo -e "\n1. 健康检查:"
curl -s http://localhost:8080/api/health | jq .

# 获取所有任务
echo -e "\n2. 获取所有任务:"
curl -s http://localhost:8080/api/tasks | jq .

# 创建新任务
echo -e "\n3. 创建新任务:"
curl -s -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d '{"title": "API测试任务", "description": "这是一个测试任务", "priority": "high"}' | jq .

# 获取单个任务 (假设ID=3)
echo -e "\n4. 获取单个任务 (ID=3):"
curl -s http://localhost:8080/api/tasks/3 | jq .

# 更新任务
echo -e "\n5. 更新任务状态:"
curl -s -X PUT http://localhost:8080/api/tasks/3 \
  -H "Content-Type: application/json" \
  -d '{"status": "completed"}' | jq .

# 删除任务
echo -e "\n6. 删除任务:"
curl -s -X DELETE http://localhost:8080/api/tasks/3 | jq .

echo -e "\n=== 测试完成 ==="
```

**注意:** 需要安装 `jq` 工具来格式化 JSON 输出。
