package services

import (
	"nutrition-backend/internal/config"
	"nutrition-backend/internal/models"
)

type AnalysisService struct{}

func (s *AnalysisService) GetDailySummary(userID, date string) (*models.DailyNutritionSummary, error) {
	// 先重新计算评分（确保使用最新逻辑）
	dietSvc := &DietService{}
	dietSvc.UpdateDailySummary(userID, date)

	var summary models.DailyNutritionSummary
	err := config.DB.Where("user_id = ? AND record_date = ?", userID, date).First(&summary).Error
	return &summary, err
}

func (s *AnalysisService) GetMealEnergyDistribution(userID, date string) (map[string]interface{}, error) {
	var records []models.DietRecord
	config.DB.Where("user_id = ? AND record_date = ?", userID, date).
		Preload("Items").
		Find(&records)

	mealCalories := map[string]float64{
		"breakfast": 0,
		"lunch":     0,
		"dinner":    0,
	}

	totalCalories := 0.0
	for _, record := range records {
		for _, item := range record.Items {
			mealCalories[record.MealType] += item.CaloriesKcal
			totalCalories += item.CaloriesKcal
		}
	}

	mealTypes := []string{"breakfast", "lunch", "dinner"}
	type MealDist struct {
		MealType string  `json:"meal_type"`
		Calories float64 `json:"calories"`
		Ratio    float64 `json:"ratio"`
	}
	var distributions []MealDist
	for _, mt := range mealTypes {
		ratio := 0.0
		if totalCalories > 0 {
			ratio = mathRound(mealCalories[mt]/totalCalories*100, 0)
		}
		distributions = append(distributions, MealDist{
			MealType: mt,
			Calories: mathRound(mealCalories[mt], 0),
			Ratio:    ratio,
		})
	}

	recommended := map[string]float64{
		"breakfast": 30,
		"lunch":     40,
		"dinner":    30,
	}

	return map[string]interface{}{
		"total_calories":    mathRound(totalCalories, 0),
		"meal_distributions": distributions,
		"recommended_ratios": recommended,
	}, nil
}

func (s *AnalysisService) GetMacroRatio(userID, date string) (map[string]interface{}, error) {
	summary, err := s.GetDailySummary(userID, date)
	if err != nil {
		return nil, err
	}

	proteinCal := summary.TotalProtein * 4
	fatCal := summary.TotalFat * 9
	carbsCal := summary.TotalCarbs * 4
	total := proteinCal + fatCal + carbsCal

	proteinRatio := 0.0
	fatRatio := 0.0
	carbsRatio := 0.0
	if total > 0 {
		proteinRatio = mathRound(proteinCal/total*100, 0)
		fatRatio = mathRound(fatCal/total*100, 0)
		carbsRatio = mathRound(carbsCal/total*100, 0)
	}

	return map[string]interface{}{
		"protein_ratio": proteinRatio,
		"fat_ratio":     fatRatio,
		"carbs_ratio":   carbsRatio,
		"recommended": map[string]float64{
			"protein": 25,
			"fat":     25,
			"carbs":   50,
		},
	}, nil
}

func (s *AnalysisService) GetHistoryTrend(userID, startDate, endDate string) ([]models.DailyNutritionSummary, error) {
	var summaries []models.DailyNutritionSummary
	err := config.DB.Where("user_id = ? AND record_date BETWEEN ? AND ?", userID, startDate, endDate).
		Order("record_date ASC").
		Find(&summaries).Error
	return summaries, err
}

func mathRound(val float64, precision float64) float64 {
	pow := 1.0
	for i := 0.0; i < precision; i++ {
		pow *= 10
	}
	return float64(int64(val*pow+0.5)) / pow
}
