package services

import (
	"encoding/json"
	"fmt"
	"math"
	"math/rand"
	"strings"
	"time"

	"nutrition-backend/internal/config"
	"nutrition-backend/internal/models"

	"github.com/google/uuid"
)

type RecommendService struct{}

// 餐次热量分配比例（去掉加餐）
var mealCalorieRatio = map[string]float64{
	"breakfast": 0.25,
	"lunch":     0.40,
	"dinner":    0.35,
}

type catGroup struct {
	catIDs []int
	label  string
}

// DailyMealPlan 每日餐计划
type DailyMealPlan struct {
	Date          string     `json:"date"`
	TotalCalories float64    `json:"total_calories"`
	Meals         []MealPlan `json:"meals"`
}

type MealPlan struct {
	MealType string     `json:"meal_type"`
	Label    string     `json:"label"`
	Calories float64    `json:"calories"`
	Items    []MealItem `json:"items"`
}

type MealItem struct {
	FoodID       string  `json:"food_id"`
	FoodName     string  `json:"food_name"`
	ServingG     float64 `json:"serving_g"`
	CaloriesKcal float64 `json:"calories_kcal"`
	ProteinG     float64 `json:"protein_g"`
	FatG         float64 `json:"fat_g"`
	CarbsG       float64 `json:"carbs_g"`
}

type FoodSwap struct {
	OriginalFood string  `json:"original_food"`
	OriginalCal  float64 `json:"original_cal"`
	OriginalFat  float64 `json:"original_fat"`
	ReplaceFood  string  `json:"replace_food"`
	ReplaceCal   float64 `json:"replace_cal"`
	ReplaceFat   float64 `json:"replace_fat"`
	Reason       string  `json:"reason"`
}

type ShoppingItem struct {
	FoodName string  `json:"food_name"`
	Quantity float64 `json:"quantity"`
	Unit     string  `json:"unit"`
	Category string  `json:"category"`
}

