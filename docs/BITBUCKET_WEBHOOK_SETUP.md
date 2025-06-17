# Bitbucket Webhook 设置指南

本指南详细介绍如何在Bitbucket仓库中设置webhook以使用Git Auto Deploy进行自动部署。

## 前置条件

### 1. 权限要求

设置webhook需要以下权限之一：
- **仓库管理员权限** (Repository Admin)
- **工作空间管理员权限** (Workspace Admin)
- **仓库写入权限** (Repository Write) - 某些情况下

### 2. 服务器要求

- Git Auto Deploy服务器已部署并运行
- 服务器具有公网IP或域名
- 防火墙已开放webhook端口（默认9999）

## 设置步骤

### 步骤1：访问仓库设置

1. 登录Bitbucket并进入目标仓库
2. 在左侧菜单中点击 **Repository settings**
3. 在WORKFLOW部分点击 **Webhooks**

### 步骤2：创建新的Webhook

1. 点击 **Add webhook** 按钮
2. 填写webhook配置信息

### 步骤3：配置Webhook详细信息

#### Title
给webhook起一个描述性的名称：
```
Git Auto Deploy - Production
```

#### URL
```
http://你的服务器IP:9999/webhook
# 或
https://你的域名/webhook
```

**示例：**
```
http://192.168.1.100:9999/webhook
https://deploy.example.com/webhook
```

#### Status
确保选择 **Active**

#### SSL/TLS
- 如果使用HTTPS：勾选 **Skip certificate verification** (如果是自签证书)
- 如果使用HTTP：保持默认设置

#### Triggers（触发器）

选择触发webhook的事件：

**推荐设置：**
- ✅ **Repository push** - 代码推送事件（必选）

**可选设置：**
- ❌ **Repository fork** - 仓库分支（通常不需要）
- ❌ **Repository updated** - 仓库更新（通常不需要）
- ❌ **Repository commit comment created** - 提交评论（不需要）
- ❌ **Repository commit status created** - 提交状态（不需要）
- ❌ **Repository commit status updated** - 提交状态更新（不需要）
- ❌ **Issue created** - 议题创建（不需要）
- ❌ **Issue updated** - 议题更新（不需要）
- ❌ **Issue comment created** - 议题评论（不需要）
- ❌ **Pull request created** - PR创建（可选）
- ❌ **Pull request updated** - PR更新（可选）
- ❌ **Pull request approved** - PR批准（可选）
- ❌ **Pull request unapproved** - PR取消批准（可选）
- ❌ **Pull request merged** - PR合并（可选）
- ❌ **Pull request declined** - PR拒绝（可选）
- ❌ **Pull request comment created** - PR评论（不需要）
- ❌ **Pull request comment updated** - PR评论更新（不需要）
- ❌ **Pull request comment deleted** - PR评论删除（不需要）

### 步骤4：保存Webhook

点击 **Save** 按钮完成创建。

## 配置Git Auto Deploy

更新服务器配置文件：

```json
{
  "server": {
    "host": "0.0.0.0",
    "port": 9999
  },
  "repository": {
    "url": "https://bitbucket.org/你的用户名/你的仓库名.git",
    "local_path": "/path/to/local/repo",
    "platform": "bitbucket"
  },
  "webhook": {
    "platform": "bitbucket",
    "signature_validation": false,
    "secret": ""
  },
  "branch_filter": {
    "enabled": true,
    "type": "exact",
    "pattern": "main"
  }
}
```

> ⚠️ **注意**：Bitbucket默认不支持webhook签名验证，建议通过其他方式（如IP白名单、HTTPS、反向代理认证）来保护webhook端点。

## 测试Webhook

### 1. 推送代码测试

```bash
# 在本地仓库中
echo "# 测试webhook" >> README.md
git add README.md
git commit -m "测试Bitbucket webhook触发"
git push origin main
```

### 2. 查看Webhook状态

1. 返回Bitbucket仓库的Webhooks设置页面
2. 在webhook列表中点击刚创建的webhook
3. 查看 **Recent deliveries** 部分
4. 检查最近的请求状态和响应

### 3. 手动测试

在webhook详情页面：
1. 点击 **Test connection** 按钮
2. 查看测试结果
3. 检查服务器是否收到测试请求

## 故障排除

### 常见问题1：连接超时

**症状：** `Request timeout` 或连接失败

**解决方案：**
- 检查服务器是否运行在正确端口
- 验证防火墙配置
- 确认网络连通性

```bash
# 检查服务状态
systemctl status git-auto-deploy

# 检查端口监听
netstat -tlnp | grep 9999

# 测试连通性
curl -X POST http://你的服务器:9999/webhook
```

### 常见问题2：HTTP 404错误

**症状：** `404 Not Found`

**解决方案：**
- 确认URL路径正确（应该是 `/webhook`）
- 检查服务器路由配置
- 验证服务器是否正确启动

### 常见问题3：权限不足

**症状：** 无法创建或编辑webhook

**解决方案：**
- 确认具有仓库管理员权限
- 联系工作空间管理员获取权限
- 检查是否为仓库协作者

### 常见问题4：分支不匹配

**症状：** 收到webhook但没有触发部署

**解决方案：**
- 检查分支过滤配置
- 确认推送的分支名与配置匹配
- 查看服务器日志了解详细信息

```bash
# 查看日志
tail -f /var/log/git-auto-deploy.log
```

## Bitbucket特色功能

### 1. App Passwords

对于私有仓库，建议使用App Passwords：

1. 进入 **Personal settings** → **App passwords**
2. 创建新的App Password
3. 选择权限：**Repositories: Read**
4. 在Git URL中使用：

```json
{
  "repository": {
    "url": "https://用户名:app_password@bitbucket.org/user/repo.git"
  }
}
```

