#!/bin/bash

# Git Auto Deploy 测试脚本
# 用于运行各种类型的测试

set -e

echo "🚀 开始运行 Git Auto Deploy 测试套件"
echo "=========================================="

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# 打印函数
print_step() {
    echo -e "${BLUE}===> $1${NC}"
}

print_success() {
    echo -e "${GREEN}✅ $1${NC}"
}

print_warning() {
    echo -e "${YELLOW}⚠️  $1${NC}"
}

print_error() {
    echo -e "${RED}❌ $1${NC}"
}

# 检查Go是否安装
print_step "检查Go环境"
if ! command -v go &> /dev/null; then
    print_error "Go未安装或不在PATH中"
    exit 1
fi
print_success "Go环境正常: $(go version)"

# 检查依赖
print_step "更新依赖"
go mod tidy
print_success "依赖更新完成"

# 运行单元测试
print_step "运行单元测试"
if go test -v -race ./...; then
    print_success "单元测试通过"
else
    print_error "单元测试失败"
    exit 1
fi

# 生成测试覆盖率
print_step "生成测试覆盖率报告"
if go test -v -race -coverprofile=coverage.out ./...; then
    go tool cover -html=coverage.out -o coverage.html
    coverage=$(go tool cover -func=coverage.out | tail -1 | awk '{print $3}')
    print_success "测试覆盖率: $coverage"
    print_success "覆盖率报告已生成: coverage.html"
else
    print_error "覆盖率测试失败"
    exit 1
fi

# 运行基准测试
print_step "运行基准测试"
if go test -bench=. -benchmem ./...; then
    print_success "基准测试完成"
else
    print_warning "基准测试有问题，但继续执行"
fi

# 构建项目确保编译通过
print_step "测试项目构建"
if go build -o git-auto-deploy-test cmd/server/main.go; then
    print_success "项目构建成功"
    rm -f git-auto-deploy-test
else
    print_error "项目构建失败"
    exit 1
fi

# 代码静态检查
print_step "运行代码静态检查"
if command -v golangci-lint &> /dev/null; then
    if golangci-lint run; then
        print_success "代码静态检查通过"
    else
        print_warning "代码静态检查发现问题，请检查"
    fi
else
    print_warning "golangci-lint未安装，跳过静态检查"
    echo "安装命令: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest"
fi

echo ""
echo "=========================================="
echo -e "${GREEN}🎉 所有测试完成！${NC}"
echo ""
echo "生成的文件:"
echo "  - coverage.out: 覆盖率数据文件"
echo "  - coverage.html: 覆盖率HTML报告"
echo ""
echo "下一步:"
echo "  1. 打开 coverage.html 查看测试覆盖率"
echo "  2. 如有测试失败，请检查相关代码"
echo "  3. 运行 ./git-auto-deploy -c config.test.json 启动测试服务器"
echo "  4. 运行集成测试: go test -v ./test/integration/" 