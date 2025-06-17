# 变量定义
BINARY_NAME=git-auto-deploy
MAIN_PATH=cmd/server/main.go
GO=go
GOFLAGS=-v
LDFLAGS=-s -w

# 版本信息
VERSION?=dev
GIT_COMMIT=$(shell git rev-parse HEAD 2>/dev/null || echo "unknown")
BUILD_TIME=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ")

# 构建标志
BUILD_FLAGS=-ldflags "${LDFLAGS} -X main.Version=${VERSION} -X main.GitCommit=${GIT_COMMIT} -X main.BuildTime=${BUILD_TIME}"

# 默认目标
.DEFAULT_GOAL := help

# 帮助信息
.PHONY: help
help: ## 显示帮助信息
	@echo "Git Auto Deploy - Makefile 使用说明"
	@echo ""
	@echo "可用目标:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

# 构建
.PHONY: build
build: ## 构建二进制文件
	@echo "正在构建 ${BINARY_NAME}..."
	$(GO) build ${GOFLAGS} ${BUILD_FLAGS} -o ${BINARY_NAME} ${MAIN_PATH}
	@echo "构建完成: ${BINARY_NAME}"

# 安装依赖
.PHONY: deps
deps: ## 下载和安装依赖
	@echo "正在下载依赖..."
	$(GO) mod download
	$(GO) mod tidy
	@echo "依赖安装完成"

# 运行
.PHONY: run
run: ## 运行应用（使用示例配置）
	@echo "正在运行 ${BINARY_NAME}..."
	$(GO) run ${MAIN_PATH} -c config.json.example

# 测试
.PHONY: test
test: ## 运行测试
	@echo "正在运行测试..."
	$(GO) test -v -race -coverprofile=coverage.out ./...

# 测试覆盖率
.PHONY: coverage
coverage: test ## 生成测试覆盖率报告
	@echo "正在生成覆盖率报告..."
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "覆盖率报告已生成: coverage.html"

# 集成测试
.PHONY: test-integration
test-integration: ## 运行集成测试
	@echo "正在运行集成测试..."
	$(GO) test -v ./test/integration/

# 基准测试
.PHONY: benchmark
benchmark: ## 运行基准测试
	@echo "正在运行基准测试..."
	$(GO) test -bench=. -benchmem ./...

# 代码检查
.PHONY: lint
lint: ## 运行代码检查
	@echo "正在运行代码检查..."
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run; \
	else \
		echo "请先安装 golangci-lint: https://golangci-lint.run/usage/install/"; \
	fi

# 格式化代码
.PHONY: fmt
fmt: ## 格式化代码
	@echo "正在格式化代码..."
	$(GO) fmt ./...
	@echo "代码格式化完成"

# 清理
.PHONY: clean
clean: ## 清理构建产物
	@echo "正在清理..."
	@rm -f ${BINARY_NAME}
	@rm -f coverage.out coverage.html
	@echo "清理完成"

# 跨平台构建
.PHONY: build-all
build-all: ## 构建所有平台的二进制文件
	@echo "正在构建多平台版本..."
	@mkdir -p dist
	
	@echo "构建 Linux amd64..."
	GOOS=linux GOARCH=amd64 $(GO) build ${BUILD_FLAGS} -o dist/${BINARY_NAME}-linux-amd64 ${MAIN_PATH}
	
	@echo "构建 Linux arm64..."
	GOOS=linux GOARCH=arm64 $(GO) build ${BUILD_FLAGS} -o dist/${BINARY_NAME}-linux-arm64 ${MAIN_PATH}
	
	@echo "构建 Darwin amd64..."
	GOOS=darwin GOARCH=amd64 $(GO) build ${BUILD_FLAGS} -o dist/${BINARY_NAME}-darwin-amd64 ${MAIN_PATH}
	
	@echo "构建 Darwin arm64..."
	GOOS=darwin GOARCH=arm64 $(GO) build ${BUILD_FLAGS} -o dist/${BINARY_NAME}-darwin-arm64 ${MAIN_PATH}
	
	@echo "构建 Windows amd64..."
	GOOS=windows GOARCH=amd64 $(GO) build ${BUILD_FLAGS} -o dist/${BINARY_NAME}-windows-amd64.exe ${MAIN_PATH}
	
	@echo "多平台构建完成"

# Docker构建
.PHONY: docker-build
docker-build: ## 构建Docker镜像
	@echo "正在构建Docker镜像..."
	docker build -t ${BINARY_NAME}:${VERSION} -t ${BINARY_NAME}:latest .
	@echo "Docker镜像构建完成"

# 安装到系统
.PHONY: install
install: build ## 安装到系统路径
	@echo "正在安装 ${BINARY_NAME}..."
	@sudo cp ${BINARY_NAME} /usr/local/bin/
	@echo "安装完成"

# 卸载
.PHONY: uninstall
uninstall: ## 从系统路径卸载
	@echo "正在卸载 ${BINARY_NAME}..."
	@sudo rm -f /usr/local/bin/${BINARY_NAME}
	@echo "卸载完成"

# 开发模式
.PHONY: dev
dev: ## 开发模式（自动重载）
	@if command -v air >/dev/null 2>&1; then \
		air; \
	else \
		echo "请先安装 air: go install github.com/cosmtrek/air@latest"; \
	fi

# 生成文档
.PHONY: docs
docs: ## 生成文档
	@echo "正在生成文档..."
	@if command -v godoc >/dev/null 2>&1; then \
		echo "文档服务器启动在: http://localhost:6060"; \
		godoc -http=:6060; \
	else \
		echo "请先安装 godoc: go install golang.org/x/tools/cmd/godoc@latest"; \
	fi

.PHONY: all
all: clean deps fmt lint test build ## 执行所有构建步骤 