package handlers

import (
	"net/http"

	"nutrition-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type DietHandler struct {
	svc *services.DietService
}

func NewDietHandler() *DietHandler {
	return &DietHandler{svc: &services.DietService{}}
}

// 创建饮食记录 POST /api/diet/records
func (h *DietHandler) CreateRecord(c *gin.Context) {
	userID := c.GetString("user_id")
	var input map[string]interface{}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "参数错误"})
		return
	}
	record, err := h.svc.CreateRecord(userID, input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": record})
}

// 查询某日记录 GET /api/diet/records?date=
func (h *DietHandler) GetRecordsByDate(c *gin.Context) {
	userID := c.GetString("user_id")
	date := c.Query("date")
	if date == "" {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "日期参数不能为空"})
		return
	}
	records, err := h.svc.GetRecordsByDate(userID, date)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": true, "data": []interface{}{}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": records})
}

// 查询日期范围记录 GET /api/diet/records/range
func (h *DietHandler) GetRecordsByRange(c *gin.Context) {
	userID := c.GetString("user_id")
	start := c.Query("start")
	end := c.Query("end")
	records, err := h.svc.GetRecordsByRange(userID, start, end)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": true, "data": []interface{}{}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": records})
}

// 删除饮食记录 DELETE /api/diet/records/:id
func (h *DietHandler) DeleteRecord(c *gin.Context) {
	userID := c.GetString("user_id")
	recordID := c.Param("id")
	if err := h.svc.DeleteRecord(userID, recordID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "删除成功"})
}

// 搜索食物库 GET /api/diet/foods?search=
func (h *DietHandler) GetFoodItems(c *gin.Context) {
	search := c.Query("search")
	items, err := h.svc.SearchFoods(search)
	if err != nil {
		c.JSON(http.StatusOK, gin.H{"success": true, "data": []interface{}{}})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": items})
}
