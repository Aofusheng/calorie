<template>
  <div class="alert-view">
    <!-- 日期选择与检查 -->
    <el-card shadow="hover">
      <el-row :gutter="16" align="middle">
        <el-col :span="6">
          <el-date-picker v-model="currentDate" type="date" value-format="YYYY-MM-DD" @change="loadAlerts" />
        </el-col>
        <el-col :span="6">
          <el-button type="danger" :loading="checking" @click="handleCheck">
            <el-icon><WarningFilled /></el-icon> 检查预警
          </el-button>
        </el-col>
        <el-col :span="12" style="text-align: right">
          <el-tag v-if="alerts.length > 0" :type="hasDanger ? 'danger' : 'warning'" size="large">
            发现 {{ alerts.length }} 项预警
          </el-tag>
          <el-tag v-else type="success" size="large">暂无预警</el-tag>
        </el-col>
      </el-row>
    </el-card>

    <!-- 预警列表 -->
    <el-card shadow="hover" style="margin-top: 16px">
      <template #header>
        <span>健康预警详情</span>
      </template>

      <div v-if="alerts.length === 0" style="text-align: center; padding: 40px">
        <el-icon :size="64" color="#67c23a"><SuccessFilled /></el-icon>
        <p style="color: #67c23a; margin-top: 12px">今日饮食健康，暂无预警 🎉</p>
      </div>

      <div v-for="alert in alerts" :key="alert.id" class="alert-item">
        <el-card
          shadow="hover"
          :class="['alert-card', alert.severity === 'danger' ? 'alert-danger' : 'alert-warning']"
        >
          <el-row :gutter="16" align="middle">
            <!-- 严重程度图标 -->
            <el-col :span="1">
              <el-icon :size="24" :color="alert.severity === 'danger' ? '#f56c6c' : '#e6a23c'">
                <WarningFilled />
              </el-icon>
            </el-col>

            <!-- 预警内容 -->
            <el-col :span="14">
              <div class="alert-message">{{ alert.message }}</div>
              <div class="alert-detail">
                实际: <b>{{ alert.current_value }}{{ unitMap[alert.nutrient_name] || '' }}</b>
                &nbsp;/&nbsp; 上限: {{ alert.threshold_value }}{{ unitMap[alert.nutrient_name] || '' }}
                &nbsp;
                <el-tag v-if="alert.alert_type === 'per_meal'" size="small" type="warning">单餐</el-tag>
                <el-tag v-else size="small" type="danger">全天</el-tag>
              </div>
              <div v-if="alert.suggestion" class="alert-suggestion">
                💡 {{ alert.suggestion }}
              </div>
            </el-col>

            <!-- 操作 -->
            <el-col :span="9" style="text-align: right">
              <el-tag :type="alert.severity === 'danger' ? 'danger' : 'warning'" size="small">
                {{ alert.severity === 'danger' ? '高风险' : '警告' }}
              </el-tag>

            </el-col>
          </el-row>
        </el-card>
      </div>
    </el-card>

    <!-- 今日营养速览 -->
    <el-card shadow="hover" style="margin-top: 16px">
      <template #header>今日营养素摄入速览</template>
      <el-row :gutter="16">
        <el-col :span="6" v-for="nut in nutrients" :key="nut.key">
          <el-card shadow="never">
            <div class="nutrient-name">{{ nut.label }}</div>
            <div class="nutrient-value" :style="{ color: nut.status === 'danger' ? '#f56c6c' : nut.status === 'warning' ? '#e6a23c' : '#67c23a' }">
              {{ nut.current }}<small>{{ nut.unit }}</small>
            </div>
            <div class="nutrient-limit">上限: {{ nut.max }}{{ nut.unit }}</div>
          </el-card>
        </el-col>
      </el-row>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { recommendApi, userApi } from '@/api'
import { Icons } from '@/config/icons'
import dayjs from 'dayjs'

const unitMap: Record<string, string> = {
  sodium: 'mg', fat: 'g', carbs: 'g',
}

// 用户个人目标
const userGoal = ref<any>({})

const currentDate = ref(dayjs().format('YYYY-MM-DD'))
const alerts = ref<any[]>([])
const checking = ref(false)

const hasDanger = computed(() => alerts.value.some(a => a.severity === 'danger'))

// 今日营养速览（从预警数据汇总）
const nutrients = ref<any[]>([])

const handleCheck = async () => {
  checking.value = true
  try {
    // 加载用户目标
    const goalRes = await userApi.getGoal() as any
    if (goalRes.success && goalRes.data) {
      userGoal.value = goalRes.data
    }

    const res = await recommendApi.checkAlerts(currentDate.value) as any
    alerts.value = res.data || []
    ElMessage.success(`检查完成，发现 ${alerts.value.length} 项预警`)

    // 汇总营养素数据（用个人目标作为上限）
    const g = userGoal.value
    const goalLimits: Record<string, number> = {
      sodium: 6000,
      fat: g.fat_g || 65,
      carbs: g.carbs_g || 300,
    }

    const nutMap: Record<string, any> = {
      sodium: { key: 'sodium', label: '钠', current: 0, max: goalLimits.sodium, unit: 'mg', status: 'success' },
      fat: { key: 'fat', label: '脂肪', current: 0, max: goalLimits.fat, unit: 'g', status: 'success' },
      carbs: { key: 'carbs', label: '碳水', current: 0, max: goalLimits.carbs, unit: 'g', status: 'success' },
    }

    // 从预警数据更新实际值
    for (const a of alerts.value) {
      if (nutMap[a.nutrient_name]) {
        nutMap[a.nutrient_name].current = Math.max(nutMap[a.nutrient_name].current, a.current_value)
        nutMap[a.nutrient_name].status = a.severity
      }
    }
    nutrients.value = Object.values(nutMap)
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.error || '检查失败')
  } finally {
    checking.value = false
  }
}

const nutrientLabel = (name: string) => {
  const map: Record<string, string> = {
    sodium: '钠', fat: '脂肪', carbs: '碳水',
  }
  return map[name] || name
}

const loadAlerts = async () => {
  try {
    const res = await recommendApi.getAlerts(currentDate.value) as any
    alerts.value = res.data || []
  } catch (e) { console.error(e) }
}

onMounted(() => {
  loadAlerts()
})
</script>

<style scoped>
.alert-item {
  margin: 8px 0;
}
.alert-card {
  border-left: 4px solid #e6a23c;
}
.alert-danger {
  border-left-color: #f56c6c;
}
.alert-warning {
  border-left-color: #e6a23c;
}
.alert-message {
  font-size: 14px;
  font-weight: bold;
  margin-bottom: 4px;
}
.alert-detail {
  font-size: 12px;
  color: #909399;
  margin-bottom: 4px;
}
.alert-suggestion {
  font-size: 12px;
  color: #67c23a;
  margin-top: 4px;
  padding: 4px 8px;
  background: #f0f9eb;
  border-radius: 4px;
  display: inline-block;
}
.nutrient-name {
  font-size: 13px;
  color: #909399;
  margin-bottom: 4px;
}
.nutrient-value {
  font-size: 22px;
  font-weight: bold;
}
.nutrient-value small {
  font-size: 12px;
  font-weight: normal;
}
.nutrient-limit {
  font-size: 11px;
  color: #909399;
  margin-top: 2px;
}
</style>
