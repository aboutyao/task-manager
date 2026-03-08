# 任务管理系统

一个简单的全栈任务管理应用，使用 Go 语言开发后端 API，原生 HTML/CSS/JavaScript 开发前端界面。

## 📁 项目结构

```
multi-agent-demo/
├── backend/
│   └── main.go          # Go 后端服务（RESTful API）
├── frontend/
│   └── index.html       # 前端页面（单页应用）
├── docs/
│   ├── API_TEST.md      # API 测试文档
│   └── README.md        # 项目说明文档（本文件）
└── deploy.sh            # 部署脚本
```

### 目录说明

- **backend/** - Go 语言编写的 REST API 服务端
  - 提供任务的增删改查接口
  - 数据存储在内存中（适合演示）
  - 支持 CORS 跨域
  
- **frontend/** - 前端用户界面
  - 纯 HTML/CSS/JavaScript 实现
  - 响应式设计，支持移动端
  - 无需构建工具，直接打开即可使用

- **docs/** - 项目文档
  - API_TEST.md - 详细的 API 测试用例和 curl 示例
  - README.md - 项目说明文档

## 🚀 快速开始

### 环境要求

- **Go 1.18+** - 用于运行后端服务
- **现代浏览器** - 用于访问前端页面（Chrome, Firefox, Safari, Edge）
- **curl** (可选) - 用于测试 API

### 启动后端服务

1. 进入后端目录：
```bash
cd backend
```

2. 运行 Go 服务：
```bash
go run main.go
```

3. 服务启动后会显示以下信息：
```
🚀 Task Manager API Server starting on http://localhost:8080
📋 API Endpoints:
   GET    /api/tasks     - 获取所有任务
   POST   /api/tasks     - 创建任务
   GET    /api/tasks/{id} - 获取单个任务
   PUT    /api/tasks/{id} - 更新任务
   DELETE /api/tasks/{id} - 删除任务
   GET    /api/health    - 健康检查
```

4. 验证后端是否正常运行：
```bash
curl http://localhost:8080/api/health
```

### 访问前端页面

#### 方式一：直接打开文件

1. 在项目根目录下，找到 `frontend/index.html`
2. 双击文件，或使用浏览器打开：
   - 文件路径：`file:///path/to/multi-agent-demo/frontend/index.html`
   
#### 方式二：使用本地服务器（推荐）

为了获得更好的体验，可以使用简单的 HTTP 服务器：

```bash
# 进入前端目录
cd frontend

# Python 3
python -m http.server 3000

# 或 Node.js
npx serve -p 3000

# 或 PHP
php -S localhost:3000
```

然后访问 `http://localhost:3000`

#### 方式三：使用部署脚本

```bash
./deploy.sh
```

脚本会自动启动后端服务，并在浏览器中打开前端页面。

## 📚 接口文档

### 基础信息

- **基础 URL**: `http://localhost:8080/api`
- **数据格式**: JSON
- **编码**: UTF-8

### API 端点概览

| 方法 | 端点 | 描述 |
|------|------|------|
| GET | `/api/health` | 健康检查 |
| GET | `/api/tasks` | 获取所有任务 |
| POST | `/api/tasks` | 创建新任务 |
| GET | `/api/tasks/{id}` | 获取单个任务 |
| PUT | `/api/tasks/{id}` | 更新任务 |
| DELETE | `/api/tasks/{id}` | 删除任务 |

### 任务对象结构

```json
{
  "id": 1,
  "title": "任务标题",
  "description": "任务描述",
  "status": "pending",
  "priority": "high",
  "created_at": "2024-01-15T10:00:00Z",
  "updated_at": "2024-01-15T10:00:00Z"
}
```

### 状态枚举

- `pending` - 待办
- `in_progress` - 进行中
- `completed` - 已完成

### 优先级枚举

- `high` - 高
- `medium` - 中
- `low` - 低

## 🧪 测试 API

详细的 API 测试文档请查看：[API_TEST.md](./API_TEST.md)

快速测试示例：

```bash
# 获取所有任务
curl http://localhost:8080/api/tasks

# 创建任务
curl -X POST http://localhost:8080/api/tasks \
  -H "Content-Type: application/json" \
  -d '{"title": "新任务", "priority": "high"}'

# 更新任务状态
curl -X PUT http://localhost:8080/api/tasks/1 \
  -H "Content-Type: application/json" \
  -d '{"status": "completed"}'

# 删除任务
curl -X DELETE http://localhost:8080/api/tasks/1
```

## 🔧 开发说明

### 后端开发

后端使用 Go 标准库 `net/http` 实现，无需额外依赖：

```bash
# 开发模式运行（热重载可使用 air）
go run main.go

# 编译为可执行文件
go build -o task-server main.go

# 运行编译后的程序
./task-server
```

### 前端开发

前端为纯静态页面，可直接编辑：

```
frontend/
└── index.html    # 包含 HTML + CSS + JavaScript
```

如需修改样式或功能，直接编辑 `index.html` 文件即可。

## 📦 部署

### 本地部署

使用提供的部署脚本：

```bash
chmod +x deploy.sh
./deploy.sh
```

### 手动部署

1. 启动后端：
```bash
cd backend && go run main.go &
```

2. 启动前端（可选，也可直接打开文件）：
```bash
cd frontend && python -m http.server 3000 &
```

3. 在浏览器中打开前端页面

## 🛠️ 技术栈

- **后端**: Go (标准库)
- **前端**: HTML5, CSS3, JavaScript (ES6+)
- **通信**: REST API + JSON
- **数据存储**: 内存存储（演示用）

## 📝 注意事项

1. **数据持久化**: 当前版本数据存储在内存中，服务重启后数据会丢失。如需持久化，可修改为数据库存储（如 SQLite, MySQL, PostgreSQL）。

2. **端口冲突**: 默认后端端口为 8080。如果端口被占用，可修改 `main.go` 中的 `port` 变量。

3. **跨域问题**: 后端已启用 CORS，支持所有来源。生产环境建议配置具体的允许域名。

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📄 许可证

MIT License
