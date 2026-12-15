package router

import (
	"net/http"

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
	// moodHandler := handler.NewMoodHandler() // 心情模块暂时关闭
	dietHandler := handler.NewDietHandler()
	dietPlanHandler := handler.NewDietPlanHandler()
	waterHandler := handler.NewWaterHandler()
	statsHandler := handler.NewStatsHandler()
	foodRecognitionHandler := handler.NewFoodRecognitionHandler(dsCfg)

	// API v1 路由组
	v1 := r.Group("/api/v1")
	{
		// 认证相关接口（无需登录）
		auth := v1.Group("/auth")
		{
			auth.POST("/register", authHandler.Register)
			auth.POST("/login", authHandler.Login)
			auth.POST("/wx-login", authHandler.WxLogin)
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
			}

			// 统计接口
			authorized.GET("/dashboard", statsHandler.GetDashboard)
			authorized.GET("/stats", statsHandler.GetStats)
			authorized.GET("/stats/exercise-progress", statsHandler.GetExerciseProgress)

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
			}

			// 心情记录接口（暂时关闭）
			// moods := authorized.Group("/moods")
			// {
			// 	moods.POST("/", moodHandler.Create)
			// 	moods.GET("/", moodHandler.GetList)
			// }

			// 体重记录接口
			weights := authorized.Group("/weights")
			{
				weights.POST("/", weightHandler.Create)
				weights.GET("/", weightHandler.GetList)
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
				foods.POST("/recognize", foodRecognitionHandler.RecognizeFood)
			}
		}
	}

	// Swagger API文档
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	return r
}

// placeholder 占位处理函数，后续版本替换
func placeholder(name string) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"message": name + " - 待实现"})
	}
}
