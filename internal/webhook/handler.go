package webhook

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"git-auto-deploy/internal/branch"
	"git-auto-deploy/internal/executor"
	"git-auto-deploy/internal/logger"
	"git-auto-deploy/pkg/models"
)

// Handler webhook处理器
type Handler struct {
	config           models.Config
	branchFilter     *branch.Filter
	pipelineExecutor *executor.PipelineExecutor
	verifierFactory  *VerifierFactory
	logger           logger.Logger
	mutex            sync.Mutex // 防止并发执行部署
}

// NewHandler 创建webhook处理器
func NewHandler(config models.Config, log logger.Logger) (*Handler, error) {
	// 创建分支过滤器
	branchFilter, err := branch.NewFilter(config.BranchFilter)
	if err != nil {
		return nil, err
	}

	// 创建管道执行器
	pipelineExecutor := executor.NewPipelineExecutor(config, log)

	// 创建验证器工厂
	verifierFactory := NewVerifierFactory()

	return &Handler{
		config:           config,
		branchFilter:     branchFilter,
		pipelineExecutor: pipelineExecutor,
		verifierFactory:  verifierFactory,
		logger:           log,
	}, nil
}

// ServeHTTP 实现http.Handler接口
func (h *Handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// 只处理POST请求
	if r.Method != http.MethodPost {
		h.writeErrorResponse(w, http.StatusMethodNotAllowed, "只支持POST请求")
		return
	}

	// 记录请求日志
	h.logger.Infof("收到webhook请求: %s %s", r.Method, r.URL.Path)

	// 读取请求体
	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Errorf("读取请求体失败: %v", err)
		h.writeErrorResponse(w, http.StatusBadRequest, "读取请求体失败")
		return
	}
	defer r.Body.Close()

	// 解析webhook事件
	webhookEvent, err := h.parseWebhookEvent(r, body)
	if err != nil {
		h.logger.Errorf("解析webhook事件失败: %v", err)
		h.writeErrorResponse(w, http.StatusBadRequest, err.Error())
		return
	}

	// 验证签名
	if h.config.Webhook.EnableSignatureVerify {
		if err := h.verifySignature(webhookEvent); err != nil {
			h.logger.Errorf("签名验证失败: %v", err)
			h.writeErrorResponse(w, http.StatusUnauthorized, "签名验证失败")
			return
		}
	}

	// 验证分支
	branchName := webhookEvent.ExtractBranch()
	if err := h.branchFilter.ValidateBranch(branchName); err != nil {
		h.logger.Infof("分支不匹配，跳过处理: %s", branchName)
		h.writeSuccessResponse(w, "分支不匹配，跳过处理")
		return
	}

	// 异步处理部署
	go h.handleDeployment(context.Background(), webhookEvent)

	// 立即返回成功响应
	h.writeSuccessResponse(w, "webhook已接收，正在处理部署")
}

// parseWebhookEvent 解析webhook事件
func (h *Handler) parseWebhookEvent(r *http.Request, body []byte) (*models.WebhookEvent, error) {
	// 获取请求头信息
	headers := models.WebhookHeaders{
		Signature:   r.Header.Get("X-Hub-Signature-256"),
		Event:       r.Header.Get("X-GitHub-Event"),
		Delivery:    r.Header.Get("X-GitHub-Delivery"),
		UserAgent:   r.Header.Get("User-Agent"),
		ContentType: r.Header.Get("Content-Type"),
	}

	// 如果是GitLab
	if headers.Event == "" {
		headers.Event = r.Header.Get("X-Gitlab-Event")
		headers.Signature = r.Header.Get("X-Gitlab-Token")
	}

	// 如果是Bitbucket
	if headers.Event == "" {
		headers.Event = r.Header.Get("X-Event-Key")
		headers.Signature = r.Header.Get("X-Hub-Signature")
	}

	// 获取验证器
	verifier, err := h.verifierFactory.GetVerifier(h.config.Repository.Platform)
	if err != nil {
		return nil, err
	}

	// 解析payload
	webhookEvent, err := verifier.ParsePayload(body)
	if err != nil {
		return nil, err
	}

	// 补充请求信息
	webhookEvent.Platform = h.config.Repository.Platform
	webhookEvent.Signature = headers.Signature
	webhookEvent.RawPayload = body
	webhookEvent.ReceivedAt = time.Now()

	return webhookEvent, nil
}

