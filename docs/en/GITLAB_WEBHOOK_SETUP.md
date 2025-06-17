# GitLab Webhook Setup Guide

[🇨🇳 中文](../GITLAB_WEBHOOK_SETUP.md) | 🇺🇸 English

This guide provides detailed instructions on how to set up webhooks in GitLab projects to use Git Auto Deploy for automatic deployment.

## Prerequisites

### 1. Permission Requirements

Setting up webhooks requires one of the following permissions:
- **Project maintainer permissions** (Maintainer)
- **Project owner permissions** (Owner)
- **Group owner permissions** (for group projects)

### 2. Server Requirements

- Git Auto Deploy server deployed and running
- Server has public IP or domain name
- Firewall has opened webhook port (default 9999)

## Setup Steps

### Step 1: Access Project Settings

1. Log in to GitLab and navigate to the target project
2. Click **Settings** in the left navigation bar
3. Click **Webhooks** in the settings menu

### Step 2: Configure Webhook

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

#### Secret Token
Enter a secure secret key:
```bash
# Generate key
openssl rand -hex 32
```

#### Trigger Events

Check the following events:
- ✅ **Push events** - Code push events
- ❌ **Tag push events** - Tag pushes (usually not needed)
- ❌ **Comments** - Comments (not needed)
- ❌ **Confidential Comments** - Confidential comments (not needed)
- ❌ **Issues events** - Issue events (not needed)
- ❌ **Confidential Issues events** - Confidential issues (not needed)
- ❌ **Merge request events** - Merge requests (optional)
- ❌ **Wiki Page events** - Wiki pages (not needed)
- ❌ **Deployment events** - Deployment events (not needed)
- ❌ **Job events** - Job events (not needed)
- ❌ **Pipeline events** - Pipeline events (not needed)
- ❌ **Subgroup events** - Subgroup events (not needed)
- ❌ **Member events** - Member events (not needed)
- ❌ **Push events for matching tags** - Matching tag pushes (not needed)

#### SSL verification
- If using HTTPS: Keep enabled
- If using HTTP: Can be disabled

### Step 3: Add Webhook

Click **Add webhook** button to complete creation.

## Configure Git Auto Deploy

Update server configuration file:

```json
{
  "server": {
    "host": "0.0.0.0",
    "port": 9999
  },
  "repository": {
    "url": "https://gitlab.com/your-username/your-project.git",
    "local_path": "/path/to/local/repo",
    "platform": "gitlab"
  },
  "webhook": {
    "platform": "gitlab",
    "signature_validation": true,
    "secret": "your-secret-token-set-in-gitlab"
  },
  "branch_filter": {
    "enabled": true,
    "type": "exact",
    "pattern": "main"
  }
}
```

## Test Webhook

### 1. Push Code Test

```bash
# In your local repository
echo "# Test webhook" >> README.md
git add README.md
git commit -m "Test GitLab webhook trigger"
git push origin main
```

### 2. Check Webhook Status

1. Return to GitLab project's Webhooks settings page
2. Click **Test** button on the webhook in the list
3. Select **Push events** for testing
4. Check test results and response status

### 3. View Recent Deliveries

On the webhook details page you can view:
- **Request URL** - Request URL
- **Request headers** - Request headers
- **Request body** - Request body content
- **Response status** - Response status code
- **Response body** - Response content

## Troubleshooting

### Common Issue 1: Connection Refused

**Symptom:** `Connection refused` or timeout errors

**Solutions:**
- Check if server is running
- Verify firewall settings
- Confirm port is open

```bash
# Check if service is running
ps aux | grep git-auto-deploy

# Check port listening
netstat -tlnp | grep 9999
```

### Common Issue 2: SSL Certificate Verification Failed

**Symptom:** `SSL certificate verify failed`

**Solutions:**
- Use valid SSL certificate
- Or disable SSL verification in GitLab webhook settings
- Or use HTTP protocol

### Common Issue 3: Token Verification Failed

**Symptom:** HTTP 401 error

**Solutions:**
- Ensure secret in config file matches GitLab setting
- Check if secret contains special characters
- Verify webhook platform is set to "gitlab"

### Common Issue 4: Insufficient Permissions

**Symptom:** `403 Forbidden` or unable to set up webhook

**Solutions:**
- Confirm you have project maintainer or owner permissions
- Contact project administrator for permissions

## GitLab-Specific Features

### 1. Branch Protection

If branch protection is enabled, webhooks can still work normally, but deployment may fail. Ensure:
- Server has sufficient permissions to pull code
- If using SSH, ensure keys are configured correctly

### 2. CI/CD Integration

GitLab webhooks can work with CI/CD pipelines:

```yaml
# .gitlab-ci.yml
deploy:
  stage: deploy
  script:
    - echo "Trigger external deployment webhook"
    - curl -X POST https://deploy.example.com/webhook
  only:
    - main
```

### 3. Environment Variables

Set environment variables in GitLab CI/CD:
- `GAD_WEBHOOK_SECRET`: webhook secret
- `GAD_DEPLOY_URL`: deployment server URL

## Security Recommendations

### 1. Use Strong Keys
```bash
# Generate secure key
openssl rand -base64 32
```

### 2. IP Whitelist

GitLab.com webhook IP address ranges:
```
# These IPs may change, recommend regular checking
# https://docs.gitlab.com/ee/user/gitlab_com/#ip-range
```

### 3. HTTPS Encryption
Recommend using HTTPS to protect webhook transmission:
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

### 4. Request Limiting
```nginx
# Limit request frequency
location /webhook {
    limit_req zone=webhook burst=5;
    proxy_pass http://127.0.0.1:9999/webhook;
}
```

## Advanced Configuration

### 1. Multi-Branch Deployment

Support feature branch automatic deployment:
```json
{
  "branch_filter": {
    "enabled": true,
    "type": "regex",
    "pattern": "^(main|develop|feature/.*)$"
  }
}
```

### 2. Conditional Deployment

Decide deployment based on commit message:
```json
{
  "deployment": {
    "conditions": {
      "commit_message_contains": "[deploy]"
    }
  }
}
```

### 3. Private Repositories

For private GitLab repositories:
```json
{
  "repository": {
    "url": "https://gitlab-ci-token:${CI_JOB_TOKEN}@gitlab.com/user/repo.git",
    "use_ssh": false
  }
}
```

Or use SSH:
```json
{
  "repository": {
    "url": "git@gitlab.com:user/repo.git",
    "use_ssh": true,
    "ssh_key_path": "/path/to/private/key"
  }
}
```

## Monitoring and Logs

### 1. GitLab Integration Logs

View webhook sending logs:
1. Go to project → Settings → Webhooks
2. Click webhook → Edit
3. View Recent Deliveries

### 2. Server Log Monitoring

```bash
# Real-time monitoring
tail -f /var/log/git-auto-deploy.log | grep gitlab

# View GitLab-related errors
grep "gitlab" /var/log/git-auto-deploy.log | grep ERROR
```

### 3. Set Up Alerts

```bash
# Monitor webhook failures
grep "gitlab webhook failed" /var/log/git-auto-deploy.log | \
  mail -s "GitLab Webhook Alert" admin@example.com
```

## Summary

After GitLab webhook setup is complete, the automatic deployment workflow:

1. **Development** → Push code to GitLab
2. **GitLab** → Send webhook to deployment server
3. **Git Auto Deploy** → Verify token and process deployment
4. **Server** → Execute git pull and deployment scripts

This achieves automated deployment for GitLab projects! 