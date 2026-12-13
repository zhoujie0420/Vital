package handler

import (
	"errors"
	"net/http"

	"vital-fitness/backend/internal/model"
	"vital-fitness/backend/internal/service"

	"github.com/gin-gonic/gin"
)

type DietPlanHandler struct {
	service *service.DietPlanService
}

func NewDietPlanHandler() *DietPlanHandler {
	return &DietPlanHandler{service: service.NewDietPlanService()}
}

func (h *DietPlanHandler) List(c *gin.Context) {
	userID := c.GetUint("user_id")
	plans, err := h.service.List(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "data": plans})
}

func (h *DietPlanHandler) Create(c *gin.Context) {
	userID := c.GetUint("user_id")
	var req model.UpsertDietPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	plan, err := h.service.Upsert(userID, &req)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrInvalidDietPlanType) || errors.Is(err, service.ErrInvalidDietPlanMacros) {
			status = http.StatusBadRequest
		}
		c.JSON(status, gin.H{"code": status, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "保存成功", "data": plan})
}

func (h *DietPlanHandler) Update(c *gin.Context) {
	userID := c.GetUint("user_id")
	clientID := c.Param("id")
	var req model.UpsertDietPlanRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": "参数错误"})
		return
	}
	plan, err := h.service.Update(userID, clientID, &req)
	if err != nil {
		switch {
		case errors.Is(err, service.ErrDietPlanNotFound):
			c.JSON(http.StatusNotFound, gin.H{"code": 404, "message": err.Error()})
		case errors.Is(err, service.ErrInvalidDietPlanType), errors.Is(err, service.ErrInvalidDietPlanMacros):
			c.JSON(http.StatusBadRequest, gin.H{"code": 400, "message": err.Error()})
		default:
			c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": err.Error()})
		}
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "更新成功", "data": plan})
}

func (h *DietPlanHandler) Delete(c *gin.Context) {
	userID := c.GetUint("user_id")
	clientID := c.Param("id")
	if err := h.service.Delete(userID, clientID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"code": 500, "message": "删除失败"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "删除成功"})
}

func (h *DietPlanHandler) Activate(c *gin.Context) {
	userID := c.GetUint("user_id")
	clientID := c.Param("id")
	plan, err := h.service.SetActive(userID, clientID, true)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrDietPlanNotFound) {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"code": status, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "已启用", "data": plan})
}

func (h *DietPlanHandler) Deactivate(c *gin.Context) {
	userID := c.GetUint("user_id")
	clientID := c.Param("id")
	plan, err := h.service.SetActive(userID, clientID, false)
	if err != nil {
		status := http.StatusInternalServerError
		if errors.Is(err, service.ErrDietPlanNotFound) {
			status = http.StatusNotFound
		}
		c.JSON(status, gin.H{"code": status, "message": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"code": 200, "message": "已停用", "data": plan})
}
