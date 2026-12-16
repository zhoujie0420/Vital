package handler

import (
	"net/http"
	"strconv"

	"vital-fitness/backend/internal/model"
	"vital-fitness/backend/internal/service"
	"vital-fitness/backend/internal/utils"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"
)

type WorkoutHandler struct {
	workoutService *service.WorkoutService
}

func NewWorkoutHandler() *WorkoutHandler {
	return &WorkoutHandler{workoutService: service.NewWorkoutService()}
}

func (h *WorkoutHandler) CreateWorkout(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req model.CreateWorkoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}
	workout, err := h.workoutService.CreateWorkout(userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "创建成功", "data": workout})
}

func (h *WorkoutHandler) CreateWorkoutSession(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req model.CreateWorkoutSessionRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}
	summary, err := h.workoutService.CreateWorkoutSession(userID, &req)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "训练已完成并保存", "data": summary})
}

func (h *WorkoutHandler) GetWorkouts(c *gin.Context) {
	userID := c.GetUint("user_id")
	category := c.Query("category")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))

	workouts, total, err := h.workoutService.GetWorkouts(userID, category, page, pageSize)
	if err != nil {
		if l := utils.GetLogger(); l != nil {
			l.Error("GetWorkouts failed", zap.Uint("user_id", userID), zap.String("category", category), zap.Error(err))
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": workouts, "total": total})
}

func (h *WorkoutHandler) GetWorkout(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	workout, err := h.workoutService.GetWorkout(uint(id), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": "记录不存在"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": workout})
}

func (h *WorkoutHandler) GetExerciseHistory(c *gin.Context) {
	userID := c.GetUint("user_id")
	exerciseID, err := strconv.ParseUint(c.Query("exercise_id"), 10, 32)
	if err != nil || exerciseID == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请提供有效的 exercise_id"})
		return
	}
	history, err := h.workoutService.GetExerciseHistory(userID, uint(exerciseID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": history})
}

func (h *WorkoutHandler) UpdateWorkout(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req model.UpdateWorkoutRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	workout, err := h.workoutService.UpdateWorkout(uint(id), userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功", "data": workout})
}

func (h *WorkoutHandler) DeleteWorkout(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.workoutService.DeleteWorkout(uint(id), userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "删除失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "删除成功"})
}

func (h *WorkoutHandler) GetExercises(c *gin.Context) {
	userID := c.GetUint("user_id")
	category := c.Query("category")
	exercises, err := h.workoutService.GetExercises(userID, category)
	if err != nil {
		if l := utils.GetLogger(); l != nil {
			l.Error("GetExercises failed", zap.Uint("user_id", userID), zap.String("category", category), zap.Error(err))
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": exercises})
}

func (h *WorkoutHandler) CreateExercise(c *gin.Context) {
	userID := c.GetUint("user_id")
	var exercise model.Exercise
	if err := c.ShouldBindJSON(&exercise); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	if err := h.workoutService.CreateExercise(userID, &exercise); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "创建成功", "data": exercise})
}

func (h *WorkoutHandler) DeleteExercise(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil || id == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "无效的动作 ID"})
		return
	}
	if err := h.workoutService.DeleteExercise(uint(id), userID); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "删除成功"})
}
