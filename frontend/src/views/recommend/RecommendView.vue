<template>
  <div class="recommend-view">
    <el-tabs v-model="activeTab">
      <!-- 个性化食谱 -->
      <el-tab-pane label="🍽 个性化食谱" name="meal">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <span>明日饮食计划</span>
              <el-button type="primary" size="small" :loading="loading" @click="handleGeneratePlan">
                <el-icon><MagicStick /></el-icon> 生成食谱
              </el-button>
            </div>
          </template>

          <div v-if="mealPlan" class="meal-plan">
            <div class="plan-summary">
              <el-alert :title="'📅 计划日期: ' + mealPlan.date + ' | 总热量: ' + mealPlan.total_calories + ' kcal'" type="success" :closable="false" />
            </div>

            <div v-for="meal in mealPlan.meals" :key="meal.meal_type" class="meal-section">
              <div class="meal-header">
                <el-tag size="large" :type="mealTagType(meal.meal_type)">
                  {{ meal.label }} · {{ meal.calories }} kcal
                </el-tag>
              </div>
              <el-table :data="meal.items" stripe size="small">
                <el-table-column prop="food_name" label="食物" min-width="150" />
                <el-table-column prop="serving_g" label="份量" width="80">
                  <template #default="{ row }">{{ row.serving_g }}g</template>
                </el-table-column>
                <el-table-column prop="calories_kcal" label="热量" width="70" />
                <el-table-column prop="protein_g" label="蛋白质" width="70" />
                <el-table-column prop="fat_g" label="脂肪" width="60" />
                <el-table-column prop="carbs_g" label="碳水" width="60" />
              </el-table>
            </div>
          </div>
          <el-empty v-else description="点击「生成食谱」获取明日饮食计划" />
        </el-card>
      </el-tab-pane>

      <!-- 智慧替换 -->
      <el-tab-pane label="🔄 智慧食物替换" name="swap">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <span>食物替换建议</span>
              <div>
                <el-date-picker v-model="swapDate" type="date" value-format="YYYY-MM-DD" size="small" style="width: 140px; margin-right: 8px" />
                <el-button type="primary" size="small" :loading="swapLoading" @click="handleGenerateSwaps">
                  <el-icon><Refresh /></el-icon> 分析替换
                </el-button>
              </div>
            </div>
          </template>

          <div v-if="swaps.length > 0">
            <div v-for="(swap, idx) in swaps" :key="idx" class="swap-card">
              <el-card shadow="never">
                <el-row :gutter="16" align="middle">
                  <el-col :span="8" class="swap-original">
                    <div class="swap-label">原食物</div>
                    <div class="swap-name">{{ swap.original_food }}</div>
                    <div class="swap-nutrition">{{ swap.original_cal }} kcal / 脂肪{{ swap.original_fat }}g</div>
                  </el-col>
                  <el-col :span="2" class="swap-arrow">→</el-col>
                  <el-col :span="8" class="swap-replace">
                    <div class="swap-label">推荐替换</div>
                    <div class="swap-name" style="color: #67c23a">{{ swap.replace_food }}</div>
                    <div class="swap-nutrition">{{ swap.replace_cal }} kcal / 脂肪{{ swap.replace_fat }}g</div>
                  </el-col>
                  <el-col :span="6">
                    <el-tag type="success" size="small">可减少 {{ Math.round(swap.original_cal - swap.replace_cal) }} kcal</el-tag>
                  </el-col>
                </el-row>
                <div class="swap-reason">💡 {{ swap.reason }}</div>
              </el-card>
            </div>
          </div>
          <el-empty v-else description="选择日期后点击「分析替换」获取建议" />
        </el-card>
      </el-tab-pane>

      <!-- 采购清单 -->
      <el-tab-pane label="🛒 食材采购清单" name="shopping">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <span>采购清单（基于最新食谱）</span>
              <el-button type="primary" size="small" :loading="shoppingLoading" @click="handleGenerateShopping">
                <el-icon><ShoppingCart /></el-icon> 生成清单
              </el-button>
            </div>
          </template>

          <div v-if="shoppingList.length > 0">
            <div v-for="cat in shoppingCategories" :key="cat" class="shop-category">
              <div class="cat-title">{{ cat }}</div>
              <div v-for="item in filteredByCategory(cat)" :key="item.food_name" class="shop-item">
                <el-checkbox v-model="item.checked" />
                <span class="shop-name">{{ item.food_name }}</span>
                <span class="shop-qty">{{ item.quantity }}{{ item.unit }}</span>
              </div>
            </div>
          </div>
          <el-empty v-else description="请先生成食谱，再生成采购清单" />
        </el-card>
      </el-tab-pane>
    </el-tabs>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { recommendApi } from '@/api'
