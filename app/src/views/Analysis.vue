<template>
  <div class="page">
    <div class="page-header">
      <div style="position:relative;z-index:1">
        <div style="font-size:22px;font-weight:700">营养分析</div>
        <div style="font-size:13px;opacity:.8;margin-top:4px" @click="showCalendar = true">{{ dateLabel }}</div>
      </div>
    </div>
    <van-calendar v-model:show="showCalendar" @confirm="onDateConfirm" :min-date="minDate" :max-date="new Date()" />

    <!-- 实时概览 -->
    <div class="section-title">今日摄入概览</div>
    <div class="stat-grid">
      <div class="stat-item" v-for="item in ringData" :key="item.label">
        <div class="stat-label">{{ item.label }}</div>
        <div class="stat-val" :style="{color:item.color}">{{ item.current }}</div>
        <div style="font-size:10px;color:#94a3b8">/ {{ item.target }}</div>
      </div>
    </div>
    <!-- 饮食评分 -->
    <div class="section-title">饮食评分</div>
    <div class="card" style="display:flex;align-items:center;justify-content:space-between">
      <div>
        <div :style="{fontSize:'36px',fontWeight:'700',color: scoreColor}">{{ summary?.diet_score || 0 }}<span style="font-size:14px;font-weight:400;color:#94a3b8">/100</span></div>
      </div>
      <div style="font-size:13px;color:#64748b;max-width:180px;text-align:right">
        {{ summary?.score_comment || '暂无数据' }}
      </div>
    </div>
    <!-- 三餐供能分布 -->
    <div class="section-title">三餐供能分布</div>
    <div class="card">
      <div v-if="mealEnergy" v-for="m in mealEnergy.meal_distributions" :key="m.meal_type" style="margin-bottom:10px">
        <div style="display:flex;justify-content:space-between;font-size:13px;margin-bottom:4px">
          <span>{{ mealLabel(m.meal_type) }}</span>
          <span>{{ Number(m.calories).toFixed(1) }}kcal · {{ Number(m.ratio).toFixed(1) }}%</span>
        </div>
        <van-progress :percentage="m.ratio" :color="mealColors[m.meal_type]" :stroke-width="10" />
      </div>
      <div v-else style="text-align:center;padding:16px;color:#94a3b8;font-size:13px">暂无数据</div>
    </div>

    <!-- 宏量营养素 -->
    <div class="section-title">宏量营养素供能比</div>
    <div class="card">
      <div v-for="m in macroList" :key="m.label" style="margin-bottom:10px">
        <div style="display:flex;justify-content:space-between;font-size:13px;margin-bottom:4px">
          <span>{{ m.label }}</span>
