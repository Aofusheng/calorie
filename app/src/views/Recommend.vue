<template>
  <div class="page">
    <div class="page-header">
      <div style="position:relative;z-index:1">
        <div style="font-size:22px;font-weight:700">智能推荐</div>
        <div style="font-size:13px;opacity:.8;margin-top:2px">为你定制饮食方案</div>
      </div>
    </div>

    <van-tabs v-model:active="tabActive" color="#3b82f6" line-width="20" style="margin-top:4px">
      <!-- 食谱推荐 -->
      <van-tab :title="Icons.plate + ' 食谱'">
        <div style="padding:12px">
          <van-button round block type="primary" @click="generatePlan" :loading="planLoading" style="margin-bottom:12px;border-radius:22px;height:44px">
            <template #icon><van-icon name="magic" /></template>生成明日食谱
          </van-button>

          <div v-if="mealPlan" class="plan-card">
            <div class="plan-date">{{ Icons.calendar }} {{ mealPlan.date }}</div>

            <!-- 推荐度 -->
            <div class="accuracy-bar">
              <span>推荐度</span>
              <span :style="{color: accuracy.color, fontWeight:'600'}">{{ accuracy.text }}</span>
            </div>

            <!-- 指标对比 -->
            <div class="compare-row">
              <div class="cmp-item">
                <span class="cmp-label">热量</span>
                <span class="cmp-actual">{{ planTotals.cal }}kcal</span>
                <span class="cmp-target">目标{{ goalCal }}kcal</span>
              </div>
              <div class="cmp-item">
                <span class="cmp-label">蛋白质</span>
                <span class="cmp-actual">{{ planTotals.pro }}g</span>
                <span class="cmp-target">目标{{ goalPro }}g</span>
              </div>
              <div class="cmp-item">
                <span class="cmp-label">脂肪</span>
                <span class="cmp-actual">{{ planTotals.fat }}g</span>
                <span class="cmp-target">目标{{ goalFat }}g</span>
              </div>
              <div class="cmp-item">
                <span class="cmp-label">碳水</span>
                <span class="cmp-actual">{{ planTotals.carb }}g</span>
                <span class="cmp-target">目标{{ goalCarb }}g</span>
              </div>
            </div>

            <div v-for="meal in mealPlan.meals" :key="meal.meal_type" style="margin-top:12px">
              <!-- 餐名+合计（5列grid，第一列是餐名） -->
              <div class="meal-header">
                <span class="meal-label">{{ meal.label }}</span>
                <span>{{ Icons.fire }}{{ mealTotal(meal).cal }}</span>
                <span>{{ Icons.muscle }}{{ mealTotal(meal).pro }}</span>
                <span>{{ Icons.butter }}{{ mealTotal(meal).fat }}</span>
                <span>{{ Icons.grain }}{{ mealTotal(meal).carb }}</span>
              </div>

              <div style="margin-top:2px">
                <div v-for="item in meal.items" :key="item.food_id" class="food-row">
                  <span class="food-name">{{ item.food_name }} <span class="food-g">{{ item.serving_g }}g</span></span>
                  <span class="food-nut">{{ item.calories_kcal }}</span>
                  <span class="food-nut">{{ item.protein_g }}</span>
                  <span class="food-nut">{{ item.fat_g }}</span>
                  <span class="food-nut">{{ item.carbs_g }}</span>
                </div>
              </div>
            </div>
          </div>
          <van-empty v-else description="点击生成食谱" />
        </div>
      </van-tab>

      <!-- 食物替换 -->
      <van-tab :title="Icons.refresh + ' 替换'">
        <div style="padding:12px">
          <div style="display:flex;gap:8px;margin-bottom:12px">
            <van-field :model-value="swapDateLabel" label="日期" is-link readonly @click="showSwapCal = true" style="flex:1" />
            <van-button round type="warning" @click="generateSwaps" :loading="swapLoading" style="border-radius:22px;height:44px;min-width:80px">分析</van-button>
          </div>
          <van-calendar v-model:show="showSwapCal" @confirm="onSwapDateConfirm" :min-date="minDate" :max-date="new Date()" />

          <div v-if="swaps.length > 0">
            <div v-for="(s, i) in swaps" :key="i" class="swap-card">
              <div class="swap-row">
                <div class="swap-old">
                  <div class="swap-label">原食物</div>
                  <div class="swap-name">{{ s.original_food }}</div>
                  <div class="swap-nut">{{ s.original_cal }}kcal · 脂{{ s.original_fat }}g</div>
                </div>
                <div class="swap-arrow">→</div>
                <div class="swap-new">
                  <div class="swap-label">替换为</div>
                  <div class="swap-name" style="color:#10b981">{{ s.replace_food }}</div>
                  <div class="swap-nut">{{ s.replace_cal }}kcal · 脂{{ s.replace_fat }}g</div>
                </div>
              </div>
              <div class="swap-tip">{{ Icons.bulb }} {{ s.reason }}</div>
            </div>
          </div>
          <van-empty v-else-if="!swapLoading" description="暂无替换建议" />
        </div>
      </van-tab>

      <!-- 采购清单 -->
      <van-tab :title="Icons.cart + ' 清单'">
        <div style="padding:12px">
          <van-button round block type="success" @click="generateShopping" :loading="shopLoading" style="margin-bottom:12px;border-radius:22px;height:44px">
            生成采购清单
          </van-button>

          <div v-if="shopList.length > 0">
            <div v-for="cat in shopCats" :key="cat" style="margin-bottom:12px">
              <div class="shop-cat">{{ cat }}</div>
              <van-cell-group>
                <van-cell v-for="item in filteredShop(cat)" :key="item.food_name">
                  <template #title>
                    <van-checkbox v-model="item.checked" shape="square">{{ item.food_name }}</van-checkbox>
                  </template>
                  <template #value>
                    <span style="font-size:12px;color:#94a3b8">{{ item.quantity }}{{ item.unit }}</span>
                  </template>
                </van-cell>
              </van-cell-group>
            </div>
          </div>
          <van-empty v-else description="请先生成食谱" />
        </div>
      </van-tab>
    </van-tabs>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { showSuccessToast, showToast } from 'vant'
