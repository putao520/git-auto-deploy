# Bitbucket Webhook Setup Guide

[🇨🇳 中文](../BITBUCKET_WEBHOOK_SETUP.md) | 🇺🇸 English

This guide provides detailed instructions on how to set up webhooks in Bitbucket repositories to use Git Auto Deploy for automatic deployment.

## Prerequisites

### 1. Permission Requirements

Setting up webhooks requires one of the following permissions:
- **Repository admin permissions** (Repository Admin)
- **Workspace admin permissions** (Workspace Admin)
- **Repository write permissions** (Repository Write) - in some cases

### 2. Server Requirements

- Git Auto Deploy server deployed and running
- Server has public IP or domain name
- Firewall has opened webhook port (default 9999)

## Setup Steps

### Step 1: Access Repository Settings

1. Log in to Bitbucket and navigate to the target repository
2. Click **Repository settings** in the left menu
3. Click **Webhooks** in the WORKFLOW section

### Step 2: Create New Webhook

1. Click **Add webhook** button
2. Fill in webhook configuration information

### Step 3: Configure Webhook Details

#### Title
Give the webhook a descriptive name:
```
Git Auto Deploy - Production
```

#### URL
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

#### Status
Ensure **Active** is selected

#### SSL/TLS
- If using HTTPS: Check **Skip certificate verification** (if self-signed certificate)
- If using HTTP: Keep default settings

#### Triggers

Select events that trigger the webhook:

**Recommended settings:**
- ✅ **Repository push** - Code push events (required)

**Optional settings:**
- ❌ **Repository fork** - Repository fork (usually not needed)
- ❌ **Repository updated** - Repository updates (usually not needed)
- ❌ **Repository commit comment created** - Commit comments (not needed)
- ❌ **Repository commit status created** - Commit status (not needed)
- ❌ **Repository commit status updated** - Commit status updates (not needed)
- ❌ **Issue created** - Issue creation (not needed)
- ❌ **Issue updated** - Issue updates (not needed)
- ❌ **Issue comment created** - Issue comments (not needed)
- ❌ **Pull request created** - PR creation (optional)
- ❌ **Pull request updated** - PR updates (optional)
- ❌ **Pull request approved** - PR approval (optional)
- ❌ **Pull request unapproved** - PR unapproval (optional)
- ❌ **Pull request merged** - PR merge (optional)
- ❌ **Pull request declined** - PR decline (optional)
- ❌ **Pull request comment created** - PR comments (not needed)
- ❌ **Pull request comment updated** - PR comment updates (not needed)
- ❌ **Pull request comment deleted** - PR comment deletion (not needed)

### Step 4: Save Webhook

Click **Save** button to complete creation.

## Configure Git Auto Deploy

Update server configuration file:

```json
{
  "server": {
    "host": "0.0.0.0",
    "port": 9999
  },
  "repository": {
    "url": "https://bitbucket.org/your-username/your-repo.git",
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

> ⚠️ **Note**: Bitbucket does not support webhook signature verification by default. Recommend protecting webhook endpoints through other means (such as IP whitelist, HTTPS, reverse proxy authentication).

## Test Webhook

### 1. Push Code Test

```bash
# In your local repository
echo "# Test webhook" >> README.md
git add README.md
git commit -m "Test Bitbucket webhook trigger"
git push origin main
```

### 2. Check Webhook Status

1. Return to Bitbucket repository's Webhooks settings page
2. Click on the webhook you just created in the list
3. View **Recent deliveries** section
4. Check recent request status and responses

### 3. Manual Testing

On the webhook details page:
1. Click **Test connection** button
2. View test results
3. Check if server received the test request

## Troubleshooting

### Common Issue 1: Connection Timeout

**Symptom:** `Request timeout` or connection failure

**Solutions:**
- Check if server is running on correct port
- Verify firewall configuration
- Confirm network connectivity

```bash
# Check service status
systemctl status git-auto-deploy

# Check port listening
netstat -tlnp | grep 9999

# Test connectivity
curl -X POST http://your-server:9999/webhook
```

### Common Issue 2: HTTP 404 Error

**Symptom:** `404 Not Found`

**Solutions:**
- Ensure URL path is correct (should be `/webhook`)
- Check server routing configuration
- Verify server started correctly

### Common Issue 3: Insufficient Permissions

**Symptom:** Unable to create or edit webhook

**Solutions:**
- Confirm you have repository admin permissions
- Contact workspace administrator for permissions
- Check if you are a repository collaborator

### Common Issue 4: Branch Mismatch

**Symptom:** Webhook received but no deployment triggered

**Solutions:**
- Check branch filter configuration
- Ensure pushed branch name matches configuration pattern
- Review server logs for detailed information

```bash
# View logs
tail -f /var/log/git-auto-deploy.log
```

## Bitbucket-Specific Features

### 1. App Passwords

For private repositories, recommend using App Passwords:

1. Go to **Personal settings** → **App passwords**
2. Create new App Password
3. Select permissions: **Repositories: Read**
4. Use in Git URL:

```json
{
  "repository": {
    "url": "https://username:app_password@bitbucket.org/user/repo.git"
  }
}
```

### 2. SSH Keys

Use SSH for git operations:

```json
{
  "repository": {
    "url": "git@bitbucket.org:user/repo.git",
    "use_ssh": true,
    "ssh_key_path": "/path/to/private/key"
  }
}
```

### 3. Bitbucket Pipelines Integration

Use with Bitbucket Pipelines:

```yaml
# bitbucket-pipelines.yml
pipelines:
  branches:
    main:
      - step:
          name: Deploy to server
          script:
            - echo "Trigger deployment webhook"
            - curl -X POST https://deploy.example.com/webhook
