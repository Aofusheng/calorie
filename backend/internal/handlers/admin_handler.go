package handlers

import (
	"net/http"
	"strconv"

	"nutrition-backend/internal/services"

	"github.com/gin-gonic/gin"
)

type AdminHandler struct {
	svc *services.AdminService
}

func NewAdminHandler() *AdminHandler {
	return &AdminHandler{svc: &services.AdminService{}}
}

// 获取食物列表 GET /api/admin/foods?page=&search=&category_id=
func (h *AdminHandler) GetFoodItems(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("page_size", "20"))
	search := c.Query("search")
	categoryID, _ := strconv.Atoi(c.Query("category_id"))
	categoryIDsStr := c.Query("category_ids")

	data, err := h.svc.GetFoodItems(page, pageSize, search, categoryID, categoryIDsStr)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

// 添加食物 POST /api/admin/foods
func (h *AdminHandler) CreateFoodItem(c *gin.Context) {
	var input map[string]interface{}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "参数错误"})
		return
	}
	item, err := h.svc.CreateFoodItem(input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": item})
}

// 编辑食物 PUT /api/admin/foods/:id
func (h *AdminHandler) UpdateFoodItem(c *gin.Context) {
	id := c.Param("id")
	var input map[string]interface{}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "参数错误"})
		return
	}
	if err := h.svc.UpdateFoodItem(id, input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "更新成功"})
}

// 删除食物 DELETE /api/admin/foods/:id
func (h *AdminHandler) DeleteFoodItem(c *gin.Context) {
	id := c.Param("id")
	if err := h.svc.DeleteFoodItem(id); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "删除成功"})
}

// ========== 分类管理 ==========

// 获取分类树 GET /api/admin/categories
func (h *AdminHandler) GetCategories(c *gin.Context) {
	categories, err := h.svc.GetCategories()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": categories})
}

// 获取分类扁平列表 GET /api/admin/categories/flat
func (h *AdminHandler) GetAllCategories(c *gin.Context) {
	categories, err := h.svc.GetAllCategoriesFlat()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": categories})
}

// 添加分类 POST /api/admin/categories
func (h *AdminHandler) CreateCategory(c *gin.Context) {
	var input map[string]interface{}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "参数错误"})
		return
	}
	cat, err := h.svc.CreateCategory(input)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": cat})
}

// 编辑分类 PUT /api/admin/categories/:id
func (h *AdminHandler) UpdateCategory(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "ID格式错误"})
		return
	}
	var input map[string]interface{}
	if err := c.ShouldBindJSON(&input); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "参数错误"})
		return
	}
	if err := h.svc.UpdateCategory(id, input); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "更新成功"})
}

// 删除分类 DELETE /api/admin/categories/:id
// 获取数据统计 GET /api/admin/stats
func (h *AdminHandler) GetStats(c *gin.Context) {
	data, err := h.svc.GetStats()
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "data": data})
}

func (h *AdminHandler) DeleteCategory(c *gin.Context) {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": "ID格式错误"})
		return
	}
	if err := h.svc.DeleteCategory(id); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"success": false, "error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"success": true, "message": "删除成功"})
}