// verifySignature 验证签名
func (h *Handler) verifySignature(event *models.WebhookEvent) error {
	verifier, err := h.verifierFactory.GetVerifier(event.Platform)
	if err != nil {
		return err
	}

	return verifier.Verify(event.RawPayload, event.Signature, h.config.Webhook.Secret)
}

// handleDeployment 处理部署
func (h *Handler) handleDeployment(ctx context.Context, event *models.WebhookEvent) {
	// 加锁防止并发部署
	h.mutex.Lock()
	defer h.mutex.Unlock()

	branchName := event.ExtractBranch()
	commitID := ""
	if event.HeadCommit != nil {
		commitID = event.HeadCommit.ID
	}

	h.logger.WithFields(map[string]interface{}{
		"platform":   event.Platform,
		"repository": event.Repository.FullName,
		"branch":     branchName,
		"commit":     commitID,
	}).Info("开始处理部署")

	// 执行部署管道
	result, err := h.pipelineExecutor.Execute(ctx)
	if err != nil {
		h.logger.WithFields(map[string]interface{}{
			"error":      err.Error(),
			"repository": event.Repository.FullName,
			"branch":     branchName,
		}).Error("部署失败")
		return
	}

	// 记录部署结果
	if result.Success {
		h.logger.WithFields(map[string]interface{}{
			"duration":   result.Duration.String(),
			"steps":      len(result.Steps),
			"repository": event.Repository.FullName,
			"branch":     branchName,
		}).Info("部署成功")
	} else {
		h.logger.WithFields(map[string]interface{}{
			"error":      result.ErrorMessage,
			"duration":   result.Duration.String(),
			"repository": event.Repository.FullName,
			"branch":     branchName,
		}).Error("部署失败")
	}
}

// writeSuccessResponse 写入成功响应
func (h *Handler) writeSuccessResponse(w http.ResponseWriter, message string) {
	response := map[string]interface{}{
		"status":  "success",
		"message": message,
		"time":    time.Now().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}

// writeErrorResponse 写入错误响应
func (h *Handler) writeErrorResponse(w http.ResponseWriter, statusCode int, message string) {
	response := map[string]interface{}{
		"status":  "error",
		"message": message,
		"time":    time.Now().Format(time.RFC3339),
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)
}

// GetStatus 获取状态信息（用于健康检查）
func (h *Handler) GetStatus(ctx context.Context) (map[string]interface{}, error) {
	status := map[string]interface{}{
		"status":    "running",
		"timestamp": time.Now().Format(time.RFC3339),
		"config": map[string]interface{}{
			"platform":      h.config.Repository.Platform,
			"repository":    h.config.Repository.URL,
			"branch_filter": h.config.BranchFilter.Pattern,
		},
	}

	// 获取管道状态
	pipelineStatus, err := h.pipelineExecutor.GetStatus(ctx)
	if err != nil {
		status["pipeline_error"] = err.Error()
	} else {
		status["pipeline"] = pipelineStatus
	}

	return status, nil
}

// ValidateConfiguration 验证配置
func (h *Handler) ValidateConfiguration() error {
	// 验证环境
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := h.pipelineExecutor.ValidateEnvironment(ctx); err != nil {
		return fmt.Errorf("环境验证失败: %w", err)
	}

	// 验证平台支持
	if _, err := h.verifierFactory.GetVerifier(h.config.Repository.Platform); err != nil {
		return fmt.Errorf("平台验证失败: %w", err)
	}

	return nil
}
