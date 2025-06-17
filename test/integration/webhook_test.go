package integration

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestServer 包含测试服务器的配置
type TestServer struct {
	BaseURL string
	Secret  string
}

// NewTestServer 创建新的测试服务器配置
func NewTestServer() *TestServer {
	return &TestServer{
		BaseURL: "http://localhost:9999",
		Secret:  "test-secret-key",
	}
}

// setupTestEnvironment 设置测试环境
func setupTestEnvironment(t *testing.T) (*TestServer, func()) {
	// 创建临时目录作为仓库路径
	tempDir, err := os.MkdirTemp("", "git-auto-deploy-test-*")
	require.NoError(t, err)

	// 创建测试配置文件
	configPath := filepath.Join(tempDir, "test-config.json")
	config := map[string]interface{}{
		"server": map[string]interface{}{
			"port": 9999,
			"host": "localhost",
		},
		"repository": map[string]interface{}{
			"url":         "https://github.com/test/test.git",
			"local_path":  tempDir + "/repo",
			"branch":      "main",
			"branch_type": "exact",
		},
		"webhook": map[string]interface{}{
			"platform":             "github",
			"signature_validation": true,
			"secret":               "test-secret-key",
		},
		"commands": map[string]interface{}{
			"git_pull":       false, // 禁用真实的git操作
			"docker_build":   map[string]interface{}{"enabled": false},
			"docker_compose": map[string]interface{}{"enabled": false},
		},
		"logging": map[string]interface{}{
			"level":  "debug",
			"format": "text",
		},
	}

	configData, err := json.MarshalIndent(config, "", "  ")
	require.NoError(t, err)

	err = os.WriteFile(configPath, configData, 0644)
	require.NoError(t, err)

	// 设置环境变量
	os.Setenv("GAD_CONFIG_FILE", configPath)

	testServer := NewTestServer()

	// 清理函数
	cleanup := func() {
		os.RemoveAll(tempDir)
		os.Unsetenv("GAD_CONFIG_FILE")
	}

	return testServer, cleanup
}

// generateGitHubSignature 生成GitHub webhook签名
func generateGitHubSignature(payload []byte, secret string) string {
	h := hmac.New(sha256.New, []byte(secret))
	h.Write(payload)
	return "sha256=" + hex.EncodeToString(h.Sum(nil))
}

// createGitHubWebhookPayload 创建GitHub webhook载荷
func createGitHubWebhookPayload() map[string]interface{} {
	return map[string]interface{}{
		"ref": "refs/heads/main",
		"repository": map[string]interface{}{
			"name":      "test-repo",
			"full_name": "testuser/test-repo",
			"clone_url": "https://github.com/testuser/test-repo.git",
		},
		"head_commit": map[string]interface{}{
			"id":      "abc123def456",
			"message": "Test commit for webhook",
			"author": map[string]interface{}{
				"name":  "Test User",
				"email": "test@example.com",
			},
		},
		"pusher": map[string]interface{}{
			"name":  "Test User",
			"email": "test@example.com",
		},
	}
}

// waitForServer 等待服务器启动
func waitForServer(baseURL string, timeout time.Duration) error {
	client := &http.Client{Timeout: 5 * time.Second}
	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		resp, err := client.Get(baseURL + "/health")
		if err == nil {
			resp.Body.Close()
			if resp.StatusCode == http.StatusOK {
				return nil
			}
		}
		time.Sleep(500 * time.Millisecond)
	}

	return fmt.Errorf("服务器在%v内未能启动", timeout)
}

func TestWebhookIntegration(t *testing.T) {
	if testing.Short() {
		t.Skip("跳过集成测试（使用 -short 标志）")
	}

	testServer, cleanup := setupTestEnvironment(t)
	defer cleanup()

	// 注意：这个测试假设服务器已经在运行
	// 在实际的CI/CD环境中，你可能需要在测试前启动服务器
	t.Run("健康检查", func(t *testing.T) {
		resp, err := http.Get(testServer.BaseURL + "/health")
		if err != nil {
			t.Skip("服务器未运行，跳过集成测试。请先运行: ./git-auto-deploy -c config.test.json")
		}
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		var healthResp map[string]interface{}
		err = json.Unmarshal(body, &healthResp)
		require.NoError(t, err)

		assert.Equal(t, "ok", healthResp["status"])
	})

	t.Run("状态端点", func(t *testing.T) {
		resp, err := http.Get(testServer.BaseURL + "/status")
		if err != nil {
			t.Skip("服务器未运行，跳过集成测试")
		}
		defer resp.Body.Close()

		assert.Equal(t, http.StatusOK, resp.StatusCode)

		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		var statusResp map[string]interface{}
		err = json.Unmarshal(body, &statusResp)
		require.NoError(t, err)

		assert.Contains(t, statusResp, "server")
		assert.Contains(t, statusResp, "webhook")
	})

	t.Run("有效的GitHub webhook", func(t *testing.T) {
		payload := createGitHubWebhookPayload()
		payloadBytes, err := json.Marshal(payload)
		require.NoError(t, err)

		signature := generateGitHubSignature(payloadBytes, testServer.Secret)

		req, err := http.NewRequest("POST", testServer.BaseURL+"/webhook", bytes.NewBuffer(payloadBytes))
		require.NoError(t, err)

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Hub-Signature-256", signature)
		req.Header.Set("X-GitHub-Event", "push")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Skip("服务器未运行，跳过集成测试")
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)

		// 根据配置，可能返回200（成功）或其他状态码
		t.Logf("响应状态: %d, 响应体: %s", resp.StatusCode, string(body))

		// 由于我们禁用了实际的命令执行，应该会成功处理webhook
		assert.True(t, resp.StatusCode >= 200 && resp.StatusCode < 300)
	})

	t.Run("无效签名的webhook", func(t *testing.T) {
		payload := createGitHubWebhookPayload()
		payloadBytes, err := json.Marshal(payload)
		require.NoError(t, err)

		// 使用错误的签名
		invalidSignature := "sha256=invalid_signature"

		req, err := http.NewRequest("POST", testServer.BaseURL+"/webhook", bytes.NewBuffer(payloadBytes))
		require.NoError(t, err)

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Hub-Signature-256", invalidSignature)
		req.Header.Set("X-GitHub-Event", "push")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Skip("服务器未运行，跳过集成测试")
		}
		defer resp.Body.Close()

		// 应该返回401未授权
		assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)
	})

	t.Run("不匹配分支的webhook", func(t *testing.T) {
		payload := createGitHubWebhookPayload()
		// 修改为不匹配的分支
		payload["ref"] = "refs/heads/feature/test"

		payloadBytes, err := json.Marshal(payload)
		require.NoError(t, err)

		signature := generateGitHubSignature(payloadBytes, testServer.Secret)

		req, err := http.NewRequest("POST", testServer.BaseURL+"/webhook", bytes.NewBuffer(payloadBytes))
		require.NoError(t, err)

		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("X-Hub-Signature-256", signature)
		req.Header.Set("X-GitHub-Event", "push")

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Skip("服务器未运行，跳过集成测试")
		}
		defer resp.Body.Close()

		// 应该返回200但不执行部署
		assert.Equal(t, http.StatusOK, resp.StatusCode)
	})

	t.Run("不支持的HTTP方法", func(t *testing.T) {
		req, err := http.NewRequest("GET", testServer.BaseURL+"/webhook", nil)
		require.NoError(t, err)

		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Skip("服务器未运行，跳过集成测试")
		}
		defer resp.Body.Close()

		// 应该返回405方法不允许
		assert.Equal(t, http.StatusMethodNotAllowed, resp.StatusCode)
	})
}
