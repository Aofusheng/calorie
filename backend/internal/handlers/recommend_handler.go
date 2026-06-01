package handlers

import (
	"net/http"

	"nutrition-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type RecommendHandler struct {
	svc *services.RecommendService
}

func NewRecommendHandler() *RecommendHandler {
	return &RecommendHandler{svc: &services.RecommendService{}}
}

// 生成明日食谱 POST /api/recommend/generate-daily
func (h *RecommendHandler) GenerateDailyPlan(c *gin.Context) {
	userID := c.GetString("user_id")
	plan, err := h.svc.GenerateDailyPlan(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	if plan == nil {
		c.JSON(http.StatusOK, gin.H{"success": true, "data": nil, "message": "食物库数据不足，请先导入基础食物数据"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": plan})
}

// 分析食物替换 POST /api/recommend/food-swaps?date=
func (h *RecommendHandler) GenerateFoodSwaps(c *gin.Context) {
	userID := c.GetString("user_id")
	date := c.Query("date")
	swaps, err := h.svc.GenerateFoodSwaps(userID, date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": swaps})
}

// 生成采购清单 POST /api/recommend/shopping-list
func (h *RecommendHandler) GenerateShoppingList(c *gin.Context) {
	userID := c.GetString("user_id")
	list, err := h.svc.GenerateShoppingList(userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": list})
}

// 检查健康预警 POST /api/recommend/check-alerts?date=
func (h *RecommendHandler) CheckAlerts(c *gin.Context) {
	userID := c.GetString("user_id")
	date := c.Query("date")
	alerts, err := h.svc.CheckAndGenerateAlerts(userID, date)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": alerts})
}

// 获取预警列表 GET /api/recommend/alerts?date=
func (h *RecommendHandler) GetAlerts(c *gin.Context) {
	userID := c.GetString("user_id")
	date := c.Query("date")
	alerts, err := h.svc.GetAlerts(userID, date)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": true, "data": []interface{}{}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": alerts})
}

// 标记预警已读 PUT /api/recommend/alerts/:id/read
func (h *RecommendHandler) MarkAlertRead(c *gin.Context) {
	alertID := c.Param("id")
	if err := h.svc.MarkAlertRead(alertID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "已标记为已读"})
}

// 获取历史推荐列表 GET /api/recommend/list
func (h *RecommendHandler) GetRecommendations(c *gin.Context) {
	userID := c.GetString("user_id")
	recs, err := h.svc.GetRecommendations(userID, 10)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": true, "data": []interface{}{}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": recs})
}
