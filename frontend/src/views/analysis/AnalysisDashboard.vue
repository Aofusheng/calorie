<template>
  <div class="analysis-dashboard">
    <!-- 日期选择 -->
    <el-card shadow="hover">
      <el-date-picker v-model="currentDate" type="date" value-format="YYYY-MM-DD" @change="loadAnalysis" />
    </el-card>

    <el-row :gutter="16" style="margin-top: 16px">
      <!-- 实时概览 - 环形进度 -->
      <el-col :span="8">
        <el-card shadow="hover">
          <template #header>今日摄入概览</template>
          <div v-if="summary" class="ring-charts">
            <div v-for="item in ringData" :key="item.label" class="ring-item">
              <div class="ring-label">{{ item.label }}</div>
              <el-progress type="dashboard" :percentage="item.percentage" :color="item.color" :width="100">
                <template #default>{{ item.current }}/{{ item.target }}</template>
              </el-progress>
            </div>
          </div>
          <el-empty v-else description="暂无数据" />
        </el-card>
      </el-col>

      <!-- 三餐供能比 -->
      <el-col :span="8">
        <el-card shadow="hover">
          <template #header>三餐供能分布</template>
          <div v-if="mealEnergy" class="meal-chart">
            <div v-for="meal in mealEnergy.meal_distributions" :key="meal.meal_type" class="meal-bar-item">
              <div class="meal-label">{{ mealTypeMap[meal.meal_type] }}</div>
              <el-progress :percentage="meal.ratio" :color="mealColors[meal.meal_type]" />
              <div class="meal-value">{{ meal.calories }} kcal</div>
            </div>
          </div>
          <el-empty v-else description="暂无数据" />
        </el-card>
      </el-col>

      <!-- 宏量营养素供能比 -->
      <el-col :span="8">
        <el-card shadow="hover">
          <template #header>宏量营养素供能比</template>
          <div v-if="macroRatio" class="macro-chart">
            <div class="macro-rings">
              <div class="single-ring">
                <el-progress type="dashboard" :percentage="macroRatio.protein_ratio" color="#67c23a" :width="80">
                  蛋白质
                </el-progress>
                <div>{{ Number(macroRatio.protein_ratio).toFixed(2) }}%</div>
              </div>
              <div class="single-ring">
                <el-progress type="dashboard" :percentage="macroRatio.fat_ratio" color="#e6a23c" :width="80">
                  脂肪
                </el-progress>
                <div>{{ Number(macroRatio.fat_ratio).toFixed(2) }}%</div>
              </div>
              <div class="single-ring">
                <el-progress type="dashboard" :percentage="macroRatio.carbs_ratio" color="#409eff" :width="80">
                  碳水
                </el-progress>
                <div>{{ Number(macroRatio.carbs_ratio).toFixed(2) }}%</div>
              </div>
            </div>
            <el-divider />
            <div class="recommend-tip">推荐比例: 蛋白质25% / 脂肪25% / 碳水50%</div>
          </div>
          <el-empty v-else description="暂无数据" />
        </el-card>
      </el-col>
    </el-row>

    <!-- 饮食评分 & 历史趋势 -->
    <el-row :gutter="16" style="margin-top: 16px">
      <el-col :span="8">
        <el-card shadow="hover">
          <template #header>
            <span>饮食评分</span>
            <el-tag v-if="summary?.diet_score" :type="scoreType" style="float: right">
              {{ summary.diet_score }} 分
            </el-tag>
          </template>
          <div v-if="summary" class="score-section">
            <el-progress type="circle" :percentage="summary.diet_score || 0" :status="scoreStatus" :width="120">
              <template #default>{{ summary.diet_score || 0 }}分</template>
            </el-progress>
            <p style="margin-top: 12px">{{ summary.score_comment }}</p>
          </div>
          <el-empty v-else description="暂无评分" />
        </el-card>
      </el-col>
      <el-col :span="16">
        <el-card shadow="hover">
          <template #header>历史趋势 (周) — 实线=实际 / 虚线=目标</template>
          <div ref="trendChartRef" style="width: 100%; height: 330px"></div>
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup lang="ts">
import { computed, nextTick, onMounted, reactive, ref, watch } from 'vue'
import * as echarts from 'echarts'
import { analysisApi, userApi } from '@/api'
import dayjs from 'dayjs'