<!--          <span :style="{color:m.color,fontWeight:'600'}">{{ m.val }}%</span>-->
        </div>
        <van-progress :percentage="m.pct" :color="m.color" :stroke-width="8" />
      </div>
    </div>

    <!-- 近7天趋势折线图 -->
    <div class="section-title">近7天趋势</div>
    <div class="card" style="padding:12px">
      <div style="display:flex;gap:12px;font-size:11px;margin-bottom:8px;flex-wrap:wrap">
        <span><span style="display:inline-block;width:12px;height:3px;background:#3b82f6;vertical-align:middle;margin-right:4px"></span>热量(kcal)</span>
        <span><span style="display:inline-block;width:12px;height:3px;background:#10b981;vertical-align:middle;margin-right:4px"></span>蛋白质(g)</span>
        <span><span style="display:inline-block;width:12px;height:3px;background:#f59e0b;vertical-align:middle;margin-right:4px"></span>脂肪(g)</span>
        <span><span style="display:inline-block;width:12px;height:3px;background:#ef4444;vertical-align:middle;margin-right:4px"></span>碳水(g)</span>
      </div>
      <svg :viewBox="`0 0 ${svgW} ${svgH}`" style="width:100%;height:200px">
        <!-- 网格线 -->
        <line v-for="i in 5" :key="'g'+i" :x1="padL" :y1="padT+(i-1)*(svgH-padT-padB)/4" :x2="svgW-padR" :y2="padT+(i-1)*(svgH-padT-padB)/4" stroke="#f1f5f9" stroke-width="1" />
        <!-- Y轴左侧 kcal -->
        <text :x="padL-4" :y="padT-4" text-anchor="end" font-size="9" fill="#3b82f6" font-weight="600">{{ yMaxCal }}</text>
        <text :x="padL-4" :y="padT+rowH*2" text-anchor="end" font-size="9" fill="#94a3b8">{{ Math.round(yMaxCal/2) }}</text>
        <text :x="padL-4" :y="svgH-padB+4" text-anchor="end" font-size="9" fill="#94a3b8">0</text>
        <text :x="padL-4" :y="padT+rowH*2-10" text-anchor="end" font-size="7" fill="#3b82f6">kcal</text>
        <!-- Y轴右侧 g -->
        <text :x="svgW-padR+4" :y="padT-4" font-size="9" fill="#10b981" font-weight="600">{{ yMaxG }}</text>
        <text :x="svgW-padR+4" :y="padT+rowH*2" font-size="9" fill="#94a3b8">{{ Math.round(yMaxG/2) }}</text>
        <text :x="svgW-padR+4" :y="svgH-padB+4" font-size="9" fill="#94a3b8">0</text>
        <text :x="svgW-padR+4" :y="padT+rowH*2-10" font-size="7" fill="#10b981">g</text>
        <!-- 目标虚线 -->
        <line :x1="padL" :y1="calY(goal.daily_calories||2000)" :x2="svgW-padR" :y2="calY(goal.daily_calories||2000)" stroke="#3b82f6" stroke-width="1.5" stroke-dasharray="5,3" opacity=".5" />
        <line :x1="padL" :y1="gY(goal.protein_g||60)" :x2="svgW-padR" :y2="gY(goal.protein_g||60)" stroke="#10b981" stroke-width="1.5" stroke-dasharray="5,3" opacity=".5" />
        <line :x1="padL" :y1="gY(goal.fat_g||55)" :x2="svgW-padR" :y2="gY(goal.fat_g||55)" stroke="#f59e0b" stroke-width="1.5" stroke-dasharray="5,3" opacity=".5" />
        <line :x1="padL" :y1="gY(goal.carbs_g||250)" :x2="svgW-padR" :y2="gY(goal.carbs_g||250)" stroke="#ef4444" stroke-width="1.5" stroke-dasharray="5,3" opacity=".5" />
        <!-- X轴 月/日 -->
        <text v-for="(d,i) in chartData" :key="'x'+i" :x="xPos(i)" :y="svgH-padB+12" text-anchor="middle" font-size="7" fill="#94a3b8">{{ (d.date||'').slice(0,10) }}</text>
        <!-- 线条 -->
        <polyline v-for="s in series" :key="s.key" :points="linePoints(s.key)" :stroke="s.color" stroke-width="2" fill="none" stroke-linejoin="round" />
        <!-- 数据点 -->
        <template v-for="(d,i) in chartData" :key="'pts'+i">
          <circle :cx="xPos(i)" :cy="calY(d.cal)" r="3.5" fill="#3b82f6" stroke="#fff" stroke-width="1.5" />
          <circle :cx="xPos(i)" :cy="gY(d.pro)" r="3" fill="#10b981" stroke="#fff" stroke-width="1.5" />
          <circle :cx="xPos(i)" :cy="gY(d.fat)" r="3" fill="#f59e0b" stroke="#fff" stroke-width="1.5" />
          <circle :cx="xPos(i)" :cy="gY(d.carb)" r="3" fill="#ef4444" stroke="#fff" stroke-width="1.5" />
        </template>
      </svg>
    </div>
    <div style="height:16px"></div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { analysisApi, userApi } from '@/api'
import { Icons } from '@/config/icons'
import dayjs from 'dayjs'

const currentDate = ref(dayjs().format('YYYY-MM-DD'))
const showCalendar = ref(false)
const minDate = new Date(2024, 0, 1)
const dateLabel = computed(() => {
  const d = dayjs(currentDate.value)
  const today = dayjs()
  if (d.format('YYYY-MM-DD') === today.format('YYYY-MM-DD')) return '今天 · ' + d.format('M月D日')
  return d.format('M月D日 ddd')
})
const summary = ref<any>(null)
const mealEnergy = ref<any>(null)
const trendData = ref<any[]>([])
const macroRatio = ref<any>(null)
const goal = reactive({ daily_calories: 2000, protein_g: 60, fat_g: 55, carbs_g: 250 })