### 2. SSH密钥

使用SSH进行git操作：

```json
{
  "repository": {
    "url": "git@bitbucket.org:user/repo.git",
    "use_ssh": true,
    "ssh_key_path": "/path/to/private/key"
  }
}
```

### 3. Bitbucket Pipelines集成

与Bitbucket Pipelines配合使用：

```yaml
# bitbucket-pipelines.yml
pipelines:
  branches:
    main:
      - step:
          name: Deploy to server
          script:
            - echo "触发部署webhook"
            - curl -X POST https://deploy.example.com/webhook
```

## 安全建议

### 1. IP白名单

Bitbucket的IP地址范围：
```bash
# Bitbucket Cloud IP ranges (定期更新)
# 可以从 https://support.atlassian.com/bitbucket-cloud/docs/what-are-the-bitbucket-cloud-ip-addresses/ 获取最新信息
```

在防火墙中限制访问：
```bash
# 示例iptables规则
iptables -A INPUT -p tcp --dport 9999 -s 104.192.143.0/24 -j ACCEPT
iptables -A INPUT -p tcp --dport 9999 -s 34.199.54.113/32 -j ACCEPT
```

### 2. 反向代理认证

使用Nginx添加基本认证：

```nginx
server {
    listen 80;
    server_name deploy.example.com;
    
    location /webhook {
        auth_basic "Webhook Access";
        auth_basic_user_file /etc/nginx/.htpasswd;
        proxy_pass http://127.0.0.1:9999/webhook;
    }
}
```

### 3. HTTPS加密

配置SSL证书保护传输：

```nginx
server {
    listen 443 ssl;
    server_name deploy.example.com;
    
    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;
    
    location /webhook {
        proxy_pass http://127.0.0.1:9999/webhook;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }
}
```

### 4. 请求限制

防止webhook滥用：

```nginx
# 限制请求频率
http {
    limit_req_zone $remote_addr zone=webhook:10m rate=10r/m;
    
    server {
        location /webhook {
            limit_req zone=webhook burst=3;
            proxy_pass http://127.0.0.1:9999/webhook;
        }
    }
}
```

## 高级配置

### 1. 多分支部署

支持多个分支的部署：

```json
{
  "branch_filter": {
    "enabled": true,
    "type": "regex",
    "pattern": "^(master|main|develop|release/.*)$"
  }
}
```

### 2. 环境变量配置

```bash
# 设置环境变量
export GAD_REPO_URL="https://bitbucket.org/user/repo.git"
export GAD_LOCAL_PATH="/var/www/myapp"

# 在配置文件中引用
{
  "repository": {
    "url": "${GAD_REPO_URL}",
    "local_path": "${GAD_LOCAL_PATH}"
  }
}
```

### 3. 条件部署

根据提交信息决定部署：

```json
{
  "deployment": {
    "conditions": {
      "commit_message_regex": "\\[deploy\\]"
    }
  }
}
```

### 4. 工作空间仓库

对于工作空间下的仓库：

```json
{
  "repository": {
    "url": "https://bitbucket.org/workspace/repository.git"
  }
}
```

## 监控和维护

### 1. Bitbucket监控

查看webhook交付状态：
1. 进入仓库 → Repository settings → Webhooks
2. 点击webhook名称
3. 查看Recent deliveries
4. 检查状态码和响应时间

### 2. 日志分析

```bash
# 查看Bitbucket webhook日志
grep "bitbucket" /var/log/git-auto-deploy.log

# 监控成功的部署
grep "部署完成" /var/log/git-auto-deploy.log | grep bitbucket

# 查看错误日志
grep "ERROR" /var/log/git-auto-deploy.log | grep bitbucket
```

### 3. 健康检查

```bash
# 检查webhook端点
curl -v http://localhost:9999/webhook

# 检查服务健康状态
curl http://localhost:9999/health
```

### 4. 自动化监控脚本

```bash
#!/bin/bash
# webhook-monitor.sh

WEBHOOK_URL="http://localhost:9999/health"
LOG_FILE="/var/log/webhook-monitor.log"

if curl -s $WEBHOOK_URL > /dev/null; then
    echo "$(date): Webhook service is running" >> $LOG_FILE
else
    echo "$(date): Webhook service is down!" >> $LOG_FILE
    # 发送告警邮件
    mail -s "Webhook Service Alert" admin@example.com < /dev/null
fi
```

## 与其他工具集成

### 1. Docker集成

在webhook触发后执行Docker部署：

```bash
#!/bin/bash
# deploy.sh

cd /path/to/app
git pull origin main
docker build -t myapp:latest .
docker stop myapp || true
docker rm myapp || true
docker run -d --name myapp -p 80:3000 myapp:latest
```

### 2. Docker Compose

```bash
#!/bin/bash
# docker-compose-deploy.sh

cd /path/to/app
git pull origin main
docker-compose down
docker-compose build
docker-compose up -d
```

### 3. Kubernetes部署

```bash
#!/bin/bash
# k8s-deploy.sh

cd /path/to/app
git pull origin main
docker build -t myapp:$(git rev-parse HEAD) .
docker push registry.example.com/myapp:$(git rev-parse HEAD)
kubectl set image deployment/myapp myapp=registry.example.com/myapp:$(git rev-parse HEAD)
```

## 总结

Bitbucket webhook设置完成后，自动部署流程：

1. **开发** → 推送代码到Bitbucket
2. **Bitbucket** → 发送webhook到部署服务器
3. **Git Auto Deploy** → 接收并处理部署请求
4. **服务器** → 执行git pull和部署命令

虽然Bitbucket不支持原生的webhook签名验证，但通过IP白名单、HTTPS和反向代理认证等方式，仍然可以实现安全可靠的自动部署！ 