import { Icons } from '@/config/icons'
import dayjs from 'dayjs'

const activeTab = ref('meal')

// 食谱
const loading = ref(false)
const mealPlan = ref<any>(null)

// 替换
const swapDate = ref(dayjs().format('YYYY-MM-DD'))
const swapLoading = ref(false)
const swaps = ref<any[]>([])

// 采购清单
const shoppingLoading = ref(false)
const shoppingList = ref<any[]>([])

const shoppingCategories = computed(() => {
  const cats = new Set<string>()
  shoppingList.value.forEach((item: any) => cats.add(item.category || '其他'))
  return Array.from(cats)
})

const filteredByCategory = (cat: string) => {
  return shoppingList.value.filter((item: any) => (item.category || '其他') === cat)
}

const mealTagType = (type: string) => {
  const map: Record<string, string> = { breakfast: '', lunch: 'success', dinner: 'warning' }
  return map[type] || ''
}

const handleGeneratePlan = async () => {
  loading.value = true
  try {
    const res = await recommendApi.generateDailyPlan() as any
    if (res.success && res.data) {
      mealPlan.value = res.data
      ElMessage.success('食谱生成成功！')
    } else {
      ElMessage.warning(res.message || '生成失败')
    }
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.error || '生成失败')
  } finally {
    loading.value = false
  }
}

const handleGenerateSwaps = async () => {
  swapLoading.value = true
  try {
    const res = await recommendApi.generateFoodSwaps(swapDate.value) as any
    swaps.value = res.data || []
    if (swaps.value.length > 0) {
      ElMessage.success('发现 ' + swaps.value.length + ' 个可优化项')
    } else {
      ElMessage.info('今日饮食搭配不错，暂无替换建议')
    }
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.error || '分析失败')
  } finally {
    swapLoading.value = false
  }
}

const handleGenerateShopping = async () => {
  shoppingLoading.value = true
  try {
    const res = await recommendApi.generateShoppingList() as any
    shoppingList.value = (res.data || []).map((item: any) => ({ ...item, checked: false }))
    if (shoppingList.value.length > 0) {
      ElMessage.success('采购清单已生成，共 ' + shoppingList.value.length + ' 种食材')
    } else {
      ElMessage.info('请先生成食谱')
    }
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.error || '生成失败')
  } finally {
    shoppingLoading.value = false
  }
}

onMounted(() => {
  // 页面加载时自动尝试加载已有推荐
})
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
.meal-section {
  margin: 16px 0;
}
.meal-header {
  margin-bottom: 8px;
}
.plan-summary {
  margin-bottom: 16px;
}
.meal-plan {
  max-height: 600px;
  overflow-y: auto;
}
.swap-card {
  margin: 8px 0;
}
.swap-original, .swap-replace {
  text-align: center;
}
.swap-label {
  font-size: 12px;
  color: #909399;
  margin-bottom: 4px;
}
.swap-name {
  font-size: 15px;
  font-weight: bold;
}
.swap-nutrition {
  font-size: 12px;
  color: #909399;
  margin-top: 4px;
}
.swap-arrow {
  font-size: 24px;
  text-align: center;
  color: #409eff;
}
.swap-reason {
  margin-top: 8px;
  font-size: 12px;
  color: #67c23a;
  padding: 8px;
  background: #f0f9eb;
  border-radius: 4px;
}
.shop-category {
  margin: 12px 0;
}
.cat-title {
  font-size: 14px;
  font-weight: bold;
  color: #409eff;
  margin-bottom: 8px;
  padding: 4px 0;
  border-bottom: 2px solid #409eff;
}
.shop-item {
  display: flex;
  align-items: center;
  padding: 8px 4px;
  border-bottom: 1px solid #f0f0f0;
}
.shop-name {
  flex: 1;
  margin-left: 8px;
}
.shop-qty {
  color: #909399;
  font-size: 12px;
}
</style>
