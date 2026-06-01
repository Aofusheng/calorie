package services

import (
	"math"

	"nutrition-backend/internal/config"
	"nutrition-backend/internal/models"

	"github.com/google/uuid"
)

type DietService struct{}

// SearchFoods 搜索食物库（返回所有已分类的食物，按名称排序）
func (s *DietService) SearchFoods(search string) ([]models.FoodItem, error) {
	var items []models.FoodItem
	query := config.DB.Model(&models.FoodItem{}).Where("category_id IS NOT NULL")
	if search != "" {
		query = query.Where("name LIKE ?", "%"+search+"%")
	}
	err := query.Order("name ASC").Find(&items).Error
	return items, err
}

func (s *DietService) CreateRecord(userID string, input map[string]interface{}) (*models.DietRecord, error) {
	recordID := uuid.New().String()
	record := models.DietRecord{
		ID:          recordID,
		UserID:      userID,
		RecordDate:  input["record_date"].(string),
		MealType:    input["meal_type"].(string),
		RecordTime:  getStringField(input, "record_time"),
		InputMethod: getStringField(input, "input_method"),
		SourceImage: getStringField(input, "source_image"),
		VoiceText:   getStringField(input, "voice_text"),
		Notes:       getStringField(input, "notes"),
	}

	tx := config.DB.Begin()

	if err := tx.Create(&record).Error; err != nil {
		tx.Rollback()
		return nil, err
	}

	itemsInput, ok := input["items"].([]interface{})
	if ok {
		for _, itemInput := range itemsInput {
			item, ok := itemInput.(map[string]interface{})
			if !ok {
				continue
			}

			foodItemID := item["food_item_id"].(string)
			quantity := getFloatField(item, "quantity")
			servingWeight := getFloatField(item, "serving_weight")

			var foodItem models.FoodItem
			nutrition := map[string]float64{}
			if err := config.DB.Where("id = ?", foodItemID).First(&foodItem).Error; err == nil {
				ratio := 1.0
				if servingWeight > 0 && foodItem.ServingSize > 0 {
					ratio = servingWeight / foodItem.ServingSize
				}
				nutrition["calories_kcal"] = foodItem.CaloriesKcal * ratio
				nutrition["protein_g"] = foodItem.ProteinG * ratio
				nutrition["fat_g"] = foodItem.FatG * ratio
				nutrition["carbs_g"] = foodItem.CarbsG * ratio
				nutrition["fiber_g"] = foodItem.FiberG * ratio
				nutrition["sugar_g"] = foodItem.SugarG * ratio
				nutrition["sodium_mg"] = foodItem.SodiumMg * ratio
			}

			recordItem := models.DietRecordItem{
				ID:            uuid.New().String(),
				RecordID:      recordID,
				FoodItemID:    foodItemID,
				FoodName:      item["food_name"].(string),
				Quantity:      quantity,
				Unit:          getStringField(item, "unit"),
				ServingWeight: servingWeight,
				CaloriesKcal:  nutrition["calories_kcal"],
				ProteinG:      nutrition["protein_g"],
				FatG:          nutrition["fat_g"],
				CarbsG:        nutrition["carbs_g"],
				FiberG:        nutrition["fiber_g"],
				SugarG:        nutrition["sugar_g"],
				SodiumMg:      nutrition["sodium_mg"],
				Confidence:    getFloatField(item, "confidence"),
			}

			if err := tx.Create(&recordItem).Error; err != nil {
				tx.Rollback()
				return nil, err
			}
		}
	}

	tx.Commit()

	s.UpdateDailySummary(userID, record.RecordDate)

	config.DB.Preload("Items").Where("id = ?", recordID).First(&record)
	return &record, nil
}

func (s *DietService) GetRecordsByDate(userID, date string) ([]models.DietRecord, error) {
	var records []models.DietRecord
	err := config.DB.Preload("Items").
		Where("user_id = ? AND record_date = ?", userID, date).
		Order("record_time ASC").
		Find(&records).Error
	return records, err
}

func (s *DietService) GetRecordsByRange(userID, startDate, endDate string) ([]models.DietRecord, error) {
	var records []models.DietRecord
	err := config.DB.Preload("Items").
		Where("user_id = ? AND record_date BETWEEN ? AND ?", userID, startDate, endDate).
		Order("record_date DESC, record_time ASC").
		Find(&records).Error
	return records, err
}

func (s *DietService) DeleteRecord(userID, recordID string) error {
	var record models.DietRecord
	if err := config.DB.Where("id = ? AND user_id = ?", recordID, userID).First(&record).Error; err != nil {
		return err
	}
	recordDate := record.RecordDate
	config.DB.Where("record_id = ?", recordID).Delete(&models.DietRecordItem{})
	config.DB.Delete(&record)
	s.UpdateDailySummary(userID, recordDate)
	return nil
}