```

## Security Recommendations

### 1. IP Whitelist

Bitbucket Cloud IP address ranges:
```bash
# Bitbucket Cloud IP ranges (regular updates)
# Get latest information from https://support.atlassian.com/bitbucket-cloud/docs/what-are-the-bitbucket-cloud-ip-addresses/
```

Restrict access in firewall:
```bash
# Example iptables rules
iptables -A INPUT -p tcp --dport 9999 -s 104.192.143.0/24 -j ACCEPT
iptables -A INPUT -p tcp --dport 9999 -s 34.199.54.113/32 -j ACCEPT
```

### 2. Reverse Proxy Authentication

Use Nginx to add basic authentication:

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

### 3. HTTPS Encryption

Configure SSL certificate to protect transmission:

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

### 4. Request Limiting

Prevent webhook abuse:

```nginx
# Limit request frequency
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

## Advanced Configuration

### 1. Multi-Branch Deployment

Support deployment for multiple branches:

```json
{
  "branch_filter": {
    "enabled": true,
    "type": "regex",
    "pattern": "^(master|main|develop|release/.*)$"
  }
}
```

### 2. Environment Variable Configuration

```bash
# Set environment variables
export GAD_REPO_URL="https://bitbucket.org/user/repo.git"
export GAD_LOCAL_PATH="/var/www/myapp"

# Reference in configuration file
{
  "repository": {
    "url": "${GAD_REPO_URL}",
    "local_path": "${GAD_LOCAL_PATH}"
  }
}
```

### 3. Conditional Deployment

Decide deployment based on commit information:

```json
{
  "deployment": {
    "conditions": {
      "commit_message_regex": "\\[deploy\\]"
    }
  }
}
```

### 4. Workspace Repositories

For repositories under workspace:

```json
{
  "repository": {
    "url": "https://bitbucket.org/workspace/repository.git"
  }
}
```

## Monitoring and Maintenance

### 1. Bitbucket Monitoring

View webhook delivery status:
1. Go to repository → Repository settings → Webhooks
2. Click webhook name
3. View Recent deliveries
4. Check status codes and response times

### 2. Log Analysis

```bash
# View Bitbucket webhook logs
grep "bitbucket" /var/log/git-auto-deploy.log

# Monitor successful deployments
grep "部署完成" /var/log/git-auto-deploy.log | grep bitbucket

# View error logs
grep "ERROR" /var/log/git-auto-deploy.log | grep bitbucket
```

### 3. Health Checks

```bash
# Check webhook endpoint
curl -v http://localhost:9999/webhook

# Check service health status
curl http://localhost:9999/health
```

### 4. Automated Monitoring Script

```bash
#!/bin/bash
# webhook-monitor.sh

WEBHOOK_URL="http://localhost:9999/health"
LOG_FILE="/var/log/webhook-monitor.log"

if curl -s $WEBHOOK_URL > /dev/null; then
    echo "$(date): Webhook service is running" >> $LOG_FILE
else
    echo "$(date): Webhook service is down!" >> $LOG_FILE
    # Send alert email
    mail -s "Webhook Service Alert" admin@example.com < /dev/null
fi
```

## Integration with Other Tools

### 1. Docker Integration

Execute Docker deployment after webhook trigger:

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

### 3. Kubernetes Deployment

```bash
#!/bin/bash
# k8s-deploy.sh

cd /path/to/app
git pull origin main
docker build -t myapp:$(git rev-parse HEAD) .
docker push registry.example.com/myapp:$(git rev-parse HEAD)
kubectl set image deployment/myapp myapp=registry.example.com/myapp:$(git rev-parse HEAD)
```

## Summary

After Bitbucket webhook setup is complete, the automatic deployment workflow:

1. **Development** → Push code to Bitbucket
2. **Bitbucket** → Send webhook to deployment server
3. **Git Auto Deploy** → Receive and process deployment request
4. **Server** → Execute git pull and deployment commands

Although Bitbucket does not support native webhook signature verification, through IP whitelist, HTTPS, and reverse proxy authentication, you can still achieve secure and reliable automatic deployment! 