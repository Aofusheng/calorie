package services

import (
	"math"
	"time"

	"nutrition-backend/internal/config"
	"nutrition-backend/internal/models"

	"github.com/google/uuid"
)

type UserService struct{}

// CalculateBMR 计算基础代谢率 (Mifflin-St Jeor)
func (s *UserService) CalculateBMR(gender string, weightKg, heightCm float64, age int) int {
	if gender == "male" {
		return int(math.Round(10*weightKg + 6.25*heightCm - 5*float64(age) + 5))
	}
	return int(math.Round(10*weightKg + 6.25*heightCm - 5*float64(age) - 161))
}

// CalculateBMI 计算BMI
func (s *UserService) CalculateBMI(weightKg, heightCm float64) float64 {
	heightM := heightCm / 100
	bmi := weightKg / (heightM * heightM)
	return math.Round(bmi*10) / 10
}

// GetProfile 获取健康档案
func (s *UserService) GetProfile(userID string) (*models.HealthProfile, error) {
	var profile models.HealthProfile
	err := config.DB.Where("user_id = ?", userID).First(&profile).Error
	if err != nil {
		return nil, err
	}
	return &profile, nil
}

// SaveProfile 保存健康档案
func (s *UserService) SaveProfile(userID string, input map[string]interface{}) (*models.HealthProfile, error) {
	// 检查是否已存在
	var existing models.HealthProfile
	result := config.DB.Where("user_id = ?", userID).First(&existing)
	exists := result.Error == nil

	// 计算BMR和BMI
	gender, _ := input["gender"].(string)
	weightKg, _ := input["weight_kg"].(float64)
	heightCm, _ := input["height_cm"].(float64)

	if gender != "" && weightKg > 0 && heightCm > 0 {
		birthDateStr, _ := input["birth_date"].(string)
		age := 30
		if birthDateStr != "" {
			if birthDate, err := time.Parse("2006-01-02", birthDateStr); err == nil {
				age = time.Now().Year() - birthDate.Year()
			}
		}
		input["bmr"] = float64(s.CalculateBMR(gender, weightKg, heightCm, age))
		input["bmi"] = s.CalculateBMI(weightKg, heightCm)
	}

	// 构造要写入的字段，排除空字符串，标准化日期格式
	dbInput := make(map[string]interface{})
	for k, v := range input {
		if str, isStr := v.(string); isStr {
			if str == "" {
				continue // 跳过空字符串
			}
			// 标准化日期：将各种 ISO 格式转为 YYYY-MM-DD
			if k == "birth_date" {
				formats := []string{
					"2006-01-02T15:04:05-07:00",
					"2006-01-02T15:04:05Z07:00",
					"2006-01-02T15:04:05Z",
					"2006-01-02",
				}
				parsed := false
				for _, f := range formats {
					if t, err := time.Parse(f, str); err == nil {
						str = t.Format("2006-01-02")
						parsed = true
						break
					}
				}
				if !parsed {
					continue // 无法解析的日期格式，跳过
				}
				v = str
			}
		}
		dbInput[k] = v
	}

	if exists {
		// 已存在 → 更新
		if err := config.DB.Model(&existing).Updates(dbInput).Error; err != nil {
			return nil, err
		}
		config.DB.Where("user_id = ?", userID).First(&existing)
		return &existing, nil
	}

	// 不存在 → 创建：直接用 map 插入，避免结构体零值导致 MySQL date 列报错
	dbInput["id"] = uuid.New().String()
	dbInput["user_id"] = userID
	if err := config.DB.Model(&models.HealthProfile{}).Create(dbInput).Error; err != nil {
		return nil, err
	}
	// 重新查询完整数据
	var record models.HealthProfile
	config.DB.Where("user_id = ?", userID).First(&record)
	return &record, nil
}

// GetGoal 获取饮食目标
func (s *UserService) GetGoal(userID string) (*models.DietGoal, error) {
	var goal models.DietGoal
	err := config.DB.Where("user_id = ?", userID).First(&goal).Error
	if err != nil {
		return nil, err
	}
	return &goal, nil
}

// 活动系数
var activityFactors = map[string]float64{
	"sedentary":  1.2,   // 久坐(几乎不运动)
	"light":      1.375, // 轻度(每周1-3天)
	"moderate":   1.55,  // 中等(每周3-5天)
	"active":     1.725, // 活跃(每周6-7天)
	"very_active": 1.9,  // 高强度(每天)
}