import { recommendApi } from '@/api'
import { Icons } from '@/config/icons'

const tabActive = ref(0)

// 食谱
const planLoading = ref(false)
const mealPlan = ref<any>(null)

// 替换
const swapDate = ref(new Date().toISOString().slice(0, 10))
const swapDateLabel = ref('今天')
const showSwapCal = ref(false)
const minDate = new Date(2024, 0, 1)
const swapLoading = ref(false)
const swaps = ref<any[]>([])

const onSwapDateConfirm = (date: Date) => {
  swapDate.value = date.toISOString().slice(0, 10)
  const today = new Date().toISOString().slice(0, 10)
  swapDateLabel.value = swapDate.value === today ? '今天' : swapDate.value.slice(5)
  showSwapCal.value = false
}

// 清单
const shopLoading = ref(false)
const shopList = ref<any[]>([])

const shopCats = computed(() => {
  const s = new Set<string>()
  shopList.value.forEach((i: any) => s.add(i.category || '其他'))
  return Array.from(s)
})
const filteredShop = (cat: string) => shopList.value.filter((i: any) => (i.category || '其他') === cat)

// 全计划营养素合计 + 目标值
const planTotals = computed(() => {
  if (!mealPlan.value) return { cal: 0, pro: '0.0', fat: '0.0', carb: '0.0' }
  let cal = 0, pro = 0, fat = 0, carb = 0
  for (const m of mealPlan.value.meals) for (const i of m.items) {
    cal += i.calories_kcal || 0; pro += i.protein_g || 0; fat += i.fat_g || 0; carb += i.carbs_g || 0
  }
  return { cal: Math.round(cal), pro: pro.toFixed(1), fat: fat.toFixed(1), carb: carb.toFixed(1) }
})
const goalCal = computed(() => mealPlan.value?.total_calories || 2000)
// 按 25%/25%/50% 估算目标宏量（如果用户没有设定具体值）
const goalPro = computed(() => Math.round(Number(goalCal.value) * 0.25 / 4))
const goalFat = computed(() => Math.round(Number(goalCal.value) * 0.25 / 9))
const goalCarb = computed(() => Math.round(Number(goalCal.value) * 0.50 / 4))

// 推荐度计算
const accuracy = computed(() => {
  if (!mealPlan.value) return { text: '', color: '#94a3b8' }
  // 计算实际总热量
  let actual = 0
  for (const m of mealPlan.value.meals) {
    for (const item of m.items) actual += item.calories_kcal || 0
  }
  // 估算目标（早餐25%/午餐40%/晚餐35% × 2000）
  const target = mealPlan.value.total_calories || 2000
  const deviation = Math.abs(actual - target) / target * 100
  if (deviation < 5) return { text: `精准匹配 · 偏差${deviation.toFixed(1)}%`, color: '#10b981' }
  if (deviation < 10) return { text: `良好 · 偏差${deviation.toFixed(1)}%`, color: '#3b82f6' }
  if (deviation < 15) return { text: `一般 · 偏差${deviation.toFixed(1)}%`, color: '#f59e0b' }
  return { text: `偏差较大 · ${deviation.toFixed(1)}%`, color: '#ef4444' }
})

// 各餐营养素合计
const mealTotal = (meal: any) => {
  let cal = 0, pro = 0, fat = 0, carb = 0
  for (const item of meal.items) {
    cal += item.calories_kcal || 0
    pro += item.protein_g || 0
    fat += item.fat_g || 0
    carb += item.carbs_g || 0
  }
  return {
    cal: Math.round(cal) + 'kcal',
    pro: (pro).toFixed(1) + 'g',
    fat: (fat).toFixed(1) + 'g',
    carb: (carb).toFixed(1) + 'g',
  }
}

