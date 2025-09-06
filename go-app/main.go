package main

import (
    "example.com/go-app/config"
    "example.com/go-app/routes"
	"log"

	"github.com/gin-gonic/gin"
)

func main() {
	// DB初期化
	db, err := config.InitDB()
	if err != nil {
		log.Fatalf("DB接続失敗: %v", err)
	}
	// Gin初期化
	r := gin.Default()

	// ルーティング設定
	routes.SetupRoutes(r, db)

	// サーバー起動
	r.Run(":8080")
}
