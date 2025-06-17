# Git Auto Deploy 测试脚本 (PowerShell)
# 用于在Windows上运行各种类型的测试

param(
    [switch]$SkipBenchmark,
    [switch]$SkipLint,
    [switch]$Verbose
)

$ErrorActionPreference = "Stop"

Write-Host "🚀 开始运行 Git Auto Deploy 测试套件" -ForegroundColor Cyan
Write-Host "==========================================" -ForegroundColor Cyan

function Write-Step {
    param([string]$Message)
    Write-Host "===> $Message" -ForegroundColor Blue
}

function Write-Success {
    param([string]$Message)
    Write-Host "✅ $Message" -ForegroundColor Green
}

function Write-Warning {
    param([string]$Message)
    Write-Host "⚠️  $Message" -ForegroundColor Yellow
}

function Write-Error {
    param([string]$Message)
    Write-Host "❌ $Message" -ForegroundColor Red
}

# 检查Go是否安装
Write-Step "检查Go环境"
try {
    $goVersion = go version
    Write-Success "Go环境正常: $goVersion"
} catch {
    Write-Error "Go未安装或不在PATH中"
    exit 1
}

# 检查依赖
Write-Step "更新依赖"
go mod tidy
if ($LASTEXITCODE -ne 0) {
    Write-Error "依赖更新失败"
    exit 1
}
Write-Success "依赖更新完成"

# 运行单元测试
Write-Step "运行单元测试"
if ($Verbose) {
    go test -v -race ./...
} else {
    go test -race ./...
}
if ($LASTEXITCODE -ne 0) {
    Write-Error "单元测试失败"
    exit 1
}
Write-Success "单元测试通过"

# 生成测试覆盖率
Write-Step "生成测试覆盖率报告"
go test -v -race -coverprofile=coverage.out ./...
if ($LASTEXITCODE -ne 0) {
    Write-Error "覆盖率测试失败"
    exit 1
}

go tool cover -html=coverage.out -o coverage.html
$coverage = (go tool cover -func=coverage.out | Select-Object -Last 1).Split()[-1]
Write-Success "测试覆盖率: $coverage"
Write-Success "覆盖率报告已生成: coverage.html"

# 运行基准测试
if (-not $SkipBenchmark) {
    Write-Step "运行基准测试"
    go test -bench=. -benchmem ./...
    if ($LASTEXITCODE -eq 0) {
        Write-Success "基准测试完成"
    } else {
        Write-Warning "基准测试有问题，但继续执行"
    }
}

# 构建项目确保编译通过
Write-Step "测试项目构建"
go build -o git-auto-deploy-test.exe cmd/server/main.go
if ($LASTEXITCODE -ne 0) {
    Write-Error "项目构建失败"
    exit 1
}
Write-Success "项目构建成功"
Remove-Item git-auto-deploy-test.exe -ErrorAction SilentlyContinue

# 代码静态检查
if (-not $SkipLint) {
    Write-Step "运行代码静态检查"
    if (Get-Command golangci-lint -ErrorAction SilentlyContinue) {
        golangci-lint run
        if ($LASTEXITCODE -eq 0) {
            Write-Success "代码静态检查通过"
        } else {
            Write-Warning "代码静态检查发现问题，请检查"
        }
    } else {
        Write-Warning "golangci-lint未安装，跳过静态检查"
        Write-Host "安装命令: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest" -ForegroundColor Gray
    }
}

Write-Host ""
Write-Host "==========================================" -ForegroundColor Cyan
Write-Host "🎉 所有测试完成！" -ForegroundColor Green
Write-Host ""
Write-Host "生成的文件:" -ForegroundColor Cyan
Write-Host "  - coverage.out: 覆盖率数据文件"
Write-Host "  - coverage.html: 覆盖率HTML报告"
Write-Host ""
Write-Host "下一步:" -ForegroundColor Cyan
Write-Host "  1. 打开 coverage.html 查看测试覆盖率"
Write-Host "  2. 如有测试失败，请检查相关代码"
Write-Host "  3. 运行 .\git-auto-deploy.exe -c config.test.json 启动测试服务器"
Write-Host "  4. 运行集成测试: go test -v ./test/integration/" 