# Documentation Center

[🇨🇳 中文](../README.md) | 🇺🇸 English

Welcome to the Git Auto Deploy documentation center! Here you'll find comprehensive setup guides and best practices.

## 📚 Documentation Index

### Webhook Setup Guides

Detailed webhook setup guides for different Git platforms:

- 📖 **[GitHub Webhook Setup Guide](GITHUB_WEBHOOK_SETUP.md)**
  - Permission requirements and prerequisites
  - Detailed configuration steps
  - Security settings and best practices
  - Troubleshooting and common issues
  - Advanced configuration options

- 📖 **[GitLab Webhook Setup Guide](GITLAB_WEBHOOK_SETUP.md)**
  - GitLab project configuration
  - Token validation setup
  - CI/CD integration
  - Private repository handling

- 📖 **[Bitbucket Webhook Setup Guide](BITBUCKET_WEBHOOK_SETUP.md)**
  - Bitbucket repository configuration
  - Security recommendations (IP whitelist, reverse proxy)
  - App Passwords usage
  - Pipelines integration

## 🚀 Quick Start

1. **Choose your Git platform**: Select the appropriate setup guide based on your platform
2. **Prepare your server**: Ensure server has public IP and open ports
3. **Configure webhook**: Follow the guide to set up webhooks on your Git platform
4. **Test deployment**: Push code to test automatic deployment functionality

## ⚡ Key Points

### Permission Requirements
- **GitHub**: Repository admin permissions
- **GitLab**: Project maintainer permissions
- **Bitbucket**: Repository admin permissions

### Security Considerations
- Use strong keys for signature verification
- Configure HTTPS to protect transmission
- Set up IP whitelist (recommended)
- Regularly rotate webhook secrets

### Common Ports
- **Default port**: 9999
- **HTTPS port**: 443 (requires reverse proxy)
- **HTTP port**: 80 (requires reverse proxy)

## 🛠️ Troubleshooting

If you encounter issues, check in this order:

1. **Server status**: Confirm Git Auto Deploy service is running
2. **Network connection**: Test if server port is accessible
3. **Permission settings**: Confirm sufficient permissions on Git platform to set up webhooks
4. **Configuration file**: Check server configuration file syntax and content
5. **Log files**: Review server logs for detailed error information

## 📞 Getting Help

- **Check logs**: `tail -f /var/log/git-auto-deploy.log`
- **Test connection**: `curl http://your-server:9999/health`
- **View status**: `curl http://your-server:9999/status`

## 🎯 Best Practices

1. **Use HTTPS**: Protect webhook transmission security
2. **Set up monitoring**: Monitor webhook delivery status and deployment logs
3. **Backup configuration**: Regularly backup configuration files and keys
4. **Test environment**: Verify configuration in test environment first
5. **Document processes**: Record deployment workflows and configuration changes

---

📝 **Tip**: Each platform has slightly different setup steps and security requirements. Please carefully read the detailed guide for your corresponding platform. 