// SaveGoal 保存并计算饮食目标
func (s *UserService) SaveGoal(userID string, input map[string]interface{}) (*models.DietGoal, error) {
	// 获取用户档案（含体重、BMR、性别）
	var profile models.HealthProfile
	config.DB.Where("user_id = ?", userID).First(&profile)

	goalType, _ := input["goal_type"].(string)

	if profile.BMR > 0 {
		// 1. 根据活动水平选择系数
		activityLevel, _ := input["activity_level"].(string)
		if activityLevel == "" {
			activityLevel = "moderate"
		}
		factor := activityFactors[activityLevel]
		if factor == 0 {
			factor = 1.55
		}
		input["activity_level"] = activityLevel

		tdee := float64(profile.BMR) * factor
		dailyCalories := tdee

		// 2. 根据目标类型调整热量
		minCal := 1500.0
		if profile.Gender == "female" {
			minCal = 1200.0
		}

		if goalType == "lose_weight" {
			weeklyLoss := 0.5
			if wl, ok := input["weekly_loss_kg"].(float64); ok && wl > 0 {
				weeklyLoss = wl
			}
			deficitPerDay := (weeklyLoss * 7700) / 7
			dailyCalories = math.Max(tdee-deficitPerDay, minCal)
		} else if goalType == "gain_muscle" {
			dailyCalories = tdee + 300
		}

		// 3. 根据目标类型设定宏量营养素比例
		var proteinRatio, fatRatio, carbsRatio float64
		switch goalType {
		case "lose_weight":
			proteinRatio = 30 // 减脂高蛋白
			fatRatio = 25
			carbsRatio = 45
		case "gain_muscle":
			proteinRatio = 30 // 增肌高蛋白
			fatRatio = 25
			carbsRatio = 45
		default: // maintain
			proteinRatio = 25
			fatRatio = 25
			carbsRatio = 50
		}

		// 4. 计算蛋白质（增肌时按体重计算，否则按比例）
		var proteinG float64
		if goalType == "gain_muscle" && profile.WeightKg > 0 {
			// 男性: 体重×1.8g, 女性: 体重×1.5g
			coef := 1.8
			if profile.Gender == "female" {
				coef = 1.5
			}
			proteinG = math.Round(profile.WeightKg * coef)
			// 重新按蛋白质反算其他宏量
			proteinCal := proteinG * 4
			if proteinCal/dailyCalories > 0.35 {
				proteinCal = dailyCalories * 0.35
				proteinG = math.Round(proteinCal / 4)
			}
			remaining := dailyCalories - proteinCal
			fatG := math.Round((remaining * 0.35) / 9)
			carbsG := math.Round((remaining * 0.65) / 4)
			proteinRatio = math.Round(proteinCal/dailyCalories*100*10) / 10
			fatRatio = math.Round(fatG*9/dailyCalories*100*10) / 10
			carbsRatio = math.Round(carbsG*4/dailyCalories*100*10) / 10

			input["protein_g"] = proteinG
			input["fat_g"] = fatG
			input["carbs_g"] = carbsG
		} else {
			proteinG = math.Round((dailyCalories * proteinRatio / 100) / 4)
			fatG := math.Round((dailyCalories * fatRatio / 100) / 9)
			carbsG := math.Round((dailyCalories * carbsRatio / 100) / 4)
			input["protein_g"] = proteinG
			input["fat_g"] = fatG
			input["carbs_g"] = carbsG
		}

		input["daily_calories"] = math.Round(dailyCalories)
		input["protein_ratio"] = proteinRatio
		input["fat_ratio"] = fatRatio
		input["carbs_ratio"] = carbsRatio
	}

	return s.upsertGoal(userID, input)
}

func (s *UserService) upsertGoal(userID string, input map[string]interface{}) (*models.DietGoal, error) {
	var goal models.DietGoal
	result := config.DB.Where("user_id = ?", userID).First(&goal)

	if result.Error == nil {
		err := config.DB.Model(&goal).Updates(input).Error
		if err != nil {
			return nil, err
		}
		config.DB.Where("user_id = ?", userID).First(&goal)
		return &goal, nil
	}

	input["id"] = uuid.New().String()
	input["user_id"] = userID
	goal = models.DietGoal{
		ID:     input["id"].(string),
		UserID: userID,
	}
	config.DB.Where("user_id = ?", userID).FirstOrCreate(&goal, map[string]interface{}{"user_id": userID})
	config.DB.Model(&goal).Updates(input)
	config.DB.Where("user_id = ?", userID).First(&goal)
	return &goal, nil
}

// GetHealthTags 获取健康标签
func (s *UserService) GetHealthTags(userID string) ([]models.HealthTag, error) {
	var tags []models.HealthTag
	err := config.DB.Where("user_id = ?", userID).Find(&tags).Error
	return tags, err
}

// AddHealthTag 添加健康标签
func (s *UserService) AddHealthTag(userID string, input map[string]interface{}) (*models.HealthTag, error) {
	input["id"] = uuid.New().String()
	input["user_id"] = userID
	tag := models.HealthTag{
		ID:      input["id"].(string),
		UserID:  userID,
		TagType: input["tag_type"].(string),
		TagName: input["tag_name"].(string),
	}
	err := config.DB.Create(&tag).Error
	if err != nil {
		return nil, err
	}
	config.DB.Where("id = ?", tag.ID).First(&tag)
	return &tag, nil
}

// RemoveHealthTag 删除健康标签
func (s *UserService) RemoveHealthTag(userID, tagID string) error {
	return config.DB.Where("id = ? AND user_id = ?", tagID, userID).Delete(&models.HealthTag{}).Error
}
