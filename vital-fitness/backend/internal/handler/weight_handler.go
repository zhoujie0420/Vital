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

type WeightHandler struct{ weightService *service.WeightService }

func NewWeightHandler() *WeightHandler {
	return &WeightHandler{weightService: service.NewWeightService()}
}

func (h *WeightHandler) Create(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req model.CreateWeightRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}
	r, err := h.weightService.Create(userID, &req)
	if err != nil {
		status := http.StatusBadRequest
		code := 400
		if err.Error() == "创建体重记录失败" {
			status = http.StatusInternalServerError
			code = 500
		}
		c.JSON(status, gin.H{"code": code, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "创建成功", "data": r})
}

func (h *WeightHandler) GetList(c *gin.Context) {
	userID := c.GetUint("user_id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	records, total, err := h.weightService.GetList(userID, page, pageSize)
	if err != nil {
		if l := utils.GetLogger(); l != nil {
			l.Error("GetWeightList failed", zap.Uint("user_id", userID), zap.Error(err))
		}
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "查询失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": records, "total": total})
}

func (h *WeightHandler) Update(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	var req model.UpdateWeightRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误: " + err.Error()})
		return
	}
	r, err := h.weightService.Update(uint(id), userID, &req)
	if err != nil {
		status := http.StatusBadRequest
		code := 400
		if err.Error() == "更新体重记录失败" {
			status = http.StatusInternalServerError
			code = 500
		}
		c.JSON(status, gin.H{"code": code, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功", "data": r})
}

func (h *WeightHandler) Delete(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.weightService.Delete(uint(id), userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "删除失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "删除成功"})
}
