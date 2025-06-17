# 文档中心

欢迎来到Git Auto Deploy的文档中心！这里包含了详细的配置指南和最佳实践。

## 📚 文档目录

### Webhook设置指南

不同Git平台的详细webhook设置指南：

- 📖 **[GitHub Webhook设置指南](GITHUB_WEBHOOK_SETUP.md)**
  - 权限要求和前置条件
  - 详细的配置步骤
  - 安全设置和最佳实践
  - 故障排除和常见问题
  - 高级配置选项

- 📖 **[GitLab Webhook设置指南](GITLAB_WEBHOOK_SETUP.md)**
  - GitLab项目配置
  - Token验证设置
  - CI/CD集成
  - 私有仓库处理

- 📖 **[Bitbucket Webhook设置指南](BITBUCKET_WEBHOOK_SETUP.md)**
  - Bitbucket仓库配置
  - 安全建议（IP白名单、反向代理）
  - App Passwords使用
  - Pipelines集成

## 🚀 快速开始

1. **选择你的Git平台**：根据你使用的平台选择对应的设置指南
2. **准备服务器**：确保服务器有公网IP且端口已开放
3. **配置webhook**：按照指南在Git平台中设置webhook
4. **测试部署**：推送代码测试自动部署功能

## ⚡ 关键要点

### 权限要求
- **GitHub**: 仓库管理员权限
- **GitLab**: 项目维护者权限
- **Bitbucket**: 仓库管理员权限

### 安全考虑
- 使用强密钥进行签名验证
- 配置HTTPS保护传输
- 设置IP白名单（推荐）
- 定期轮换webhook密钥

### 常见端口
- **默认端口**: 9999
- **HTTPS端口**: 443（需要反向代理）
- **HTTP端口**: 80（需要反向代理）

## 🛠️ 故障排除

如果遇到问题，建议按以下顺序检查：

1. **服务器状态**: 确认Git Auto Deploy服务正在运行
2. **网络连接**: 测试服务器端口是否可访问
3. **权限设置**: 确认在Git平台有足够权限设置webhook
4. **配置文件**: 检查服务器配置文件语法和内容
5. **日志文件**: 查看服务器日志了解详细错误信息

## 📞 获取帮助

- **检查日志**: `tail -f /var/log/git-auto-deploy.log`
- **测试连接**: `curl http://your-server:9999/health`
- **查看状态**: `curl http://your-server:9999/status`

## 🎯 最佳实践

1. **使用HTTPS**: 保护webhook传输安全
2. **设置监控**: 监控webhook交付状态和部署日志
3. **备份配置**: 定期备份配置文件和密钥
4. **测试环境**: 先在测试环境验证配置
5. **文档记录**: 记录部署流程和配置变更

---

📝 **提示**: 每个平台的设置步骤和安全要求略有不同，建议仔细阅读对应平台的详细指南。 