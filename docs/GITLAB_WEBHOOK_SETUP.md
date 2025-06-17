# GitLab Webhook 设置指南

本指南详细介绍如何在GitLab项目中设置webhook以使用Git Auto Deploy进行自动部署。

## 前置条件

### 1. 权限要求

设置webhook需要以下权限之一：
- **项目维护者权限** (Maintainer)
- **项目所有者权限** (Owner)
- **群组所有者权限** (对于群组项目)

### 2. 服务器要求

- Git Auto Deploy服务器已部署并运行
- 服务器具有公网IP或域名
- 防火墙已开放webhook端口（默认9999）

## 设置步骤

### 步骤1：访问项目设置

1. 登录GitLab并进入目标项目
2. 在左侧导航栏点击 **Settings** 
3. 在设置菜单中点击 **Webhooks**

### 步骤2：配置Webhook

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

#### Secret Token
输入一个安全的密钥：
```bash
# 生成密钥
openssl rand -hex 32
```

#### Trigger（触发器）

勾选以下事件：
- ✅ **Push events** - 代码推送事件
- ❌ **Tag push events** - 标签推送（通常不需要）
- ❌ **Comments** - 评论（不需要）
- ❌ **Confidential Comments** - 机密评论（不需要）
- ❌ **Issues events** - 议题事件（不需要）
- ❌ **Confidential Issues events** - 机密议题（不需要）
- ❌ **Merge request events** - 合并请求（可选）
- ❌ **Wiki Page events** - Wiki页面（不需要）
- ❌ **Deployment events** - 部署事件（不需要）
- ❌ **Job events** - 作业事件（不需要）
- ❌ **Pipeline events** - 流水线事件（不需要）
- ❌ **Subgroup events** - 子组事件（不需要）
- ❌ **Member events** - 成员事件（不需要）
- ❌ **Push events for matching tags** - 匹配标签推送（不需要）

#### SSL verification
- 如果使用HTTPS：保持启用
- 如果使用HTTP：可以禁用

### 步骤3：添加Webhook

点击 **Add webhook** 按钮完成创建。

## 配置Git Auto Deploy

更新服务器配置文件：

```json
{
  "server": {
    "host": "0.0.0.0",
    "port": 9999
  },
  "repository": {
    "url": "https://gitlab.com/你的用户名/你的项目名.git",
    "local_path": "/path/to/local/repo",
    "platform": "gitlab"
  },
  "webhook": {
    "platform": "gitlab",
    "signature_validation": true,
    "secret": "你在GitLab中设置的Secret Token"
  },
  "branch_filter": {
    "enabled": true,
    "type": "exact",
    "pattern": "main"
  }
}
```

## 测试Webhook

### 1. 推送代码测试

```bash
# 在本地仓库中
echo "# 测试webhook" >> README.md
git add README.md
git commit -m "测试GitLab webhook触发"
git push origin main
```

### 2. 查看Webhook状态

1. 返回GitLab项目的Webhooks设置页面
2. 在webhook列表中点击 **Test** 按钮
3. 选择 **Push events** 进行测试
4. 查看测试结果和响应状态

### 3. 查看Recent Deliveries

在webhook详情页面可以查看：
- **Request URL** - 请求URL
- **Request headers** - 请求头
- **Request body** - 请求体内容
- **Response status** - 响应状态码
- **Response body** - 响应内容

## 故障排除

### 常见问题1：连接被拒绝

**症状：** `Connection refused` 或超时错误

**解决方案：**
- 检查服务器是否运行
- 验证防火墙设置
- 确认端口是否开放

```bash
# 检查服务是否运行
ps aux | grep git-auto-deploy

# 检查端口监听
netstat -tlnp | grep 9999
```

### 常见问题2：SSL证书验证失败

**症状：** `SSL certificate verify failed`

**解决方案：**
- 使用有效的SSL证书
- 或在GitLab webhook设置中禁用SSL验证
- 或使用HTTP协议

