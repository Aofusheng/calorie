package services

import (
	"fmt"
	"strconv"
	"strings"

	"nutrition-backend/internal/config"
	"nutrition-backend/internal/models"

	"github.com/google/uuid"
)

type AdminService struct{}

func (s *AdminService) GetFoodItems(page, pageSize int, search string, categoryID int, categoryIDsStr string) (map[string]interface{}, error) {
	var items []models.FoodItem
	var total int64

	query := config.DB.Model(&models.FoodItem{}).Preload("Category")
	if search != "" {
		query = query.Where("name LIKE ?", "%"+search+"%")
	}
	if categoryID > 0 {
		query = query.Where("category_id = ?", categoryID)
	}
	if categoryIDsStr != "" {
		ids := strings.Split(categoryIDsStr, ",")
		var intIDs []int
		for _, idStr := range ids {
			id, err := strconv.Atoi(strings.TrimSpace(idStr))
			if err == nil && id > 0 {
				intIDs = append(intIDs, id)
			}
		}
		if len(intIDs) > 0 {
			query = query.Where("category_id IN ?", intIDs)
		}
	}
	query.Count(&total)

	err := query.Offset((page - 1) * pageSize).Limit(pageSize).Order("name ASC").Find(&items).Error
	if err != nil {
		return nil, err
	}
	return map[string]interface{}{
		"items":     items,
		"total":     total,
		"page":      page,
		"page_size": pageSize,
	}, nil
}

func (s *AdminService) CreateFoodItem(input map[string]interface{}) (*models.FoodItem, error) {
	input["id"] = generateUUID()
	err := config.DB.Model(&models.FoodItem{}).Create(input).Error
	if err != nil {
		return nil, err
	}
	var item models.FoodItem
	config.DB.Preload("Category").Where("id = ?", input["id"]).First(&item)
	return &item, nil
}

func (s *AdminService) UpdateFoodItem(id string, input map[string]interface{}) error {
	return config.DB.Model(&models.FoodItem{}).Where("id = ?", id).Updates(input).Error
}

func (s *AdminService) DeleteFoodItem(id string) error {
	return config.DB.Where("id = ?", id).Delete(&models.FoodItem{}).Error
}



// ========== 分类管理 ==========

func (s *AdminService) GetCategories() ([]models.FoodCategory, error) {
	var categories []models.FoodCategory
	err := config.DB.Where("parent_id IS NULL").Order("sort_order ASC").Find(&categories).Error
	if err != nil {
		return nil, err
	}
	// 加载子分类
	for i := range categories {
		config.DB.Where("parent_id = ?", categories[i].ID).Order("sort_order ASC").Find(&categories[i].Children)
	}
	return categories, nil
}

func (s *AdminService) GetAllCategoriesFlat() ([]models.FoodCategory, error) {
	var categories []models.FoodCategory
	err := config.DB.Order("sort_order ASC, name ASC").Find(&categories).Error
	return categories, err
}

func (s *AdminService) CreateCategory(input map[string]interface{}) (*models.FoodCategory, error) {
	err := config.DB.Model(&models.FoodCategory{}).Create(input).Error
	if err != nil {
		return nil, err
	}
	var cat models.FoodCategory
	config.DB.Where("name = ?", input["name"]).First(&cat)
	return &cat, nil
}

func (s *AdminService) UpdateCategory(id int, input map[string]interface{}) error {
	return config.DB.Model(&models.FoodCategory{}).Where("id = ?", id).Updates(input).Error
}

func (s *AdminService) DeleteCategory(id int) error {
	// 先检查是否有子分类
	var childCount int64
	config.DB.Model(&models.FoodCategory{}).Where("parent_id = ?", id).Count(&childCount)
	if childCount > 0 {
		return fmt.Errorf("该分类下有子分类，请先删除子分类")
	}
	// 检查是否有食物使用了该分类
	var foodCount int64
	config.DB.Model(&models.FoodItem{}).Where("category_id = ?", id).Count(&foodCount)
	if foodCount > 0 {
		return fmt.Errorf("有 %d 种食物使用该分类，请先修改食物的分类", foodCount)
	}
	return config.DB.Where("id = ?", id).Delete(&models.FoodCategory{}).Error
}

// ========== 数据统计 ==========

func (s *AdminService) GetStats() (map[string]interface{}, error) {
	var userCount int64
	var foodCount int64
	var catCount int64

	config.DB.Model(&models.User{}).Count(&userCount)
	config.DB.Model(&models.FoodItem{}).Count(&foodCount)
	config.DB.Model(&models.FoodCategory{}).Count(&catCount)

	return map[string]interface{}{
		"user_count":     userCount,
		"food_count":     foodCount,
		"category_count": catCount,
	}, nil
}

func generateUUID() string {
	return uuid.New().String()
}