const mealTypeMap: Record<string, string> = { breakfast: '早餐', lunch: '午餐', dinner: '晚餐' }
const mealColors: Record<string, string> = { breakfast: '#67c23a', lunch: '#409eff', dinner: '#e6a23c' }

const currentDate = ref(dayjs().format('YYYY-MM-DD'))
const summary = ref<any>(null)
const mealEnergy = ref<any>(null)
const macroRatio = ref<any>(null)
const trendData = ref<any[]>([])

// 折线图
const trendChartRef = ref<HTMLDivElement>()
let trendChart: echarts.ECharts | null = null

// 用户目标基准（动态）
const goal = reactive({ daily_calories: 2000, protein_g: 60, fat_g: 55, carbs_g: 250 })

const ringData = computed(() => {
  if (!summary.value) return []
  const s = summary.value
  const cal = goal.daily_calories || 2000
  const pro = goal.protein_g || 60
  const fat = goal.fat_g || 55
  const carb = goal.carbs_g || 250
  return [
    { label: '热量', current: Math.round(s.total_calories || 0), target: cal + 'kcal', percentage: Math.min(100, (s.total_calories || 0) / cal * 100), color: '#409eff' },
    { label: '蛋白质', current: Math.round(s.total_protein || 0), target: pro + 'g', percentage: Math.min(100, (s.total_protein || 0) / pro * 100), color: '#67c23a' },
    { label: '脂肪', current: Math.round(s.total_fat || 0), target: fat + 'g', percentage: Math.min(100, (s.total_fat || 0) / fat * 100), color: '#e6a23c' },
    { label: '碳水', current: Math.round(s.total_carbs || 0), target: carb + 'g', percentage: Math.min(100, (s.total_carbs || 0) / carb * 100), color: '#f56c6c' },
  ]
})

const scoreType = computed(() => {
  const score = summary.value?.diet_score || 0
  return score >= 80 ? 'success' : score >= 60 ? 'warning' : 'danger'
})
const scoreStatus = computed(() => {
  const score = summary.value?.diet_score || 0
  return score >= 80 ? 'success' : score >= 60 ? 'warning' : 'exception'
})

onMounted(async () => {
  // 加载用户目标，动态更新基准
  try {
    const goalRes = await userApi.getGoal() as any
    const g = goalRes.data
    if (g?.daily_calories) {
      goal.daily_calories = g.daily_calories
      goal.protein_g = g.protein_g || 60
      goal.fat_g = g.fat_g || 55
      goal.carbs_g = g.carbs_g || 250
    }
  } catch (e) { console.warn(e) }

  loadAnalysis()
})

const loadAnalysis = async () => {
  try {
    const [summaryRes, mealRes, macroRes] = await Promise.all([
      analysisApi.getDailySummary(currentDate.value),
      analysisApi.getMealEnergy(currentDate.value),
      analysisApi.getMacroRatio(currentDate.value),
    ])
    summary.value = (summaryRes as any).data
    mealEnergy.value = (mealRes as any).data
    macroRatio.value = (macroRes as any).data

    // 加载近7天趋势
    const start = dayjs(currentDate.value).subtract(6, 'day').format('YYYY-MM-DD')
    const trendRes = await analysisApi.getTrend(start, currentDate.value)
    trendData.value = (trendRes as any).data || []
  } catch (e) { console.error(e) }
}

