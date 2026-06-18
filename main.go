package main

import (
	"context"
	"flag"
	"fmt"
	"inspection-center/api"
	"inspection-center/database"
	"inspection-center/models"
	"inspection-center/service"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	addr := flag.String("addr", ":8080", "HTTP server address")
	dbPath := flag.String("db", "inspection.db", "SQLite database path")
	flag.Parse()

	db, err := database.NewDB(*dbPath)
	if err != nil {
		log.Fatalf("init database: %v", err)
	}
	defer db.Close()

	svc := service.NewService(db)
	handler := api.NewHandler(svc)

	mux := http.NewServeMux()
	handler.RegisterRoutes(mux)

	srv := &http.Server{
		Addr:    *addr,
		Handler: mux,
	}

	pendingFilter := models.AlertFilter{
		Status: statusPtr(models.AlertStatusPending),
	}
	pending, err := svc.ListAlerts(pendingFilter)
	if err != nil {
		log.Fatalf("list pending alerts: %v", err)
	}
	confirmedFilter := models.AlertFilter{
		Status: statusPtr(models.AlertStatusConfirmed),
	}
	confirmed, err := svc.ListAlerts(confirmedFilter)
	if err != nil {
		log.Fatalf("list confirmed alerts: %v", err)
	}
	log.Printf("系统启动，恢复待处理告警 %d 条，已确认告警 %d 条", len(pending), len(confirmed))

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	go func() {
		ticker := time.NewTicker(30 * time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				alerts, err := svc.CheckTimeouts(time.Now())
				if err != nil {
					log.Printf("check timeouts error: %v", err)
					continue
				}
				if len(alerts) > 0 {
					log.Printf("检测到超时，生成 %d 条告警", len(alerts))
				}
			}
		}
	}()

	go func() {
		sigCh := make(chan os.Signal, 1)
		signal.Notify(sigCh, syscall.SIGINT, syscall.SIGTERM)
		<-sigCh
		log.Println("收到关闭信号，正在优雅关闭...")
		cancel()
		shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer shutdownCancel()
		if err := srv.Shutdown(shutdownCtx); err != nil {
			log.Printf("shutdown error: %v", err)
		}
	}()

	log.Printf("服务启动，监听 %s", *addr)
	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("listen: %v", err)
	}
	fmt.Println("服务已关闭")
}

func statusPtr(s models.AlertStatus) *models.AlertStatus {
	return &s
}
