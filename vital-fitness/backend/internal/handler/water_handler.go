package handler

import (
	"net/http"
	"strconv"

	"vital-fitness/backend/internal/model"
	"vital-fitness/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type WaterHandler struct {
	waterService *service.WaterService
}

func NewWaterHandler() *WaterHandler {
	return &WaterHandler{waterService: service.NewWaterService()}
}

func (h *WaterHandler) GetDaily(c *gin.Context) {
	userID := c.GetUint("user_id")
	date := c.Query("date")
	resp, err := h.waterService.GetDaily(userID, date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": resp})
}

func (h *WaterHandler) Add(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req model.AddWaterRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "请输入有效的饮水量(ml)"})
		return
	}
	resp, err := h.waterService.Add(userID, &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "打卡成功", "data": resp})
}

func (h *WaterHandler) Delete(c *gin.Context) {
	userID := c.GetUint("user_id")
	id, _ := strconv.ParseUint(c.Param("id"), 10, 32)
	if err := h.waterService.Delete(uint(id), userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "撤销失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "已撤销"})
}
