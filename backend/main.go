// Package main 是密码生成器应用的后端入口。
// 启动一个 HTTP 服务器，提供密码生成和强度检测的 API。
package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
	"password-generator/handler"
)

// corsMiddleware 添加 CORS 头部，允许前端跨域访问。
func corsMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")

		// 预检请求直接返回
		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next(w, r)
	}
}

// loggingMiddleware 记录每个请求的方法、路径和耗时。
func loggingMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		log.Printf("[%s] %s", r.Method, r.URL.Path)
		next(w, r)
	}
}

func main() {
	// 注册路由
	http.HandleFunc("/api/generate", loggingMiddleware(corsMiddleware(handler.HandleGenerate)))
	http.HandleFunc("/api/check-strength", loggingMiddleware(corsMiddleware(handler.HandleCheckStrength)))

	// 健康检查端点
	http.HandleFunc("/api/health", corsMiddleware(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"ok"}`)
	}))

	// 获取端口，默认 8080
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Println("========================================")
	fmt.Println("  密码生成器 API 服务")
	fmt.Printf("  监听端口: %s\n", port)
	fmt.Println("  API 端点:")
	fmt.Println("    POST /api/generate       - 生成密码")
	fmt.Println("    POST /api/check-strength - 检测密码强度")
	fmt.Println("    GET  /api/health         - 健康检查")
	fmt.Println("========================================")

	if err := http.ListenAndServe(":"+port, nil); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
