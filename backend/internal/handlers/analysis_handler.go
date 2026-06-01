package handlers

import (
	"net/http"

	"nutrition-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type AnalysisHandler struct {
	svc *services.AnalysisService
}

func NewAnalysisHandler() *AnalysisHandler {
	return &AnalysisHandler{svc: &services.AnalysisService{}}
}

// 获取每日营养汇总 GET /api/analysis/daily?date=
func (h *AnalysisHandler) GetDailySummary(c *gin.Context) {
	userID := c.GetString("user_id")
	date := c.Query("date")
	summary, err := h.svc.GetDailySummary(userID, date)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": true, "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": summary})
}

// 获取三餐供能分布 GET /api/analysis/meal-energy?date=
func (h *AnalysisHandler) GetMealEnergy(c *gin.Context) {
	userID := c.GetString("user_id")
	date := c.Query("date")
	data, err := h.svc.GetMealEnergyDistribution(userID, date)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": true, "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// 获取宏量营养素比 GET /api/analysis/macro-ratio?date=
func (h *AnalysisHandler) GetMacroRatio(c *gin.Context) {
	userID := c.GetString("user_id")
	date := c.Query("date")
	data, err := h.svc.GetMacroRatio(userID, date)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": true, "data": nil})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// 获取历史趋势 GET /api/analysis/trend?start=&end=
func (h *AnalysisHandler) GetHistoryTrend(c *gin.Context) {
	userID := c.GetString("user_id")
	start := c.Query("start")
	end := c.Query("end")
	data, err := h.svc.GetHistoryTrend(userID, start, end)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": true, "data": []interface{}{}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}
