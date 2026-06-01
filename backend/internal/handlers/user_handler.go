package handlers

import (
	"log"
	"net/http"

	"nutrition-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
	svc *services.UserService
}

func NewUserHandler() *UserHandler {
	return &UserHandler{svc: &services.UserService{}}
}

// 获取健康档案 GET /api/user/profile
func (h *UserHandler) GetProfile(c *gin.Context) {
	userID := c.GetString("user_id")
	log.Printf("[User] GetProfile userID=%s", userID)
	profile, err := h.svc.GetProfile(userID)
	if err != nil {
		log.Printf("[User] GetProfile 未找到: userID=%s, err=%v", userID, err)
		c.JSON(http.StatusOK, gin.H{"success": true, "data": nil})
		return
	}
	// 确保出生日期只返回年月日
	if len(profile.BirthDate) > 10 {
		profile.BirthDate = profile.BirthDate[:10]
	}
	log.Printf("[User] GetProfile 成功: userID=%s, height=%.1f", userID, profile.HeightCm)
	c.JSON(http.StatusOK, gin.H{"success": true, "data": profile})
}

// 保存健康档案 PUT /api/user/profile
func (h *UserHandler) SaveProfile(c *gin.Context) {
	userID := c.GetString("user_id")
	var input map[string]interface{}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "参数错误"})
		return
	}
	log.Printf("[User] SaveProfile userID=%s, input=%v", userID, input)
	profile, err := h.svc.SaveProfile(userID, input)
	if err != nil {
		log.Printf("[User] SaveProfile 失败: userID=%s, err=%v", userID, err)
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	// 确保出生日期只返回年月日
	if len(profile.BirthDate) > 10 {
		profile.BirthDate = profile.BirthDate[:10]
	}
	log.Printf("[User] SaveProfile 成功: userID=%s, height=%.1f", userID, profile.HeightCm)
	c.JSON(http.StatusOK, gin.H{"success": true, "data": profile})
}

// 获取饮食目标 GET /api/user/goal
func (h *UserHandler) GetGoal(c *gin.Context) {
	userID := c.GetString("user_id")
	goal, err := h.svc.GetGoal(userID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": true, "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": goal})
}

// 保存饮食目标 PUT /api/user/goal
func (h *UserHandler) SaveGoal(c *gin.Context) {
	userID := c.GetString("user_id")
	var input map[string]interface{}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "参数错误"})
		return
	}
	goal, err := h.svc.SaveGoal(userID, input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": goal})
}

// 获取健康标签列表 GET /api/user/health-tags
func (h *UserHandler) GetHealthTags(c *gin.Context) {
	userID := c.GetString("user_id")
	tags, err := h.svc.GetHealthTags(userID)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": true, "data": []interface{}{}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": tags})
}

// 添加健康标签 POST /api/user/health-tags
func (h *UserHandler) AddHealthTag(c *gin.Context) {
	userID := c.GetString("user_id")
	var input map[string]interface{}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "参数错误"})
		return
	}
	tag, err := h.svc.AddHealthTag(userID, input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": tag})
}

// 删除健康标签 DELETE /api/user/health-tags/:id
func (h *UserHandler) RemoveHealthTag(c *gin.Context) {
	userID := c.GetString("user_id")
	tagID := c.Param("id")
	if err := h.svc.RemoveHealthTag(userID, tagID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "删除成功"})
}
