# Git Auto Deploy

🇨🇳 中文 | [🇺🇸 English](README.en.md)

一个轻量级的基于Webhook的自动化部署工具，支持GitHub、GitLab和Bitbucket。当您的Git仓库收到推送时，自动执行git pull、docker build和docker compose部署。

![Build Status](https://img.shields.io/badge/build-passing-brightgreen)
![Go Version](https://img.shields.io/badge/go-1.21+-blue)
![License](https://img.shields.io/badge/license-MIT-green)

## 特性

- 🚀 **多平台支持**：支持GitHub、GitLab和Bitbucket的webhook
- 🔐 **安全验证**：支持webhook签名验证，确保请求来源可信
- 🎯 **灵活的分支过滤**：支持精确匹配、前缀、后缀和正则表达式匹配
- 🐳 **Docker集成**：自动构建Docker镜像并使用Docker Compose部署
- 📝 **简单配置**：使用JSON配置文件，易于理解和修改
- 🔄 **自定义命令**：支持在部署流程中执行自定义命令
- 📊 **实时日志**：详细的日志记录，便于调试和监控
- ⚡ **轻量级**：单个二进制文件，每个进程监视一个仓库
- 🔧 **高可配置**：支持环境变量、命令行参数和配置文件

## 快速开始

### 系统要求

- Go 1.21+（如果从源码编译）
- Git
- Docker（如果使用Docker功能）
- Docker Compose（如果使用Docker Compose功能）

### 安装

#### 方式一：下载预编译二进制文件

```bash
# Linux/macOS
curl -L https://github.com/yourusername/git-auto-deploy/releases/latest/download/git-auto-deploy-linux-amd64 -o git-auto-deploy
chmod +x git-auto-deploy

# Windows
# 下载 git-auto-deploy-windows-amd64.exe
```

#### 方式二：从源码编译

```bash
git clone https://github.com/yourusername/git-auto-deploy.git
cd git-auto-deploy
make deps
make build
```

#### 方式三：使用Go安装

```bash
go install github.com/yourusername/git-auto-deploy/cmd/server@latest
```

### 配置

1. 复制示例配置文件：
```bash
cp config.json.example config.json
```

2. 编辑配置文件：
```json
{
  "server": {
    "host": "0.0.0.0",
    "port": 8080
  },
  "repository": {
    "url": "https://github.com/username/repo.git",
    "local_path": "/path/to/local/repo",
    "platform": "github"
  },
  "webhook": {
    "secret": "your-webhook-secret",
    "endpoint": "/webhook"
  },
  "branch_filter": {
    "type": "exact",
    "pattern": "main",
    "enabled": true
  },
  "commands": {
    "git_pull": true,
    "docker_build": {
      "enabled": true,
      "dockerfile": "Dockerfile",
      "tag": "myapp:latest"
    },
    "docker_compose": {
      "enabled": true,
      "compose_file": "docker-compose.yml"
    }
  }
}
```

### 运行

```bash
# 使用默认配置文件
./git-auto-deploy

# 指定配置文件
./git-auto-deploy -c /path/to/config.json

# 查看帮助
./git-auto-deploy --help
```

## 配置Webhook

> 📖 **详细设置指南**：对于GitHub仓库，推荐阅读 **[GitHub Webhook设置详细指南](docs/GITHUB_WEBHOOK_SETUP.md)** 获取完整的设置说明、权限要求、安全配置和故障排除。

### GitHub（快速设置）

1. 进入您的仓库 → Settings → Webhooks → Add webhook
2. Payload URL: `http://your-server:9999/webhook`
3. Content type: `application/json`
4. Secret: 输入您在配置文件中设置的secret
5. 选择 "Just the push event"
6. 点击 "Add webhook"

> ⚠️ **重要**：必须有仓库管理员权限才能设置webhook。详细权限要求和配置步骤请参考上方的详细指南。

### GitLab

> 📖 **详细设置指南**：[GitLab Webhook设置详细指南](docs/GITLAB_WEBHOOK_SETUP.md)

1. 进入您的项目 → Settings → Webhooks
2. URL: `http://your-server:9999/webhook`
3. Secret Token: 输入您在配置文件中设置的secret
4. 勾选 "Push events"
5. 点击 "Add webhook"

### Bitbucket

> 📖 **详细设置指南**：[Bitbucket Webhook设置详细指南](docs/BITBUCKET_WEBHOOK_SETUP.md)

1. 进入您的仓库 → Repository settings → Webhooks → Add webhook
2. URL: `http://your-server:9999/webhook`
3. 选择 "Repository push"
4. 点击 "Save"

## 配置说明

### 服务器配置
- `host`: 监听地址
- `port`: 监听端口
- `read_timeout`: 读取超时时间
- `write_timeout`: 写入超时时间

### 仓库配置
- `url`: Git仓库URL
- `local_path`: 本地仓库路径
- `platform`: Git平台（github/gitlab/bitbucket）
- `ssh_key_path`: SSH密钥路径（可选）
- `use_ssh`: 是否使用SSH

### 分支过滤
- `type`: 匹配类型
  - `exact`: 精确匹配
  - `prefix`: 前缀匹配
  - `suffix`: 后缀匹配
  - `regex`: 正则表达式
- `pattern`: 匹配模式
- `enabled`: 是否启用过滤

### 命令配置
- `git_pull`: 是否执行git pull
- `docker_build`: Docker构建配置
- `docker_compose`: Docker Compose配置
- `custom_commands`: 自定义命令列表

## API端点

- `GET /health` - 健康检查
- `GET /status` - 获取服务状态
- `POST /webhook` - Webhook接收端点

## 高级用法

### 自定义命令

在配置文件中添加自定义命令：

```json
"custom_commands": [
  {
    "name": "运行测试",
    "command": "npm",
    "args": ["test"],
    "working_dir": "./",
    "enabled": true
  }
]
```

### 多项目部署

为每个项目创建独立的配置文件并运行独立的进程：

```bash
# 项目1
./git-auto-deploy -c project1.json

# 项目2
./git-auto-deploy -c project2.json
```

### 使用systemd管理

创建systemd服务文件 `/etc/systemd/system/git-auto-deploy.service`：

```ini
[Unit]
Description=Git Auto Deploy
After=network.target

[Service]
Type=simple
User=deploy
WorkingDirectory=/opt/git-auto-deploy
ExecStart=/opt/git-auto-deploy/git-auto-deploy -c /opt/git-auto-deploy/config.json
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

启动服务：
```bash
sudo systemctl start git-auto-deploy
sudo systemctl enable git-auto-deploy
```

## 开发

### 项目结构

```
├── cmd/server/          # CLI入口
├── internal/           # 内部包
│   ├── config/        # 配置管理
│   ├── webhook/       # Webhook处理
│   ├── branch/        # 分支过滤
│   ├── executor/      # 命令执行
│   └── logger/        # 日志
├── pkg/               # 公共包
│   ├── models/        # 数据模型
│   └── errors/        # 错误定义
└── Makefile           # 构建脚本
```

### 构建命令

```bash
make build       # 构建二进制文件
make test        # 运行测试
make lint        # 代码检查
make fmt         # 格式化代码
make build-all   # 构建所有平台
make docker-build # 构建Docker镜像
```

## 测试

项目包含完整的测试套件：

```bash
# 运行所有测试
make test

# 运行测试并生成覆盖率报告
make coverage

# 运行集成测试
go test -v ./test/integration/
```

### 手动测试

启动测试服务器：
```bash
./git-auto-deploy -c config.test.json
```

使用curl测试webhook端点：
```bash
# 测试健康检查
curl http://localhost:9999/health

# 测试状态端点
curl http://localhost:9999/status

# 模拟GitHub webhook
curl -X POST http://localhost:9999/webhook \
  -H "Content-Type: application/json" \
  -d '{"ref":"refs/heads/main","repository":{"name":"test","full_name":"user/test","clone_url":"https://github.com/user/test.git"},"head_commit":{"id":"abc123","message":"test commit","author":{"name":"Test User","email":"test@example.com"}}}'
```

## 性能和监控

### 性能指标
- **内存使用**：通常 < 50MB
- **CPU使用**：空闲时 < 1%，处理webhook时短暂增加
- **响应时间**：webhook响应 < 100ms
- **并发支持**：每个进程处理一个仓库，支持多进程部署

### 监控建议
- 使用`/health`端点进行健康检查
- 使用`/status`端点监控部署状态
- 监控日志文件中的错误信息
- 设置磁盘空间监控（日志和仓库目录）

## 故障排除

### 常见问题

#### Webhook签名验证失败
```
[SIGNATURE_ERROR:VERIFICATION_FAILED] 签名验证失败: github
```
**解决方案**：
- 确保配置文件中的secret与Git平台设置的一致
- 检查是否启用了签名验证
- 验证webhook Content-Type设置为application/json

#### Git pull失败
```
[GIT_OPERATION_ERROR:PULL_FAILED] Git pull失败: /path/to/repo
```
**解决方案**：
- 确保本地仓库路径存在且有正确的权限
- 如果使用SSH，确保SSH密钥配置正确
- 检查网络连接和Git仓库URL

#### Docker构建失败
```
[DOCKER_OPERATION_ERROR:BUILD_FAILED] Docker构建失败: myapp:latest
```
**解决方案**：
- 确保Docker服务正在运行
- 检查Dockerfile路径是否正确
- 验证用户是否有Docker权限
- 检查构建上下文中的文件

#### 分支不匹配
```
[BRANCH_FILTER_ERROR:BRANCH_NOT_MATCHED] 分支不匹配: feature/test (规则: main)
```
**解决方案**：
- 这是正常行为，表示分支过滤器工作正常
- 如需处理该分支，修改配置文件中的分支过滤规则

### 调试技巧

1. **启用调试日志**：
```json
{
  "logging": {
    "level": "debug"
  }
}
```

2. **禁用命令执行进行测试**：
```json
{
  "commands": {
    "git_pull": false,
    "docker_build": {"enabled": false},
    "docker_compose": {"enabled": false}
  }
}
```

3. **检查权限**：
```bash
# 检查Git权限
git clone <your-repo-url> /tmp/test-clone

# 检查Docker权限
docker ps

# 检查文件权限
ls -la /path/to/repo
```

## 安全建议

1. **Webhook安全**：
   - 始终启用签名验证
   - 使用强随机的webhook secret
   - 考虑IP白名单限制

2. **文件权限**：
   - 为git-auto-deploy创建专用用户
   - 限制仓库目录权限
   - 定期轮换SSH密钥

3. **网络安全**：
   - 在防火墙中只开放必要端口
   - 考虑使用HTTPS代理
   - 监控异常访问

## 贡献

我们欢迎各种形式的贡献！

### 报告问题
- 使用GitHub Issues报告bug
- 提供详细的重现步骤
- 包含相关的日志信息

### 提交代码
1. Fork项目
2. 创建特性分支
3. 提交代码并添加测试
4. 确保所有测试通过
5. 提交Pull Request

### 开发环境
```bash
# 克隆项目
git clone https://github.com/yourusername/git-auto-deploy.git
cd git-auto-deploy

# 安装依赖
make deps

# 运行测试
make test

# 启动开发服务器（需要安装air）
make dev
```

## 更新日志

### v1.0.0
- 初始版本发布
- 支持GitHub、GitLab、Bitbucket
- 分支过滤功能
- Docker集成
- 完整的错误处理

## 许可证

MIT License - 详见 [LICENSE](LICENSE) 文件 