// SVG 尺寸
const padL = 40, padR = 30, padT = 20, padB = 20
const svgW = 320, svgH = 200
const chartW = svgW - padL - padR
const rowH = (svgH - padT - padB) / 4

const chartData = computed(() => trendData.value.map((d: any) => ({
  date: d.record_date || '',
  cal: d.total_calories || 0,
  pro: d.total_protein || 0,
  fat: d.total_fat || 0,
  carb: d.total_carbs || 0,
})))

const yMaxCal = computed(() => {
  const max = Math.max(...chartData.value.map(d => d.cal), 1)
  return Math.ceil(max / 500) * 500
})
const yMaxG = computed(() => {
  const max = Math.max(...chartData.value.map(d => Math.max(d.pro, d.fat, d.carb)), 1)
  return Math.ceil(max / 50) * 50
})

const xPos = (i: number) => padL + (chartW / Math.max(chartData.value.length - 1, 1)) * i
const calY = (v: number) => padT + (svgH - padT - padB) * (1 - v / yMaxCal.value)
const gY = (v: number) => padT + (svgH - padT - padB) * (1 - v / yMaxG.value)

const series = [
  { key: 'cal', color: '#3b82f6' },
  { key: 'pro', color: '#10b981' },
  { key: 'fat', color: '#f59e0b' },
  { key: 'carb', color: '#ef4444' },
]

const linePoints = (key: string) => {
  const yFn = key === 'cal' ? calY : gY
  return chartData.value.map((d: any, i: number) => `${xPos(i)},${yFn(d[key])}`).join(' ')
}

const ringData = computed(() => {
  const s = summary.value; if (!s) return []
  const g = goal
  return [
    { label: Icons.fire + '热量', current: (s.total_calories||0).toFixed(1), target: (g.daily_calories||2000)+'kcal', color: '#3b82f6' },
    { label: Icons.muscle + '蛋白质', current: (s.total_protein||0).toFixed(1), target: (g.protein_g||60)+'g', color: '#10b981' },
    { label: Icons.butter + '脂肪', current: (s.total_fat||0).toFixed(1), target: (g.fat_g||55)+'g', color: '#f59e0b' },
    { label: Icons.grain + '碳水', current: (s.total_carbs||0).toFixed(1), target: (g.carbs_g||250)+'g', color: '#ef4444' },
  ]
})

const scoreColor = computed(() => {
  const s = summary.value?.diet_score || 0
  return s >= 80 ? '#10b981' : s >= 60 ? '#f59e0b' : '#ef4444'
})

const macroList = computed(() => {
  if (!macroRatio.value) return []
  return [
    { label: '蛋白质', val: Number(macroRatio.value.protein_ratio).toFixed(1), pct: macroRatio.value.protein_ratio, color: '#10b981' },
    { label: '脂肪', val: Number(macroRatio.value.fat_ratio).toFixed(1), pct: macroRatio.value.fat_ratio, color: '#f59e0b' },
    { label: '碳水', val: Number(macroRatio.value.carbs_ratio).toFixed(1), pct: macroRatio.value.carbs_ratio, color: '#ef4444' },
  ]
})

const mealLabel = (t: string) => {
  const map: Record<string, string> = { breakfast: '早餐', lunch: '午餐', dinner: '晚餐' }
  return map[t] || t
}
const mealColors: Record<string, string> = { breakfast: '#3b82f6', lunch: '#f59e0b', dinner: '#ef4444' }

const loadData = async () => {
  try {
    const gr: any = await userApi.getGoal()
    if (gr.data?.daily_calories) Object.assign(goal, gr.data)
    const [s, me, mr, tr] = await Promise.all([
      analysisApi.getDailySummary(currentDate.value),
      analysisApi.getMealEnergy(currentDate.value),
      analysisApi.getMacroRatio(currentDate.value),
      analysisApi.getTrend(dayjs(currentDate.value).subtract(6,'day').format('YYYY-MM-DD'), currentDate.value),
    ]) as any[]
    summary.value = s.data; mealEnergy.value = me.data; macroRatio.value = mr.data; trendData.value = tr.data || []
  } catch (e) { console.error(e) }
}

const onDateConfirm = (date: Date) => {
  currentDate.value = dayjs(date).format('YYYY-MM-DD')
  showCalendar.value = false
  loadData()
}

onMounted(loadData)
</script>