const tagType = (t: string) => {
  const m: Record<string, string> = { breakfast: 'primary', lunch: 'success', dinner: 'warning' }
  return m[t] || 'primary'
}

// 加载已有的推荐（进入页面时自动展示）
const loadExistingPlan = async () => {
  try {
    const res: any = await recommendApi.getList()
    if (res.success && res.data) {
      // 找最近的 daily_meal 推荐
      const plans = res.data.filter((r: any) => r.recommend_type === 'daily_meal')
      if (plans.length > 0) {
        const latest = plans[0]
        try {
          mealPlan.value = typeof latest.content === 'string' ? JSON.parse(latest.content) : latest.content
        } catch {}
      }
    }
  } catch {}
}

const generatePlan = async () => {
  planLoading.value = true
  try {
    const res: any = await recommendApi.generateDailyPlan()
    if (res.success && res.data) { mealPlan.value = res.data; showSuccessToast('食谱生成成功') }
    else showToast(res.message || '生成失败')
  } catch (e: any) { showToast(e?.response?.data?.error || '生成失败') }
  finally { planLoading.value = false }
}

const generateSwaps = async () => {
  swapLoading.value = true
  try {
    const res: any = await recommendApi.generateFoodSwaps(swapDate.value)
    swaps.value = res.data || []
    showToast(swaps.value.length ? `发现 ${swaps.value.length} 处可优化` : '暂无替换建议')
  } catch (e: any) { showToast(e?.response?.data?.error || '分析失败') }
  finally { swapLoading.value = false }
}

const generateShopping = async () => {
  shopLoading.value = true
  try {
    const res: any = await recommendApi.generateShoppingList()
    shopList.value = (res.data || []).map((i: any) => ({ ...i, checked: false }))
    showToast(shopList.value.length ? `生成 ${shopList.value.length} 种食材` : '请先生成食谱')
  } catch (e: any) { showToast(e?.response?.data?.error || '生成失败') }
  finally { shopLoading.value = false }
}

onMounted(loadExistingPlan)
</script>

<style scoped>
.plan-card { background: #fff; border-radius: 12px; padding: 14px; box-shadow: 0 1px 3px rgba(0,0,0,.04); }
.plan-date { font-size: 13px; font-weight: 600; color: #3b82f6; }
.plan-total { font-size: 12px; color: #64748b; margin-top: 2px; }
.meal-title { margin-bottom: 6px; }
.accuracy-bar { display:flex; justify-content:space-between; font-size:13px; background:#f0f9ff; padding:8px 12px; border-radius:8px; margin:8px 0; }
.compare-row { display:flex; gap:4px; margin:8px 0; }
.cmp-item { flex:1; text-align:center; background:#f8fafc; border-radius:8px; padding:6px 2px; }
.cmp-label { display:block; font-size:10px; color:#94a3b8; }
.cmp-actual { display:block; font-size:13px; font-weight:600; color:#3b82f6; }
.cmp-target { display:block; font-size:9px; color:#94a3b8; }
.meal-header { display:grid; grid-template-columns:1fr 60px 60px 60px 60px; font-size:11px; color:#64748b; padding:4px 8px; background:#f0f9ff; border-radius:6px; align-items:center; }
.meal-header span { text-align:center; }
.meal-label { font-weight:600; color:#3b82f6; font-size:13px; text-align:left !important; }
.food-row { display:grid; grid-template-columns:1fr 60px 60px 60px 60px; padding:6px 8px; align-items:center; border-bottom:1px solid #f1f5f9; }
.food-row:last-child { border-bottom:none; }
.food-name { font-size:13px; font-weight:500; }
.food-g { font-size:11px; color:#94a3b8; font-weight:400; margin-left:4px; }
.food-nut { font-size:12px; color:#64748b; text-align:center; }
.swap-card { background: #fff; border-radius: 12px; padding: 12px; margin-bottom: 8px; box-shadow: 0 1px 3px rgba(0,0,0,.04); }
.swap-row { display: flex; align-items: center; gap: 8px; }
.swap-old, .swap-new { flex: 1; text-align: center; }
.swap-label { font-size: 11px; color: #94a3b8; }
.swap-name { font-size: 14px; font-weight: 600; margin: 2px 0; }
.swap-nut { font-size: 11px; color: #94a3b8; }
.swap-arrow { font-size: 18px; color: #3b82f6; }
.swap-tip { font-size: 12px; color: #10b981; margin-top: 8px; padding: 6px 8px; background: #f0fdf4; border-radius: 6px; }
.shop-cat { font-size: 13px; font-weight: 600; color: #3b82f6; padding: 6px 0 4px; }
</style>