func (s *DietService) UpdateDailySummary(userID, date string) {
	var records []models.DietRecord
	config.DB.Where("user_id = ? AND record_date = ?", userID, date).
		Preload("Items").
		Find(&records)

	summary := models.DailyNutritionSummary{
		TotalCalories: 0,
		TotalProtein:  0,
		TotalFat:      0,
		TotalCarbs:    0,
		TotalFiber:    0,
		TotalSugar:    0,
		TotalSodium:   0,
	}
	mealCount := 0
	for _, record := range records {
		mealCount++
		for _, item := range record.Items {
			summary.TotalCalories += item.CaloriesKcal
			summary.TotalProtein += item.ProteinG
			summary.TotalFat += item.FatG
			summary.TotalCarbs += item.CarbsG
			summary.TotalFiber += item.FiberG
			summary.TotalSugar += item.SugarG
			summary.TotalSodium += item.SodiumMg
		}
	}

	// 从用户目标获取每日基准
	goalCalories := 2000.0
	var goal models.DietGoal
	if err := config.DB.Where("user_id = ?", userID).First(&goal).Error; err == nil {
		if goal.DailyCalories > 0 {
			goalCalories = float64(goal.DailyCalories)
		}
	}

	totalCal := summary.TotalCalories

	// 从用户目标读取热量和宏量营养素比例设定
	targetCal := goalCalories
	targetProteinRatio := 25.0
	targetFatRatio := 25.0
	targetCarbsRatio := 50.0
	if goal.ProteinRatio > 0 { targetProteinRatio = goal.ProteinRatio }
	if goal.FatRatio > 0 { targetFatRatio = goal.FatRatio }
	if goal.CarbsRatio > 0 { targetCarbsRatio = goal.CarbsRatio }

	// ======= 1. 热量达标度 (40分) =======
	// 偏差30%扣一半分，偏差60%以上全扣
	calorieScore := 0.0
	if totalCal > 0 && targetCal > 0 {
		ratio := totalCal / targetCal
		deviation := math.Abs(ratio - 1)
		if deviation >= 0.6 {
			calorieScore = 0
		} else {
			calorieScore = 40 * (1 - deviation/0.6)
		}
	}

	// ======= 2. 三餐供能分布 (20分) =======
	// 按3:4:3比例：早30% 午40% 晚30%
	mealScore := 0.0
	mealTargetRatios := map[string]float64{
		"breakfast": 30,
		"lunch":     40,
		"dinner":    30,
	}
	mealActualCals := map[string]float64{}
	for _, record := range records {
		if record.MealType == "snack" { continue }
		for _, item := range record.Items {
			mealActualCals[record.MealType] += item.CaloriesKcal
		}
	}

	recordedMeals := len(mealActualCals)
	if recordedMeals < 3 {
		mealScore = 0 // 三餐不全直接扣光20分，不挪到热量
	} else if totalCal > 0 {
		for mt, target := range mealTargetRatios {
			actualPct := mealActualCals[mt] / totalCal * 100
			deviation := math.Abs(actualPct - target)
			if deviation >= 15 {
				// 偏差≥15个百分点不得分
			} else {
				mealScore += (20.0 / 3) * (1 - deviation/15)
			}
		}
	}

	// ======= 3. 宏量营养素供能比 (40分，各13.3分) =======
	actualProteinRatio := 0.0
	actualFatRatio := 0.0
	actualCarbsRatio := 0.0
	if totalCal > 0 {
		actualProteinRatio = summary.TotalProtein * 4 / totalCal * 100
		actualFatRatio = summary.TotalFat * 9 / totalCal * 100
		actualCarbsRatio = summary.TotalCarbs * 4 / totalCal * 100
	}

	macroScore := 0.0
	macroMax := 40.0 / 3
	for _, item := range []struct {
		actual  float64
		target  float64
	}{
		{actualProteinRatio, targetProteinRatio},
		{actualFatRatio, targetFatRatio},
		{actualCarbsRatio, targetCarbsRatio},
	} {
		deviation := math.Abs(item.actual - item.target)
		if deviation >= 15 {
			// 偏差≥15个百分点，不得分
		} else {
			macroScore += macroMax * (1 - deviation/15)
		}
	}
	if totalCal == 0 {
		macroScore = 0
	}

	dietScore := int(math.Min(100, math.Round(calorieScore+mealScore+macroScore)))

	comment := "饮食均衡，继续保持！"
	if dietScore < 80 {
		comment = "基本合理，可适当调整"
	}
	if dietScore < 60 {
		comment = "需要改善饮食结构"
	}

	summary.ID = uuid.New().String()
	summary.UserID = userID
	summary.RecordDate = date
	summary.DietScore = dietScore
	summary.ScoreComment = comment

	var existing models.DailyNutritionSummary
	result := config.DB.Where("user_id = ? AND record_date = ?", userID, date).First(&existing)
	if result.Error == nil {
		config.DB.Model(&existing).Updates(map[string]interface{}{
			"total_calories": summary.TotalCalories,
			"total_protein":  summary.TotalProtein,
			"total_fat":      summary.TotalFat,
			"total_carbs":    summary.TotalCarbs,
			"total_fiber":    summary.TotalFiber,
			"total_sugar":    summary.TotalSugar,
			"total_sodium":   summary.TotalSodium,
			"diet_score":     summary.DietScore,
			"score_comment":  summary.ScoreComment,
		})
	} else {
		config.DB.Create(&summary)
	}
}

func getStringField(m map[string]interface{}, key string) string {
	if v, ok := m[key].(string); ok {
		return v
	}
	return ""
}

func getFloatField(m map[string]interface{}, key string) float64 {
	if v, ok := m[key].(float64); ok {
		return v
	}
	return 0
}
