// AI 学习助手 - 基于 CloudWeGo Eino 框架的 Web 应用入口。
// 启动流程：加载配置 → 创建 Server（初始化 LLM、RAG、Tools） → 启动 HTTP 服务。
// 这种分层初始化方式让 main.go 只做"搭积木"，不包含任何业务逻辑。
package main

import (
	"flag"
	"fmt"
	"log"
	"os"

	"github.com/NuyoahCh/einotelos/einox/config"
	"github.com/NuyoahCh/einotelos/einox/server"
)

func main() {
	port := flag.Int("port", 8080, "服务端口")
	flag.Parse()

	cfg, err := config.Load("config.yaml")
	if err != nil {
		fmt.Printf("❌ 配置错误: %v\n", err)
		fmt.Println("请确保 config.yaml 存在且 ark.api_key 已正确设置")
		os.Exit(1)
	}

	srv, err := server.New(cfg)
	if err != nil {
		log.Fatalf("❌ 初始化失败: %v", err)
	}

	fmt.Println()
	fmt.Println("╔════════════════════════════════════════════╗")
	fmt.Println("║      🎓 AI 学习助手 - Eino 教学示例        ║")
	fmt.Println("╚════════════════════════════════════════════╝")
	fmt.Println()
	fmt.Printf("🚀 服务已启动: http://localhost:%d\n", *port)
	fmt.Println()

	if err := srv.Run(*port); err != nil {
		log.Fatalf("服务启动失败: %v", err)
	}
}