// 绘制折线图
const drawTrendChart = () => {
  if (!trendChartRef.value) return
  if (!trendChart) {
    trendChart = echarts.init(trendChartRef.value)
  }

  const days = trendData.value.map((d: any) => (d.record_date || '').slice(5))
  const actualCal = trendData.value.map((d: any) => Math.round(d.total_calories || 0))
  const actualPro = trendData.value.map((d: any) => Math.round((d.total_protein || 0) * 10) / 10)
  const actualFat = trendData.value.map((d: any) => Math.round((d.total_fat || 0) * 10) / 10)
  const actualCarb = trendData.value.map((d: any) => Math.round((d.total_carbs || 0) * 10) / 10)

  const calTarget = goal.daily_calories || 2000
  const proTarget = goal.protein_g || 60
  const fatTarget = goal.fat_g || 55
  const carbTarget = goal.carbs_g || 250

  // 计算最大值用于 Y 轴范围
  const maxCal = Math.max(...actualCal, calTarget) * 1.2
  const maxG = Math.max(...actualPro, ...actualFat, ...actualCarb, proTarget, fatTarget, carbTarget) * 1.5

  const option = {
    tooltip: { trigger: 'axis' },
    legend: {
      data: ['热量(实际)', '蛋白质(实际)', '脂肪(实际)', '碳水(实际)',
             '热量目标', '蛋白质目标', '脂肪目标', '碳水目标'],
      top: 0,
      textStyle: { fontSize: 10 },
      itemWidth: 14,
      itemHeight: 8,
    },
    grid: { left: 55, right: 45, top: 40, bottom: 30 },
    xAxis: {
      type: 'category',
      data: days,
      axisLabel: { fontSize: 11 },
    },
    yAxis: [
      {
        type: 'value', min: 0, max: maxCal,
        name: 'kcal', nameTextStyle: { color: '#3b82f6', fontSize: 10 },
        axisLabel: { color: '#3b82f6', fontSize: 10 },
        splitLine: { lineStyle: { color: '#f1f5f9' } },
      },
      {
        type: 'value', min: 0, max: maxG,
        name: 'g', nameTextStyle: { color: '#10b981', fontSize: 10 },
        axisLabel: { color: '#10b981', fontSize: 10 },
        splitLine: { show: false },
      },
    ],
    series: [
      { name: '热量(实际)', type: 'line', data: actualCal, yAxisIndex: 0,
        color: '#3b82f6', smooth: true, symbol: 'circle', symbolSize: 6 },
      { name: '蛋白质(实际)', type: 'line', data: actualPro, yAxisIndex: 1,
        color: '#10b981', smooth: true, symbol: 'diamond', symbolSize: 6 },
      { name: '脂肪(实际)', type: 'line', data: actualFat, yAxisIndex: 1,
        color: '#f59e0b', smooth: true, symbol: 'triangle', symbolSize: 6 },
      { name: '碳水(实际)', type: 'line', data: actualCarb, yAxisIndex: 1,
        color: '#ef4444', smooth: true, symbol: 'rect', symbolSize: 6 },
      { name: '热量目标', type: 'line', yAxisIndex: 0,
        data: days.map(() => calTarget),
        color: '#3b82f6', lineStyle: { type: 'dashed', width: 1 }, symbol: 'none' },
      { name: '蛋白质目标', type: 'line', yAxisIndex: 1,
        data: days.map(() => proTarget),
        color: '#10b981', lineStyle: { type: 'dashed', width: 1 }, symbol: 'none' },
      { name: '脂肪目标', type: 'line', yAxisIndex: 1,
        data: days.map(() => fatTarget),
        color: '#f59e0b', lineStyle: { type: 'dashed', width: 1 }, symbol: 'none' },
      { name: '碳水目标', type: 'line', yAxisIndex: 1,
        data: days.map(() => carbTarget),
        color: '#ef4444', lineStyle: { type: 'dashed', width: 1 }, symbol: 'none' },
    ],
  }

  trendChart.setOption(option, true)
  trendChart.resize()
}

// 趋势数据或目标变化时重绘
watch([trendData, goal], () => {
  nextTick(() => drawTrendChart())
}, { deep: true })

// 窗口大小变化时重绘
window.addEventListener('resize', () => trendChart?.resize())
</script>

<style scoped>
.ring-charts {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-around;
}
.ring-item {
  text-align: center;
  margin: 8px;
}
.ring-label {
  margin-bottom: 8px;
  font-size: 14px;
  color: #606266;
}
.meal-bar-item {
  margin: 12px 0;
}
.meal-label {
  margin-bottom: 4px;
}
.meal-value {
  text-align: right;
  color: #909399;
  font-size: 12px;
}
.macro-rings {
  display: flex;
  justify-content: space-around;
}
.single-ring {
  text-align: center;
}
.macro-chart .recommend-tip {
  text-align: center;
  color: #909399;
  font-size: 12px;
}
.score-section {
  text-align: center;
  padding: 20px 0;
}

</style>
