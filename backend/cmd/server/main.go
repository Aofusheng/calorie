package main

import (
	"log"

	"nutrition-backend/internal/config"
	"nutrition-backend/internal/handlers"
	"nutrition-backend/internal/middleware"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	// 加载配置
	cfg := config.LoadConfig()

	// 初始化数据库
	config.InitDB(cfg)

	// 初始化JWT
	middleware.InitJWT(cfg.JWTSecret)

	// 创建Gin路由器
	r := gin.Default()

	// CORS配置 - 允许Vue前端跨域
	r.Use(cors.New(cors.Config{
		AllowOrigins:     []string{"http://localhost:5173", "http://127.0.0.1:5173", "http://localhost:5174", "http://127.0.0.1:5174"},
		AllowMethods:     []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
	}))

	// 健康检查
	r.GET("/api/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok", "service": "nutrition-analysis-backend"})
	})

	// 认证相关（无需JWT）
	authHandler := handlers.NewAuthHandler()
	r.POST("/api/auth/login", authHandler.Login)
	r.POST("/api/auth/register", authHandler.Register)

	// 初始化Handler
	userHandler := handlers.NewUserHandler()
	dietHandler := handlers.NewDietHandler()
	analysisHandler := handlers.NewAnalysisHandler()
	recommendHandler := handlers.NewRecommendHandler()
	adminHandler := handlers.NewAdminHandler()

	// API路由 - 需要认证
	api := r.Group("/api")
	api.Use(middleware.AuthRequired())
	{
		// 用户中心
		user := api.Group("/user")
		{
			user.GET("/profile", userHandler.GetProfile)
			user.PUT("/profile", userHandler.SaveProfile)
			user.GET("/goal", userHandler.GetGoal)
			user.PUT("/goal", userHandler.SaveGoal)
			user.GET("/health-tags", userHandler.GetHealthTags)
			user.POST("/health-tags", userHandler.AddHealthTag)
			user.DELETE("/health-tags/:id", userHandler.RemoveHealthTag)
		}

		// 饮食记录
		diet := api.Group("/diet")
		{
			diet.POST("/records", dietHandler.CreateRecord)
			diet.GET("/records", dietHandler.GetRecordsByDate)
			diet.GET("/records/range", dietHandler.GetRecordsByRange)
			diet.DELETE("/records/:id", dietHandler.DeleteRecord)
			diet.GET("/foods", dietHandler.GetFoodItems)
		}

		// 营养分析
		analysis := api.Group("/analysis")
		{
			analysis.GET("/daily", analysisHandler.GetDailySummary)
			analysis.GET("/meal-energy", analysisHandler.GetMealEnergy)
			analysis.GET("/macro-ratio", analysisHandler.GetMacroRatio)
			analysis.GET("/trend", analysisHandler.GetHistoryTrend)
		}

		// 智能推荐 & 预警
		recommend := api.Group("/recommend")
		{
			recommend.POST("/generate-daily", recommendHandler.GenerateDailyPlan)
			recommend.POST("/food-swaps", recommendHandler.GenerateFoodSwaps)
			recommend.POST("/shopping-list", recommendHandler.GenerateShoppingList)
			recommend.POST("/check-alerts", recommendHandler.CheckAlerts)
			recommend.GET("/alerts", recommendHandler.GetAlerts)
			recommend.PUT("/alerts/:id/read", recommendHandler.MarkAlertRead)
			recommend.GET("/list", recommendHandler.GetRecommendations)
		}

		// 后台管理 - 需要管理员权限
		admin := api.Group("/admin")
		admin.Use(middleware.AdminRequired())
		{
			admin.GET("/foods", adminHandler.GetFoodItems)
			admin.POST("/foods", adminHandler.CreateFoodItem)
			admin.PUT("/foods/:id", adminHandler.UpdateFoodItem)
			admin.DELETE("/foods/:id", adminHandler.DeleteFoodItem)
			admin.GET("/categories", adminHandler.GetCategories)
			admin.GET("/categories/flat", adminHandler.GetAllCategories)
			admin.POST("/categories", adminHandler.CreateCategory)
			admin.PUT("/categories/:id", adminHandler.UpdateCategory)
			admin.DELETE("/categories/:id", adminHandler.DeleteCategory)
			admin.GET("/stats", adminHandler.GetStats)
		}
	}

	// 启动服务器
	log.Printf("服务器启动于 :%s", cfg.ServerPort)
	if err := r.Run(":" + cfg.ServerPort); err != nil {
		log.Fatalf("服务器启动失败: %v", err)
	}
}
