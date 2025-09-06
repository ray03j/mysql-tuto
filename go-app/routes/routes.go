package routes

import (
	"example.com/go-app/controllers"
	"example.com/go-app/models"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func SetupRoutes(r *gin.Engine, db *gorm.DB) {
	// マイグレーション
	models.Migrate(db)

	// コントローラ初期化
	userController := controllers.UserController{DB: db}

	// ルーティング設定
	r.GET("/users", userController.GetUsers)
	r.POST("/users", userController.CreateUser)
}
