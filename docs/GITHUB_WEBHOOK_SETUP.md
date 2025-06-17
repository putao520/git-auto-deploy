# GitHub Webhook 设置指南

本指南将详细介绍如何在GitHub仓库中设置webhook以使用Git Auto Deploy进行自动部署。

## 前置条件

### 1. 权限要求

设置webhook需要以下权限之一：
- **仓库管理员权限** (推荐)
- **仓库所有者权限**
- **组织所有者权限** (对于组织仓库)

### 2. 服务器要求

- Git Auto Deploy服务器已部署并运行
- 服务器具有公网IP或域名
- 防火墙已开放webhook端口（默认9999）

## 设置步骤

### 步骤1：访问仓库设置

1. 登录GitHub并进入目标仓库
2. 点击仓库页面顶部的 **Settings** 选项卡
3. 在左侧菜单中点击 **Webhooks**

![GitHub Settings](https://docs.github.com/assets/cb-27528/images/help/repository/repo-actions-settings.png)

### 步骤2：添加新的Webhook

1. 点击 **Add webhook** 按钮
2. 可能需要输入GitHub密码进行确认

### 步骤3：配置Webhook详细信息

#### Payload URL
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

#### Content type
选择 **application/json** 
> ⚠️ 重要：必须选择JSON格式，Git Auto Deploy不支持form格式

#### Secret
输入一个安全的密钥，用于验证webhook请求的真实性：
```
# 生成安全密钥的方法
openssl rand -hex 32
# 或在Python中
python3 -c "import secrets; print(secrets.token_hex(32))"
```

**示例密钥：**
```
a1b2c3d4e5f6789012345678901234567890abcdef1234567890abcdef123456
```

> 🔐 **安全提示：** 请生成一个强密钥并妥善保管，不要使用示例中的密钥

#### SSL verification
- 如果使用HTTPS：选择 **Enable SSL verification**
- 如果使用HTTP：选择 **Disable SSL verification**

#### Which events would you like to trigger this webhook?

选择以下选项之一：

**推荐选项：Just the push event**
- 仅在代码推送时触发
- 最常用的部署触发方式

**可选选项：Let me select individual events**
- ✅ **Pushes** - 代码推送事件
- ✅ **Pull requests** - PR事件（可选）
- ❌ 其他事件通常不需要

#### Active
确保 **Active** 复选框被选中

### 步骤4：创建Webhook

点击 **Add webhook** 按钮完成创建。

## 配置Git Auto Deploy

### 1. 更新配置文件

在服务器上更新`config.json`文件：

```json
{
  "server": {
    "host": "0.0.0.0",
    "port": 9999
  },
  "repository": {
    "url": "https://github.com/你的用户名/你的仓库名.git",
    "local_path": "/path/to/local/repo",
    "platform": "github"
  },
  "webhook": {
    "platform": "github",
    "signature_validation": true,
    "secret": "你在GitHub中设置的Secret"
  },
  "branch_filter": {
    "enabled": true,
    "type": "exact",
    "pattern": "main"
  }
}
```

### 2. 重启服务

```bash
# 如果使用systemd
sudo systemctl restart git-auto-deploy

# 或直接运行
./git-auto-deploy -c config.json
```

## 测试Webhook

### 1. 推送代码测试

```bash
# 在本地仓库中
echo "# 测试webhook" >> README.md
git add README.md
git commit -m "测试webhook触发"
git push origin main
```

### 2. 检查Webhook状态

1. 返回GitHub仓库的Webhooks设置页面
2. 点击刚创建的webhook
3. 滚动到 **Recent Deliveries** 部分
4. 查看最近的请求状态：
   - ✅ **绿色勾号** = 成功
   - ❌ **红色X** = 失败

### 3. 查看详细信息

点击任意delivery记录查看：
- **Request headers** - 请求头信息
- **Request body** - 请求体内容
- **Response** - 服务器响应

## 故障排除

### 常见问题1：连接超时

**症状：** `We couldn't deliver this payload: dial tcp: i/o timeout`

**解决方案：**
- 检查服务器防火墙设置
- 确认服务器公网IP正确
- 验证端口是否开放

```bash
# 检查端口是否监听
netstat -tlnp | grep 9999

# 测试端口连通性
telnet 你的服务器IP 9999
```

### 常见问题2：SSL证书错误

**症状：** `SSL certificate problem: self signed certificate`

**解决方案：**
- 使用有效的SSL证书
- 或在webhook设置中禁用SSL验证
- 或使用HTTP而不是HTTPS

### 常见问题3：署名验证失败

**症状：** HTTP 401错误，服务器日志显示署名验证失败

**解决方案：**
- 确认config.json中的secret与GitHub设置一致
- 检查Content Type是否为application/json
- 验证webhook secret没有多余空格

```bash
# 检查服务器日志
tail -f /var/log/git-auto-deploy.log
```

### 常见问题4：分支不匹配

**症状：** 收到webhook但没有执行部署

**解决方案：**
- 检查分支过滤配置
- 确认推送的分支与配置中的pattern匹配

```json
{
  "branch_filter": {
    "enabled": true,
    "type": "exact",
    "pattern": "main"  // 确保这与你推送的分支名一致
  }
}
```

## 安全最佳实践

### 1. 使用强密钥
```bash
# 生成64字符的安全密钥
openssl rand -hex 32
```

### 2. 限制IP访问（可选）
如果知道GitHub的IP范围，可以在防火墙中限制访问：
```bash
# GitHub的webhook IP范围（需要定期更新）
# 可以从 https://api.github.com/meta 获取最新IP范围
```

### 3. 使用HTTPS
- 申请SSL证书（推荐Let's Encrypt）
- 配置反向代理（Nginx/Apache）
- 在webhook URL中使用https://

### 4. 监控webhook活动
```bash
# 设置日志监控
tail -f /var/log/git-auto-deploy.log | grep webhook

# 设置告警（可选）
# 监控异常的webhook请求频率
```

### 5. 定期轮换密钥
建议每6个月更换一次webhook secret：
1. 生成新的密钥
2. 更新GitHub webhook设置
3. 更新服务器配置
4. 重启服务

## 高级配置

### 1. 使用反向代理

如果使用Nginx作为反向代理：

```nginx
server {
    listen 80;
    server_name deploy.example.com;
    
    location /webhook {
        proxy_pass http://127.0.0.1:9999/webhook;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

### 2. 多分支部署

支持多个分支的不同部署策略：

```json
{
  "branch_filter": {
    "enabled": true,
    "type": "regex",
    "pattern": "^(main|develop|release/.*)$"
  }
}
```

### 3. 环境变量配置

```bash
# 设置环境变量
export GAD_WEBHOOK_SECRET="your-secret-here"
export GAD_REPO_URL="https://github.com/user/repo.git"

# 在配置文件中引用
{
  "webhook": {
    "secret": "${GAD_WEBHOOK_SECRET}"
  }
}
```

## 监控和维护

### 1. 健康检查
```bash
# 检查服务状态
curl http://localhost:9999/health

# 检查详细状态
curl http://localhost:9999/status
```

### 2. 日志分析
```bash
# 查看成功的webhook
grep "开始处理部署" /var/log/git-auto-deploy.log

# 查看失败的webhook
grep "ERROR" /var/log/git-auto-deploy.log

# 统计webhook频率
grep "webhook已接收" /var/log/git-auto-deploy.log | wc -l
```

### 3. 性能监控
```bash
# 监控内存使用
ps aux | grep git-auto-deploy

# 监控网络连接
netstat -an | grep :9999
```

## 总结

正确设置GitHub webhook后，你的自动部署流程将是：

1. **开发** → 推送代码到GitHub
2. **GitHub** → 发送webhook到你的服务器
3. **Git Auto Deploy** → 验证签名并处理部署
4. **服务器** → 执行git pull和部署命令

这样就实现了完全自动化的部署流程！ 