### 常见问题3：Token验证失败

**症状：** HTTP 401错误

**解决方案：**
- 确认配置文件中的secret与GitLab设置一致
- 检查secret是否包含特殊字符
- 验证webhook平台设置为"gitlab"

### 常见问题4：权限不足

**症状：** `403 Forbidden` 或无法设置webhook

**解决方案：**
- 确认具有项目维护者或所有者权限
- 联系项目管理员授予权限

## GitLab专有功能

### 1. 分支保护

如果启用了分支保护，webhook仍然可以正常工作，但部署可能会失败。确保：
- 服务器有足够权限拉取代码
- 如果使用SSH，确保密钥配置正确

### 2. CI/CD集成

GitLab webhook可以与CI/CD pipeline配合使用：

```yaml
# .gitlab-ci.yml
deploy:
  stage: deploy
  script:
    - echo "触发外部部署webhook"
    - curl -X POST https://deploy.example.com/webhook
  only:
    - main
```

### 3. 环境变量

在GitLab CI/CD中设置环境变量：
- `GAD_WEBHOOK_SECRET`: webhook密钥
- `GAD_DEPLOY_URL`: 部署服务器URL

## 安全建议

### 1. 使用强密钥
```bash
# 生成安全密钥
openssl rand -base64 32
```

### 2. IP白名单

GitLab.com的webhook IP地址范围：
```
# 这些IP可能会变化，建议定期检查
# https://docs.gitlab.com/ee/user/gitlab_com/#ip-range
```

### 3. HTTPS加密
推荐使用HTTPS保护webhook传输：
```nginx
server {
    listen 443 ssl;
    server_name deploy.example.com;
    
    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;
    
    location /webhook {
        proxy_pass http://127.0.0.1:9999/webhook;
    }
}
```

### 4. 请求限制
```nginx
# 限制请求频率
location /webhook {
    limit_req zone=webhook burst=5;
    proxy_pass http://127.0.0.1:9999/webhook;
}
```

## 高级配置

### 1. 多分支部署

支持feature分支自动部署：
```json
{
  "branch_filter": {
    "enabled": true,
    "type": "regex",
    "pattern": "^(main|develop|feature/.*)$"
  }
}
```

### 2. 条件部署

根据提交消息决定是否部署：
```json
{
  "deployment": {
    "conditions": {
      "commit_message_contains": "[deploy]"
    }
  }
}
```

### 3. 私有仓库

对于私有GitLab仓库：
```json
{
  "repository": {
    "url": "https://gitlab-ci-token:${CI_JOB_TOKEN}@gitlab.com/user/repo.git",
    "use_ssh": false
  }
}
```

或使用SSH：
```json
{
  "repository": {
    "url": "git@gitlab.com:user/repo.git",
    "use_ssh": true,
    "ssh_key_path": "/path/to/private/key"
  }
}
```

## 监控和日志

### 1. GitLab集成日志

查看webhook发送日志：
1. 进入项目 → Settings → Webhooks
2. 点击webhook → Edit
3. 查看Recent Deliveries

### 2. 服务器日志监控

```bash
# 实时监控
tail -f /var/log/git-auto-deploy.log | grep gitlab

# 查看GitLab相关错误
grep "gitlab" /var/log/git-auto-deploy.log | grep ERROR
```

### 3. 设置告警

```bash
# 监控webhook失败
grep "gitlab webhook failed" /var/log/git-auto-deploy.log | \
  mail -s "GitLab Webhook Alert" admin@example.com
```

## 总结

GitLab webhook设置完成后，自动部署流程：

1. **开发** → 推送代码到GitLab
2. **GitLab** → 发送webhook到部署服务器
3. **Git Auto Deploy** → 验证token并处理部署
4. **服务器** → 执行git pull和部署脚本

这样就实现了GitLab项目的自动化部署！ 