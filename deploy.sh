#!/bin/bash

# 任务管理系统部署脚本
# 此脚本会自动启动后端服务，并提供访问信息

set -e  # 遇到错误立即退出

echo "=============================================="
echo "🚀 任务管理系统 - 部署脚本"
echo "=============================================="

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 获取脚本所在目录
SCRIPT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
PROJECT_DIR="$(dirname "$SCRIPT_DIR")"

echo -e "${BLUE}📁 项目目录: $PROJECT_DIR${NC}"

# 检查 Go 是否安装
if ! command -v go &> /dev/null; then
    echo -e "${RED}❌ 错误: 未检测到 Go 环境${NC}"
    echo "请先安装 Go 1.18 或更高版本:"
    echo "  - macOS: brew install go"
    echo "  - Ubuntu: sudo apt install golang-go"
    echo "  - 其他: https://golang.org/dl/"
    exit 1
fi

GO_VERSION=$(go version | awk '{print $3}' | sed 's/go//')
echo -e "${GREEN}✅ Go 版本: $GO_VERSION${NC}"

# 检查后端目录是否存在
BACKEND_DIR="$PROJECT_DIR/backend"
if [ ! -d "$BACKEND_DIR" ]; then
    echo -e "${RED}❌ 错误: 后端目录不存在: $BACKEND_DIR${NC}"
    exit 1
fi

# 检查 main.go 是否存在
if [ ! -f "$BACKEND_DIR/main.go" ]; then
    echo -e "${RED}❌ 错误: main.go 不存在${NC}"
    exit 1
fi

# 检查端口是否被占用
PORT=8080
if lsof -Pi :$PORT -sTCP:LISTEN -t >/dev/null 2>&1; then
    echo -e "${YELLOW}⚠️  警告: 端口 $PORT 已被占用${NC}"
    echo "请先停止占用该端口的服务，或使用其他端口"
    exit 1
fi

echo ""
echo -e "${BLUE}📦 步骤 1/2: 编译后端服务...${NC}"
cd "$BACKEND_DIR"

# 编译
if go build -o task-server main.go; then
    echo -e "${GREEN}✅ 编译成功${NC}"
else
    echo -e "${RED}❌ 编译失败${NC}"
    exit 1
fi

echo ""
echo -e "${BLUE}🚀 步骤 2/2: 启动后端服务...${NC}"

# 在后台启动服务
./task-server &
SERVER_PID=$!

# 等待服务启动
sleep 2

# 检查服务是否成功启动
if kill -0 $SERVER_PID 2>/dev/null; then
    echo -e "${GREEN}✅ 服务启动成功 (PID: $SERVER_PID)${NC}"
else
    echo -e "${RED}❌ 服务启动失败${NC}"
    exit 1
fi

echo ""
echo "=============================================="
echo -e "${GREEN}🎉 部署完成！${NC}"
echo "=============================================="
echo ""
echo -e "${BLUE}🔗 访问地址:${NC}"
echo ""
echo -e "  📋 ${YELLOW}API 基础地址:${NC}"
echo -e "     ${GREEN}http://localhost:$PORT/api${NC}"
echo ""
echo -e "  🌐 ${YELLOW}前端页面 (直接打开):${NC}"
echo -e "     ${GREEN}$PROJECT_DIR/frontend/index.html${NC}"
echo ""
echo -e "  📖 ${YELLOW}API 文档:${NC}"
echo -e "     ${GREEN}$PROJECT_DIR/docs/API_TEST.md${NC}"
echo ""
echo -e "  ❤️  ${YELLOW}健康检查:${NC}"
echo -e "     ${GREEN}http://localhost:$PORT/api/health${NC}"
echo ""
echo "=============================================="
echo -e "${BLUE}📋 API 端点:${NC}"
echo "=============================================="
echo -e "  ${GREEN}GET    /api/tasks${NC}      - 获取所有任务"
echo -e "  ${GREEN}POST   /api/tasks${NC}      - 创建任务"
echo -e "  ${GREEN}GET    /api/tasks/{id}${NC} - 获取单个任务"
echo -e "  ${GREEN}PUT    /api/tasks/{id}${NC} - 更新任务"
echo -e "  ${GREEN}DELETE /api/tasks/{id}${NC} - 删除任务"
echo -e "  ${GREEN}GET    /api/health${NC}     - 健康检查"
echo ""
echo "=============================================="
echo -e "${YELLOW}💡 提示:${NC}"
echo "  - 使用 Ctrl+C 停止服务"
echo "  - 后端服务将在后台运行"
echo "  - 数据存储在内存中，重启后数据会丢失"
echo "=============================================="
echo ""

# 保存 PID 到文件，方便后续停止
echo $SERVER_PID > "$PROJECT_DIR/.server.pid"

# 尝试打开浏览器（仅在 macOS 和 Linux 桌面环境）
if command -v xdg-open &> /dev/null; then
    xdg-open "http://localhost:$PORT/api/health" &
elif command -v open &> /dev/null; then
    open "http://localhost:$PORT/api/health" &
fi

# 等待服务结束
wait $SERVER_PID
