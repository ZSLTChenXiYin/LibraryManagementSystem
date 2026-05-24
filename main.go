package main

import (
	"LibraryManagementSystem/core/conf"
	"LibraryManagementSystem/core/httpserv"
	"LibraryManagementSystem/core/log"
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	httpserver := httpserv.Engine().HTTPServer(int(*conf.Conf().ServerConfig.HTTPPort))

	runHttpServer(httpserver)

	log.StdLogger().Infof("HTTP 服务启动成功")

	// 创建退出信号通道
	quit := make(chan os.Signal, 1)
	// 等待中断信号
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	stopHttpServer(httpserver)

	log.StdLogger().Infof("HTTP 服务退出")
}

func runHttpServer(server *http.Server) {
	// 在 goroutine 中启动服务器
	go func() {
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			panic(err)
		}
	}()
}

func stopHttpServer(server *http.Server) {
	// 设置优雅关闭超时时间
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 关闭服务器
	if err := server.Shutdown(ctx); err != nil {
		panic(err)
	}
}