// GenerateDailyPlan 根据用户目标生成明日食谱
func (s *RecommendService) GenerateDailyPlan(userID string) (*DailyMealPlan, error) {
	// 1. 获取用户目标和健康信息
	var goal models.DietGoal
	config.DB.Where("user_id = ?", userID).First(&goal)

	var tags []models.HealthTag
	config.DB.Where("user_id = ? AND tag_type IN ('allergy','dietary_preference','chronic_disease')", userID).Find(&tags)
	forbidden := make(map[string]bool)
	for _, t := range tags {
		forbidden[t.TagName] = true
	}

	// 2. 确定热量目标
	calorieGoal := 2000.0
	if goal.DailyCalories > 0 {
		calorieGoal = float64(goal.DailyCalories)
	}
	// 宏量营养素目标比例（从用户设定读取）
	proteinRatio := goal.ProteinRatio
	fatRatio := goal.FatRatio
	carbsRatio := goal.CarbsRatio
	if proteinRatio == 0 { proteinRatio = 25 }
	if fatRatio == 0 { fatRatio = 25 }
	if carbsRatio == 0 { carbsRatio = 50 }

	// 各餐热量目标
	mealBudgets := map[string]float64{
		"breakfast": math.Round(calorieGoal * 0.25),
		"lunch":     math.Round(calorieGoal * 0.40),
		"dinner":    math.Round(calorieGoal * 0.35),
	}

	// 3. 加载食材（按分类分组）
	mealStructure := map[string][]catGroup{
		"breakfast": {
			{[]int{101, 102, 103}, "主食"},       // 主食1样
			{[]int{5}, "乳制品"},                   // 乳制品1样
			{[]int{6}, "豆制品"},                   // 豆制品1样
			{[]int{7}, "蛋类"},                     // 蛋类1样
			{[]int{4}, "水果(可选)"},               // 水果可选
		},
		"lunch": {
			{[]int{101, 102, 103}, "主食"},         // 主食1样
			{[]int{201, 202, 203, 204, 8}, "蛋白"}, // 肉/禽/水产1样
			{[]int{3}, "蔬菜"},                     // 蔬菜1样
			{[]int{4}, "水果(可选)"},               // 水果可选
		},
		"dinner": {
			{[]int{101, 102, 103}, "主食"},
			{[]int{201, 202, 203, 204, 8}, "蛋白"},
			{[]int{3}, "蔬菜"},
			{[]int{4}, "水果(可选)"},
		},
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	usedIDs := make(map[string]bool)
	plan := &DailyMealPlan{
		Date: time.Now().Add(24 * time.Hour).Format("2006-01-02"),
	}

	for _, mt := range []string{"breakfast", "lunch", "dinner"} {
		budget := mealBudgets[mt]
		categories := mealStructure[mt]
		items := s.pickBalancedMeal(categories, budget, forbidden, usedIDs, rng)

		total := 0.0
		for _, it := range items { total += it.CaloriesKcal }
		plan.Meals = append(plan.Meals, MealPlan{
			MealType: mt,
			Label:    mealLabel(mt),
			Calories: math.Round(total),
			Items:    items,
		})
	}
	plan.TotalCalories = math.Round(calorieGoal)

	// 删除该用户当天之前的旧推荐，再入库
	config.DB.Where("user_id = ? AND recommend_type = ? AND recommend_date < ?", userID, "daily_meal", time.Now().Format("2006-01-02")).Delete(&models.UserRecommendation{})
	s.saveRecommendation(userID, "daily_meal", plan)
	return plan, nil
}

// pickBalancedMeal 从各分类中选取食物，使热量匹配预算 ±5%
func (s *RecommendService) pickBalancedMeal(categories []catGroup, budget float64, forbidden map[string]bool, usedIDs map[string]bool, rng *rand.Rand) []MealItem {
	var items []MealItem
	baseCal := 0.0
	type picked struct {
		food       models.CommonMealFood
		baseServing float64 // 基础份量(g)
		groupLabel string
	}
	var pickedList []picked

	for _, cg := range categories {
		if cg.label == "水果(可选)" {
			// 可选类：50%概率添加
			if rng.Float64() < 0.5 { continue }
		}
		// 从该分类随机选一个未使用的食物
		var foods []models.CommonMealFood
		config.DB.Where("category_id IN ? AND is_active = ? AND calories_kcal > 0", cg.catIDs, true).Find(&foods)
		var avail []models.CommonMealFood
		for _, f := range foods {
			if !usedIDs[f.ID] && !forbidden[f.Name] {
				avail = append(avail, f)
			}
		}
		if len(avail) == 0 { continue }
		rng.Shuffle(len(avail), func(i, j int) { avail[i], avail[j] = avail[j], avail[i] })

		food := avail[0]
		usedIDs[food.ID] = true

		// 基础份量：按该食物100g热量占预算的比例估算
		baseG := 80.0 // 默认80g
		if food.CaloriesKcal > 0 {
			baseG = math.Min(budget/food.CaloriesKcal*100*0.4, 150) // 不超过预算40%
		}
		if baseG < 30 { baseG = 80 }
		if cg.label == "主食" { baseG = math.Max(baseG, 100) } // 主食至少100g
		if cg.label == "蔬菜" { baseG = math.Max(baseG, 120) } // 蔬菜至少120g

		ratio := baseG / 100
		cal := food.CaloriesKcal * ratio
		baseCal += cal
		pickedList = append(pickedList, picked{food, baseG, cg.label})
	}

	// 如果没有选到任何食物，返回空
	if len(pickedList) == 0 { return items }

	// 按预算缩放份量，使总热量匹配预算 ±5%
	scale := budget / baseCal
	if scale > 1.5 { scale = 1.5 }
	if scale < 0.5 { scale = 0.5 }

	for _, p := range pickedList {
		servingG := math.Round(p.baseServing * scale)
		ratio := servingG / 100
		items = append(items, MealItem{
			FoodID:       p.food.ID,
			FoodName:     p.food.Name,
			ServingG:     servingG,
			CaloriesKcal: math.Round(p.food.CaloriesKcal * ratio),
			ProteinG:     math.Round((p.food.ProteinG * ratio) * 10) / 10,
			FatG:         math.Round((p.food.FatG * ratio) * 10) / 10,
			CarbsG:       math.Round((p.food.CarbsG * ratio) * 10) / 10,
		})
	}

	return items
}

func (s *RecommendService) pickMealItemsVaried(foods []models.CommonMealFood, budget float64, mealType string, usedIDs map[string]bool, rng *rand.Rand) []MealItem {
	var items []MealItem
	type categoryRule struct {
		CatIDs   []int     // food_categories.id
		MinItems int       // 最少选几样
		MaxG     float64   // 每样最大克数
	}

	var rules []categoryRule
	switch mealType {
	case "breakfast":
		// 早餐：主食 + 乳制品 + 豆制品 + 蛋类（各需1样），可额外加水果/蔬菜
		rules = []categoryRule{
			{CatIDs: []int{101, 102, 103}, MinItems: 1, MaxG: 120}, // 主食类
			{CatIDs: []int{5}, MinItems: 1, MaxG: 200},             // 乳制品
			{CatIDs: []int{6}, MinItems: 1, MaxG: 150},             // 豆制品
			{CatIDs: []int{7}, MinItems: 1, MaxG: 100},             // 蛋类
			{CatIDs: []int{4}, MinItems: 0, MaxG: 150},             // 水果（可选）
		}
	case "lunch":
		// 午餐：主食 + 肉/禽 + 蔬菜（各需1样），可额外加水果/水产
		rules = []categoryRule{
			{CatIDs: []int{101, 102, 103}, MinItems: 1, MaxG: 200}, // 主食
			{CatIDs: []int{201, 202, 203, 204}, MinItems: 1, MaxG: 150}, // 肉/禽
			{CatIDs: []int{3}, MinItems: 1, MaxG: 200},             // 蔬菜
			{CatIDs: []int{4}, MinItems: 0, MaxG: 150},             // 水果（可选）
		}
	case "dinner":
		// 晚餐：主食 + 肉/禽/水产 + 蔬菜（各需1样），可额外加蛋/豆制品
		rules = []categoryRule{
			{CatIDs: []int{101, 102, 103}, MinItems: 1, MaxG: 150}, // 主食
			{CatIDs: []int{201, 202, 203, 204, 8}, MinItems: 1, MaxG: 150}, // 肉/禽/水产
			{CatIDs: []int{3}, MinItems: 1, MaxG: 200},             // 蔬菜
			{CatIDs: []int{4}, MinItems: 0, MaxG: 120},             // 水果（可选）
		}
	}

	for _, rule := range rules {
		if budget < 50 {
			break
		}
		// 按 category_id 从推荐食材表查询
		var catFoods []models.CommonMealFood
		config.DB.Where("category_id IN ? AND is_active = ? AND calories_kcal > 0", rule.CatIDs, true).
			Find(&catFoods)

		var available []models.CommonMealFood
		for _, f := range catFoods {
			if !usedIDs[f.ID] {
				available = append(available, f)
			}
		}
		if len(available) == 0 {
			continue
		}
		rng.Shuffle(len(available), func(i, j int) {
			available[i], available[j] = available[j], available[i]
		})

		// 必需类别至少选 MinItems 样，可选类别最多选1样
		maxPick := rule.MinItems
		if rule.MinItems == 0 {
			maxPick = 1 // 可选类最多1样
		}

		picked := 0
		for _, f := range available {
			if picked >= maxPick || budget < 50 {
				break
			}
			maxG := rule.MaxG
			if maxG <= 0 { maxG = 200 }
			// 按剩余预算调整份量
			servingG := math.Min(budget/f.CaloriesKcal*100, maxG)
			if servingG < 30 { continue }
			ratio := servingG / 100
			cal := f.CaloriesKcal * ratio
			if cal > budget { continue }
			items = append(items, MealItem{
				FoodID:       f.ID,
				FoodName:     f.Name,
				ServingG:     math.Round(servingG),
				CaloriesKcal: math.Round(cal),
				ProteinG:     math.Round((f.ProteinG * ratio) * 10) / 10,
				FatG:         math.Round((f.FatG * ratio) * 10) / 10,
				CarbsG:       math.Round((f.CarbsG * ratio) * 10) / 10,
			})
			usedIDs[f.ID] = true
			budget -= cal
			picked++
		}
	}
	return items
}

// GenerateFoodSwaps 根据某日饮食生成替换建议
func (s *RecommendService) GenerateFoodSwaps(userID, date string) ([]FoodSwap, error) {
	var records []models.DietRecord
	config.DB.Where("user_id = ? AND record_date = ?", userID, date).
		Preload("Items").
		Find(&records)

	var swaps []FoodSwap

	highFatFoods := map[string]string{
		"猪肉":    "鸡胸肉(去皮)",
		"五花肉":   "瘦牛肉",
		"猪蹄":    "去皮鸡腿肉",
		"羊肉":    "羊肉(瘦)",
		"牛排":    "菲力牛排",
		"香肠":    "鸡胸肉肠",
		"培根":    "火腿片(瘦)",
		"油条":    "全麦面包",
		"薯片":    "坚果(原味)",
		"饼干":    "全麦饼干",
	}

	for _, record := range records {
		for _, item := range record.Items {
			if item.FatG > 15 {
				replaced := false
				for orig, repl := range highFatFoods {
					if strings.Contains(item.FoodName, orig) {
						swaps = append(swaps, FoodSwap{
							OriginalFood: item.FoodName,
							OriginalCal:  item.CaloriesKcal,
							OriginalFat:  item.FatG,
							ReplaceFood:  repl,
							ReplaceCal:   math.Round(item.CaloriesKcal * 0.6),
							ReplaceFat:   math.Round(item.FatG * 0.4 * 10) / 10,
							Reason:       "脂肪含量偏高，建议替换为低脂替代品",
						})
						replaced = true
						break
					}
				}
				if !replaced && item.FatG > 20 {
					swaps = append(swaps, FoodSwap{
						OriginalFood: item.FoodName,
						OriginalCal:  item.CaloriesKcal,
						OriginalFat:  item.FatG,
						ReplaceFood:  "低脂蛋白质食物（鸡胸肉/鱼肉/豆腐）",
						ReplaceCal:   math.Round(item.CaloriesKcal * 0.5),
						ReplaceFat:   math.Round(item.FatG * 0.3 * 10) / 10,
						Reason:       "该食物脂肪含量过高，建议替换为低脂高蛋白食物",
					})
				}
			}
			if item.SodiumMg > 800 {
				swaps = append(swaps, FoodSwap{
					OriginalFood: item.FoodName,
					OriginalCal:  item.CaloriesKcal,
					OriginalFat:  item.FatG,
					ReplaceFood:  "低钠版本（自制/无盐调味）",
					ReplaceCal:   item.CaloriesKcal,
					ReplaceFat:   item.FatG,
					Reason:       fmt.Sprintf("钠含量偏高（%.0fmg），建议用醋、柠檬汁、香料替代部分盐", item.SodiumMg),
				})
			}
		}
	}

	if len(swaps) > 0 {
		s.saveRecommendation(userID, "food_swap", swaps)
	}

	return swaps, nil
}

// GenerateShoppingList 根据推荐生成采购清单
func (s *RecommendService) GenerateShoppingList(userID string) ([]ShoppingItem, error) {
	var recs []models.UserRecommendation
	config.DB.Where("user_id = ? AND recommend_type = ?", userID, "daily_meal").
		Order("created_at DESC").
		Limit(1).
		Find(&recs)

	if len(recs) == 0 {
		return nil, nil
	}

	var plan DailyMealPlan
	if err := json.Unmarshal([]byte(recs[0].Content), &plan); err != nil {
		return nil, err
	}

	itemMap := make(map[string]*ShoppingItem)
	for _, meal := range plan.Meals {
		for _, item := range meal.Items {
			key := item.FoodName
			if existing, ok := itemMap[key]; ok {
				existing.Quantity = math.Round(existing.Quantity + item.ServingG)
			} else {
				itemMap[key] = &ShoppingItem{
					FoodName: item.FoodName,
					Quantity: math.Round(item.ServingG),
					Unit:     "g",
					Category: s.guessCategory(item.FoodName),
				}
			}
		}
	}

	var list []ShoppingItem
	for _, v := range itemMap {
		list = append(list, *v)
	}

	if len(list) > 0 {
		s.saveRecommendation(userID, "shopping_list", list)
	}

	return list, nil
}

func (s *RecommendService) guessCategory(name string) string {
	switch {
	case strings.Contains(name, "鸡"), strings.Contains(name, "鸭"), strings.Contains(name, "鹅"):
		return "禽肉"
	case strings.Contains(name, "猪"), strings.Contains(name, "牛"), strings.Contains(name, "羊"), strings.Contains(name, "肉"):
		return "畜肉"
	case strings.Contains(name, "鱼"), strings.Contains(name, "虾"), strings.Contains(name, "蟹"), strings.Contains(name, "贝"):
		return "水产"
	case strings.Contains(name, "菜"), strings.Contains(name, "瓜"), strings.Contains(name, "萝卜"), strings.Contains(name, "番茄"), strings.Contains(name, "豆角"):
		return "蔬菜"
	case strings.Contains(name, "果"), strings.Contains(name, "莓"), strings.Contains(name, "橙"), strings.Contains(name, "蕉"), strings.Contains(name, "芒"):
		return "水果"
	case strings.Contains(name, "米"), strings.Contains(name, "饭"), strings.Contains(name, "面"), strings.Contains(name, "包"), strings.Contains(name, "饼"), strings.Contains(name, "馒"), strings.Contains(name, "麦"):
		return "主食"
	case strings.Contains(name, "奶"), strings.Contains(name, "酸奶"), strings.Contains(name, "奶酪"):
		return "乳制品"
	case strings.Contains(name, "豆"), strings.Contains(name, "豆腐"):
		return "豆制品"
	case strings.Contains(name, "油"), strings.Contains(name, "坚果"), strings.Contains(name, "核"), strings.Contains(name, "杏仁"):
		return "油脂/坚果"
	default:
		return "其他"
	}
}

func (s *RecommendService) saveRecommendation(userID, recType string, content interface{}) {
	jsonBytes, err := json.Marshal(content)
	if err != nil {
		return
	}
	rec := models.UserRecommendation{
		ID:            uuid.New().String(),
		UserID:        userID,
		RecommendType: recType,
		RecommendDate: time.Now().Format("2006-01-02"),
		Content:       string(jsonBytes),
	}
	config.DB.Create(&rec)
}

// CheckAndGenerateAlerts 分析某日饮食并生成预警
func (s *RecommendService) CheckAndGenerateAlerts(userID, date string) ([]models.AlertRecord, error) {
	// 获取该日饮食记录
	var records []models.DietRecord
	config.DB.Where("user_id = ? AND record_date = ?", userID, date).
		Preload("Items").
		Find(&records)

	// 获取风险阈值配置
	var thresholds []models.RiskThreshold
	config.DB.Where("is_active = ?", true).Find(&thresholds)

	if len(thresholds) == 0 {
		return nil, nil
	}

	// 计算各餐和各日的营养素汇总（diet_record_items 中有 sodium/fat/carbs 数据）
	type mealNutrient struct {
		sodium    float64
		proteinG  float64
		fatG      float64
		carbsG    float64
	}
	mealMap := make(map[string]*mealNutrient)
	dayTotal := &mealNutrient{}

	for _, record := range records {
		if _, ok := mealMap[record.MealType]; !ok {
			mealMap[record.MealType] = &mealNutrient{}
		}
		for _, item := range record.Items {
			mealMap[record.MealType].sodium += item.SodiumMg
			mealMap[record.MealType].proteinG += item.ProteinG
			mealMap[record.MealType].fatG += item.FatG
			mealMap[record.MealType].carbsG += item.CarbsG

			dayTotal.sodium += item.SodiumMg
			dayTotal.proteinG += item.ProteinG
			dayTotal.fatG += item.FatG
			dayTotal.carbsG += item.CarbsG
		}
	}

	// 获取用户个人目标（用于脂肪/碳水的个性化阈值）
	var goal models.DietGoal
	config.DB.Where("user_id = ?", userID).First(&goal)
	userFatGoal := 65.0
	userCarbsGoal := 300.0
	userProteinGoal := 60.0
	if goal.FatG > 0 { userFatGoal = goal.FatG }
	if goal.CarbsG > 0 { userCarbsGoal = goal.CarbsG }
	if goal.ProteinG > 0 { userProteinGoal = goal.ProteinG }

	// 清除该日旧预警，重新生成
	config.DB.Where("user_id = ? AND record_date = ?", userID, date).Delete(&models.AlertRecord{})

	// 逐一检查阈值
	var generated []models.AlertRecord
	for _, threshold := range thresholds {
		name := threshold.NutrientName
		// 用个人目标覆盖 fat 和 carbs 的阈值
		mealMax := threshold.PerMealMax
		dayMax := threshold.PerDayMax
		switch name {
		case "fat":
			dayMax = userFatGoal
			mealMax = userFatGoal / 3
		case "carbs":
			dayMax = userCarbsGoal
			mealMax = userCarbsGoal / 3
		case "protein":
			dayMax = userProteinGoal
			mealMax = userProteinGoal / 3
		}

		canCheck := false
		switch name {
		case "sodium": canCheck = true
		case "fat": canCheck = true
		case "carbs": canCheck = true
		case "protein": canCheck = true
		}
		if !canCheck {
			continue
		}

		if mealMax > 0 {
			for mealType, mn := range mealMap {
				var value float64
				switch name {
				case "sodium": value = mn.sodium
				case "fat": value = mn.fatG
				case "carbs": value = mn.carbsG
				case "protein": value = mn.proteinG
				}
				checkMax := mealMax
				if name == "sodium" { checkMax = 667.0 }
				if value > checkMax {
					alert := models.AlertRecord{
						ID:             uuid.New().String(),
						UserID:         userID,
						AlertType:      "per_meal",
						Severity:       threshold.Severity,
						NutrientName:   name,
						CurrentValue:   math.Round(value*10) / 10,
						ThresholdValue: math.Round(checkMax*10) / 10,
						MealType:       mealType,
						RecordDate:     date,
						Message:        fmt.Sprintf("%s %s摄入%.0f%s，超过单餐建议（%.0f%s）", mealLabel(mealType), nutrientLabel(name), value, threshold.Unit, checkMax, threshold.Unit),
						Suggestion:     threshold.Suggestion,
					}
					config.DB.Create(&alert)
					generated = append(generated, alert)
				}
			}
		}

		if dayMax > 0 {
			var value float64
			switch name {
			case "sodium": value = dayTotal.sodium
			case "fat": value = dayTotal.fatG
			case "carbs": value = dayTotal.carbsG
			case "protein": value = dayTotal.proteinG
			}
			if value > dayMax {
				alert := models.AlertRecord{
					ID:             uuid.New().String(),
					UserID:         userID,
					AlertType:      "per_day",
					Severity:       threshold.Severity,
					NutrientName:   name,
					CurrentValue:   math.Round(value*10) / 10,
					ThresholdValue: math.Round(dayMax*10) / 10,
					RecordDate:     date,
					Message:        fmt.Sprintf("今日累计%s摄入%.0f%s（目标%.0f%s），已超出", nutrientLabel(name), value, threshold.Unit, dayMax, threshold.Unit),
					Suggestion:     threshold.Suggestion,
				}
				config.DB.Create(&alert)
				generated = append(generated, alert)
			}
		}
	}

	return generated, nil
}

func mealLabel(mt string) string {
	switch mt {
	case "breakfast": return "早餐"
	case "lunch": return "午餐"
	case "dinner": return "晚餐"
	default: return mt
	}
}

func nutrientLabel(name string) string {
	switch name {
	case "sodium": return "钠"
	case "protein": return "蛋白质"
	case "fat": return "脂肪"
	case "carbs": return "碳水"
	default: return name
	}
}

// GetAlerts 获取预警提醒
func (s *RecommendService) GetAlerts(userID, date string) ([]models.AlertRecord, error) {
	var alerts []models.AlertRecord
	err := config.DB.Where("user_id = ? AND record_date = ?", userID, date).
		Order("created_at DESC").
		Find(&alerts).Error
	return alerts, err
}

// MarkAlertRead 标记预警已读
func (s *RecommendService) MarkAlertRead(alertID string) error {
	return config.DB.Model(&models.AlertRecord{}).
		Where("id = ?", alertID).
		Update("is_read", true).Error
}

// GetRecommendations 获取历史推荐
func (s *RecommendService) GetRecommendations(userID string, limit int) ([]models.UserRecommendation, error) {
	if limit <= 0 {
		limit = 5
	}
	var recs []models.UserRecommendation
	err := config.DB.Where("user_id = ?", userID).
		Order("created_at DESC").
		Limit(limit).
		Find(&recs).Error
	return recs, err
}
