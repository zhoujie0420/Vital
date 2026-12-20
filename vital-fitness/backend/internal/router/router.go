package router

import (
	"net/http"
	"time"

	"vital-fitness/backend/internal/config"
	"vital-fitness/backend/internal/handler"
	"vital-fitness/backend/internal/middleware"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "vital-fitness/backend/docs"
)

// SetupRouter 设置路由
func SetupRouter(mode string, wxCfg config.WeChat, dsCfg config.DashScope) *gin.Engine {
	if mode == "release" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.Default()

	// 跨域支持
	r.Use(middleware.CORS())

	// 健康检查接口
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status":  "ok",
			"message": "Vital Fitness API is running",
		})
	})

	// 初始化 handler
	authHandler := handler.NewAuthHandler(wxCfg)
	workoutHandler := handler.NewWorkoutHandler()
	workoutTemplateHandler := handler.NewWorkoutTemplateHandler()
	weightHandler := handler.NewWeightHandler()
	dietHandler := handler.NewDietHandler()
	dietPlanHandler := handler.NewDietPlanHandler()
	mealComboHandler := handler.NewMealComboHandler()
	waterHandler := handler.NewWaterHandler()
	statsHandler := handler.NewStatsHandler(dsCfg)
	foodRecognitionHandler := handler.NewFoodRecognitionHandler(dsCfg)
	apiTokenHandler := handler.NewAPITokenHandler()
	mcpHandler := handler.NewMCPHandler()

	authLimiter := middleware.RateLimitByIP(20, time.Minute)
	aiLimiter := middleware.RateLimitByUserOrIP(10, time.Minute)
	mcpLimiter := middleware.RateLimitByIP(60, time.Minute)

	// 开放个人 MCP 端点（Streamable HTTP JSON-RPC 2.0，使用 PAT 鉴权）
	r.GET("/api/mcp", mcpHandler.Info)
	r.POST("/api/mcp", mcpLimiter, mcpHandler.HandleRPC)
	r.GET("/mcp", mcpHandler.Info)
	r.POST("/mcp", mcpLimiter, mcpHandler.HandleRPC)

	// API v1 路由组
	v1 := r.Group("/api/v1")
	{
		// 认证相关接口（无需登录，含 IP 限流防撞库）
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authLimiter, authHandler.Register)
			auth.POST("/login", authLimiter, authHandler.Login)
			auth.POST("/wx-login", authLimiter, authHandler.WxLogin)
			auth.POST("/wx-bind-login", authLimiter, authHandler.WxBindLogin)
			auth.POST("/logout", authHandler.Logout)
		}

		// 需要认证的接口组
		authorized := v1.Group("/")
		authorized.Use(middleware.JWTAuth())
		{
			// 用户相关接口
			users := authorized.Group("/users")
			{
				users.GET("/profile", authHandler.GetProfile)
				users.PUT("/profile", authHandler.UpdateProfile)
				users.POST("/bind-account", authHandler.BindAccount)
				users.GET("/export", authHandler.ExportData)
				users.DELETE("/account", authHandler.DeleteAccount)
			}

			// 统计接口
			authorized.GET("/dashboard", statsHandler.GetDashboard)
			authorized.GET("/stats", statsHandler.GetStats)
			authorized.GET("/stats/exercise-progress", statsHandler.GetExerciseProgress)
			authorized.GET("/stats/weekly-report", statsHandler.GetWeeklyReport)
			authorized.POST("/stats/weekly-coach", aiLimiter, statsHandler.GetWeeklyCoach)

			// 健身记录接口
			workouts := authorized.Group("/workouts")
			{
				workouts.POST("/", workoutHandler.CreateWorkout)
				workouts.POST("/session", workoutHandler.CreateWorkoutSession)
				workouts.GET("/", workoutHandler.GetWorkouts)
				workouts.GET("/history", workoutHandler.GetExerciseHistory)
				workouts.GET("/:id", workoutHandler.GetWorkout)
				workouts.PUT("/:id", workoutHandler.UpdateWorkout)
				workouts.DELETE("/:id", workoutHandler.DeleteWorkout)
			}

			// 自定义训练模板接口
			workoutTemplates := authorized.Group("/workout-templates")
			{
				workoutTemplates.GET("/", workoutTemplateHandler.List)
				workoutTemplates.POST("/", workoutTemplateHandler.Create)
				workoutTemplates.PUT("/:id", workoutTemplateHandler.Update)
				workoutTemplates.DELETE("/:id", workoutTemplateHandler.Delete)
			}

			// 动作库接口
			exercises := authorized.Group("/exercises")
			{
				exercises.GET("/", workoutHandler.GetExercises)
				exercises.POST("/", workoutHandler.CreateExercise)
				exercises.DELETE("/:id", workoutHandler.DeleteExercise)
			}

			// 体重与身体围度记录接口
			weights := authorized.Group("/weights")
			{
				weights.POST("/", weightHandler.Create)
				weights.GET("/", weightHandler.GetList)
				weights.PUT("/:id", weightHandler.Update)
				weights.DELETE("/:id", weightHandler.Delete)
			}

			// 饮食记录接口
			diets := authorized.Group("/diets")
			{
				diets.POST("/", dietHandler.CreateRecord)
				diets.GET("/", dietHandler.GetRecords)
				diets.PUT("/:id", dietHandler.UpdateRecord)
				diets.DELETE("/:id", dietHandler.DeleteRecord)
			}

			// 饮食规划接口
			dietPlans := authorized.Group("/diet-plans")
			{
				dietPlans.GET("/", dietPlanHandler.List)
				dietPlans.POST("/", dietPlanHandler.Create)
				dietPlans.PUT("/:id", dietPlanHandler.Update)
				dietPlans.DELETE("/:id", dietPlanHandler.Delete)
				dietPlans.POST("/:id/activate", dietPlanHandler.Activate)
				dietPlans.POST("/:id/deactivate", dietPlanHandler.Deactivate)
			}

			// 云端饮食常用套餐接口
			mealCombos := authorized.Group("/meal-combos")
			{
				mealCombos.GET("/", mealComboHandler.List)
				mealCombos.POST("/", mealComboHandler.Create)
				mealCombos.DELETE("/:id", mealComboHandler.Delete)
			}

			// 饮水打卡接口
			water := authorized.Group("/water")
			{
				water.GET("/today", waterHandler.GetDaily)
				water.POST("/", waterHandler.Add)
				water.DELETE("/:id", waterHandler.Delete)
			}

			// 食物库接口
			foods := authorized.Group("/foods")
			{
				foods.GET("/", dietHandler.GetFoods)
				foods.POST("/", dietHandler.CreateFood)
				foods.DELETE("/:id", dietHandler.DeleteFood)
				foods.POST("/recognize", aiLimiter, foodRecognitionHandler.RecognizeFood)
			}

			// 个人访问令牌（MCP / 外部客户端接入）
			mcpTokens := authorized.Group("/mcp-tokens")
			{
				mcpTokens.GET("/", apiTokenHandler.List)
				mcpTokens.POST("/", authLimiter, apiTokenHandler.Create)
				mcpTokens.DELETE("/:id", apiTokenHandler.Revoke)
			}
		}
	}

	// Swagger API文档
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return r
}
