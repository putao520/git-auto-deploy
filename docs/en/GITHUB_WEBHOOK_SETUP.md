# GitHub Webhook Setup Guide

[🇨🇳 中文](../GITHUB_WEBHOOK_SETUP.md) | 🇺🇸 English

This guide provides detailed instructions on how to set up webhooks in GitHub repositories to use Git Auto Deploy for automatic deployment.

## Prerequisites

### 1. Permission Requirements

Setting up webhooks requires one of the following permissions:
- **Repository admin permissions** (recommended)
- **Repository owner permissions**
- **Organization owner permissions** (for organization repositories)

### 2. Server Requirements

- Git Auto Deploy server deployed and running
- Server has public IP or domain name
- Firewall has opened webhook port (default 9999)

## Setup Steps

### Step 1: Access Repository Settings

1. Log in to GitHub and navigate to the target repository
2. Click the **Settings** tab at the top of the repository page
3. Click **Webhooks** in the left sidebar menu

![GitHub Settings](https://docs.github.com/assets/cb-27528/images/help/repository/repo-actions-settings.png)

### Step 2: Add New Webhook

1. Click the **Add webhook** button
2. You may need to enter your GitHub password for confirmation

### Step 3: Configure Webhook Details

#### Payload URL
```
http://your-server-ip:9999/webhook
# or
https://your-domain/webhook
```

**Examples:**
```
http://192.168.1.100:9999/webhook
https://deploy.example.com/webhook
```

#### Content type
Select **application/json**
> ⚠️ Important: Must select JSON format, Git Auto Deploy does not support form format

#### Secret
Enter a secure secret key for verifying webhook request authenticity:
```
# Methods to generate secure keys
openssl rand -hex 32
# or in Python
python3 -c "import secrets; print(secrets.token_hex(32))"
```

**Example secret:**
```
a1b2c3d4e5f6789012345678901234567890abcdef1234567890abcdef123456
```

> 🔐 **Security Tip:** Please generate a strong key and keep it secure. Do not use the example key.

#### SSL verification
- If using HTTPS: Select **Enable SSL verification**
- If using HTTP: Select **Disable SSL verification**

#### Which events would you like to trigger this webhook?

Choose one of the following options:

**Recommended option: Just the push event**
- Only triggered on code pushes
- Most common deployment trigger

**Optional: Let me select individual events**
- ✅ **Pushes** - Code push events
- ✅ **Pull requests** - PR events (optional)
- ❌ Other events usually not needed

#### Active
Ensure the **Active** checkbox is checked

### Step 4: Create Webhook

Click **Add webhook** button to complete creation.

## Configure Git Auto Deploy

### 1. Update Configuration File

Update `config.json` file on your server:

```json
{
  "server": {
    "host": "0.0.0.0",
    "port": 9999
  },
  "repository": {
    "url": "https://github.com/your-username/your-repo.git",
    "local_path": "/path/to/local/repo",
    "platform": "github"
  },
  "webhook": {
    "platform": "github",
    "signature_validation": true,
    "secret": "your-secret-set-in-github"
  },
  "branch_filter": {
    "enabled": true,
    "type": "exact",
    "pattern": "main"
  }
}
```

### 2. Restart Service

```bash
# If using systemd
sudo systemctl restart git-auto-deploy

# Or run directly
./git-auto-deploy -c config.json
```

## Test Webhook

### 1. Push Code Test

```bash
# In your local repository
echo "# Test webhook" >> README.md
git add README.md
git commit -m "Test webhook trigger"
git push origin main
```

### 2. Check Webhook Status

1. Return to the GitHub repository's Webhooks settings page
2. Click on the webhook you just created
3. Scroll to the **Recent Deliveries** section
4. Check recent request status:
   - ✅ **Green checkmark** = Success
   - ❌ **Red X** = Failed

### 3. View Detailed Information

Click on any delivery record to view:
- **Request headers** - Request header information
- **Request body** - Request body content
- **Response** - Server response

## Troubleshooting

### Common Issue 1: Connection Timeout

**Symptom:** `We couldn't deliver this payload: dial tcp: i/o timeout`

**Solutions:**
- Check server firewall settings
- Confirm server public IP is correct
- Verify port is open

```bash
# Check if port is listening
netstat -tlnp | grep 9999

# Test port connectivity
telnet your-server-ip 9999
```

### Common Issue 2: SSL Certificate Error

**Symptom:** `SSL certificate problem: self signed certificate`

**Solutions:**
- Use valid SSL certificate
- Or disable SSL verification in webhook settings
- Or use HTTP instead of HTTPS

### Common Issue 3: Signature Verification Failed

**Symptom:** HTTP 401 error, server logs show signature verification failed

**Solutions:**
- Ensure secret in config.json matches GitHub setting
- Check Content Type is set to application/json
- Verify webhook secret has no extra spaces

```bash
# Check server logs
tail -f /var/log/git-auto-deploy.log
```

### Common Issue 4: Branch Mismatch

**Symptom:** Webhook received but no deployment executed

**Solutions:**
- Check branch filter configuration
- Ensure pushed branch matches pattern in configuration

```json
{
  "branch_filter": {
    "enabled": true,
    "type": "exact",
    "pattern": "main"  // Ensure this matches your pushed branch name
  }
}
```

## Security Best Practices

### 1. Use Strong Keys
```bash
# Generate 64-character secure key
openssl rand -hex 32
```

### 2. Restrict IP Access (Optional)
If you know GitHub's IP ranges, you can restrict access in firewall:
```bash
# GitHub's webhook IP ranges (need regular updates)
# Get latest IP ranges from https://api.github.com/meta
```

### 3. Use HTTPS
- Apply for SSL certificate (recommend Let's Encrypt)
- Configure reverse proxy (Nginx/Apache)
- Use https:// in webhook URL

### 4. Monitor Webhook Activity
```bash
# Set up log monitoring
tail -f /var/log/git-auto-deploy.log | grep webhook

# Set up alerts (optional)
# Monitor abnormal webhook request frequency
```

### 5. Regular Key Rotation
Recommend changing webhook secret every 6 months:
1. Generate new key
2. Update GitHub webhook settings
3. Update server configuration
4. Restart service

## Advanced Configuration

### 1. Use Reverse Proxy

If using Nginx as reverse proxy:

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

### 2. Multi-Branch Deployment

Support different deployment strategies for multiple branches:

```json
{
  "branch_filter": {
    "enabled": true,
    "type": "regex",
    "pattern": "^(main|develop|release/.*)$"
  }
}
```

### 3. Environment Variable Configuration

```bash
# Set environment variables
export GAD_WEBHOOK_SECRET="your-secret-here"
export GAD_REPO_URL="https://github.com/user/repo.git"

# Reference in configuration file
{
  "webhook": {
    "secret": "${GAD_WEBHOOK_SECRET}"
  }
}
```

## Monitoring and Maintenance

### 1. Health Checks
```bash
# Check service status
curl http://localhost:9999/health

# Check detailed status
curl http://localhost:9999/status
```

### 2. Log Analysis
```bash
# View successful webhooks
grep "开始处理部署" /var/log/git-auto-deploy.log

# View failed webhooks
grep "ERROR" /var/log/git-auto-deploy.log

# Count webhook frequency
grep "webhook已接收" /var/log/git-auto-deploy.log | wc -l
```

### 3. Performance Monitoring
```bash
# Monitor memory usage
ps aux | grep git-auto-deploy

# Monitor network connections
netstat -an | grep :9999
```

## Summary

After correctly setting up GitHub webhook, your automatic deployment workflow will be:

1. **Development** → Push code to GitHub
2. **GitHub** → Send webhook to your server
3. **Git Auto Deploy** → Verify signature and process deployment
4. **Server** → Execute git pull and deployment commands

This achieves a fully automated deployment workflow! 