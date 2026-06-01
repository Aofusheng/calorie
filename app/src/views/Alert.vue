<template>
  <div class="page">
    <div class="page-header">
      <div style="position:relative;z-index:1">
        <div style="font-size:22px;font-weight:700">健康预警</div>
        <div style="font-size:13px;opacity:.8;margin-top:2px" @click="showCalendar = true">{{ dateLabel }}</div>
      </div>
    </div>
    <van-calendar v-model:show="showCalendar" @confirm="onDateConfirm" :min-date="minDate" :max-date="new Date()" />

    <!-- 营养速览 -->
    <div class="section-title">今日营养素</div>
    <div class="stat-grid">
      <div v-for="n in nutrients" :key="n.key" class="stat-item">
        <div class="stat-label">{{ n.label }}</div>
        <div class="stat-val" :style="{color: n.status==='danger'?'#ef4444':n.status==='warning'?'#f59e0b':'#10b981'}">{{ n.current }}</div>
        <div style="font-size:10px;color:#94a3b8">/ {{ n.max }}{{ n.unit }}</div>
      </div>
    </div>

    <!-- 预警列表 -->
    <div class="section-title">预警详情</div>
    <div v-if="alerts.length===0" style="text-align:center;padding:40px 0;color:#94a3b8">
      <van-icon name="success" size="48" color="#10b981" />
      <p style="margin:8px 0;font-size:13px">饮食健康，暂无预警 {{ Icons.celebration }}</p>
    </div>
    <div style="padding:0 12px">
      <div v-for="a in alerts" :key="a.id" class="card" :style="{borderLeft:`4px solid ${a.severity==='danger'?'#ef4444':'#f59e0b'}`, marginBottom:'8px'}">
        <div style="display:flex;align-items:start;gap:8px">
          <van-icon :name="a.severity==='danger'?'warning':'info-o'" :color="a.severity==='danger'?'#ef4444':'#f59e0b'" size="18" style="margin-top:2px" />
          <div style="flex:1">
            <div style="font-size:13px;font-weight:500">{{ a.message }}</div>
            <div style="font-size:11px;color:#94a3b8;margin-top:4px">实际 {{ a.current_value }} / 上限 {{ a.threshold_value }}</div>
            <div v-if="a.suggestion" style="font-size:12px;color:#10b981;margin-top:6px;padding:6px 8px;background:#f0fdf4;border-radius:8px">{{ Icons.bulb }} {{ a.suggestion }}</div>
          </div>
          <van-tag :type="a.severity==='danger'?'danger':'warning'" size="small">{{ a.severity==='danger'?'高风险':'注意' }}</van-tag>
        </div>
      </div>
    </div>
    <div style="height:16px"></div>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { showToast } from 'vant'
import { recommendApi, userApi } from '@/api'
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
const alerts = ref<any[]>([])
const nutrients = ref<any[]>([])

const onDateConfirm = (date: Date) => {
  currentDate.value = dayjs(date).format('YYYY-MM-DD')
  showCalendar.value = false
  handleCheck()
}

const handleCheck = async () => {
  try {
    const gr: any = await userApi.getGoal()
    const g = gr.data || {}
    const limits: Record<string, number> = { sodium: 2000, protein: g.protein_g || 60, fat: g.fat_g || 65, carbs: g.carbs_g || 300 }
    const res: any = await recommendApi.checkAlerts(currentDate.value)
    alerts.value = res.data || []
    const map: any = { sodium: { label: '钠' + Icons.salt, unit: 'mg' }, protein: { label: '蛋白质' + Icons.muscle, unit: 'g' }, fat: { label: '脂肪' + Icons.butter, unit: 'g' }, carbs: { label: '碳水' + Icons.grain, unit: 'g' } }
    const nuts: any = {}
    for (const [k, v] of Object.entries(limits)) nuts[k] = { key: k, label: map[k]?.label || k, current: 0, max: v, unit: map[k]?.unit || '', status: 'success' }
    for (const a of alerts.value) { if (nuts[a.nutrient_name]) { nuts[a.nutrient_name].current = Math.max(nuts[a.nutrient_name].current, a.current_value); nuts[a.nutrient_name].status = a.severity } }
    nutrients.value = Object.values(nuts)
    showToast(alerts.value.length ? `发现 ${alerts.value.length} 项预警` : '饮食健康')
  } catch (e: any) { console.error(e) }
}

onMounted(handleCheck)
</script>
