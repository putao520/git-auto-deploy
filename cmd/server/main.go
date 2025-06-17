package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"git-auto-deploy/internal/config"
	"git-auto-deploy/internal/logger"
	"git-auto-deploy/internal/webhook"

	"github.com/gorilla/mux"
	"github.com/spf13/cobra"
)

var (
	// 版本信息
	Version   = "dev"
	GitCommit = "unknown"
	BuildTime = "unknown"

	// 命令行参数
	cfgFile string
)

// rootCmd 根命令
var rootCmd = &cobra.Command{
	Use:   "git-auto-deploy",
	Short: "Git Auto Deploy - 基于webhook的自动化部署工具",
	Long: `Git Auto Deploy 是一个轻量级的自动化部署工具。
它监听来自GitHub、GitLab或Bitbucket的webhook，
并自动执行git pull、docker build和docker compose部署。`,
	Run: runServer,
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&cfgFile, "config", "c", "config.json", "配置文件路径")

	// 添加版本命令
	rootCmd.AddCommand(&cobra.Command{
		Use:   "version",
		Short: "显示版本信息",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Printf("Git Auto Deploy %s\n", Version)
			fmt.Printf("Git Commit: %s\n", GitCommit)
			fmt.Printf("Build Time: %s\n", BuildTime)
		},
	})
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// runServer 运行服务器
func runServer(cmd *cobra.Command, args []string) {
	// 加载配置
	configManager := config.NewManager()
	if err := configManager.LoadFromFile(cfgFile); err != nil {
		fmt.Fprintf(os.Stderr, "加载配置失败: %v\n", err)
		os.Exit(1)
	}

	cfg := configManager.GetConfig()

	// 初始化日志
	if err := logger.InitDefaultLogger(cfg.Logging); err != nil {
		fmt.Fprintf(os.Stderr, "初始化日志失败: %v\n", err)
		os.Exit(1)
	}

	log := logger.DefaultLogger

	// 打印启动信息
	log.Infof("Git Auto Deploy %s 正在启动...", Version)
	log.Infof("Git Commit: %s", GitCommit)
	log.Infof("Build Time: %s", BuildTime)
	log.Infof("配置文件: %s", cfgFile)

	// 创建webhook处理器
	webhookHandler, err := webhook.NewHandler(*cfg, log)
	if err != nil {
		log.Fatalf("创建webhook处理器失败: %v", err)
	}

	// 验证配置
	if err := webhookHandler.ValidateConfiguration(); err != nil {
		log.Fatalf("配置验证失败: %v", err)
	}

	// 创建路由
	router := mux.NewRouter()

	// 健康检查路由
	router.HandleFunc("/health", healthHandler).Methods("GET")

	// 状态路由
	router.HandleFunc("/status", func(w http.ResponseWriter, r *http.Request) {
		statusHandler(w, r, webhookHandler)
	}).Methods("GET")

	// Webhook路由
	router.PathPrefix(cfg.Webhook.Endpoint).Handler(webhookHandler)

	// 创建HTTP服务器
	srv := &http.Server{
		Addr:         fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:      router,
		ReadTimeout:  cfg.Server.ReadTimeout,
		WriteTimeout: cfg.Server.WriteTimeout,
	}

	// 启动服务器
	go func() {
		log.Infof("HTTP服务器正在监听 %s", srv.Addr)
		log.Infof("Webhook端点: %s", cfg.Webhook.Endpoint)
		log.Infof("仓库: %s", cfg.Repository.URL)
		log.Infof("分支过滤: %s = %s", cfg.BranchFilter.Type, cfg.BranchFilter.Pattern)

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("启动HTTP服务器失败: %v", err)
		}
	}()

	// 等待中断信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	<-sigChan
	log.Info("收到中断信号，正在优雅关闭...")

	// 优雅关闭
	if cfg.Server.EnableGracefulStop {
		ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()

		if err := srv.Shutdown(ctx); err != nil {
			log.Errorf("服务器关闭失败: %v", err)
		}
	}

	log.Info("服务器已关闭")
}

// healthHandler 健康检查处理器
func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, `{"status":"healthy","timestamp":"%s"}`, time.Now().Format(time.RFC3339))
}

// statusHandler 状态处理器
func statusHandler(w http.ResponseWriter, r *http.Request, handler *webhook.Handler) {
	ctx, cancel := context.WithTimeout(r.Context(), 30*time.Second)
	defer cancel()

	status, err := handler.GetStatus(ctx)
	if err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusInternalServerError)
		fmt.Fprintf(w, `{"error":"%s"}`, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	// 简单的JSON序列化
	fmt.Fprint(w, "{")
	first := true
	for k, v := range status {
		if !first {
			fmt.Fprint(w, ",")
		}
		fmt.Fprintf(w, `"%s":"%v"`, k, v)
		first = false
	}
	fmt.Fprint(w, "}")
}
