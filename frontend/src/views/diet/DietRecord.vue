<template>
  <div class="diet-record">
    <!-- 日期选择 & 新增记录 -->
    <el-card shadow="hover">
      <el-row :gutter="16" align="middle">
        <el-col :span="6">
          <el-date-picker v-model="currentDate" type="date" value-format="YYYY-MM-DD" @change="loadRecords" />
        </el-col>
        <el-col :span="6">
          <el-radio-group v-model="selectedMeal" @change="loadRecords">
            <el-radio-button value="breakfast">早餐</el-radio-button>
            <el-radio-button value="lunch">午餐</el-radio-button>
            <el-radio-button value="dinner">晚餐</el-radio-button>

          </el-radio-group>
        </el-col>
        <el-col :span="6" :offset="6" style="text-align: right">
          <el-button type="primary" @click="showAddDialog = true">
            <el-icon><Plus /></el-icon> 添加记录
          </el-button>
        </el-col>
      </el-row>
    </el-card>

    <!-- 每日汇总卡片 -->
    <el-row :gutter="16" style="margin-top: 16px">
      <el-col :span="6" v-for="stat in dailyStats" :key="stat.label">
        <el-card shadow="hover" :body-style="{ padding: '16px' }">
          <div class="stat-item">
            <div class="stat-label">{{ stat.label }}</div>
            <div class="stat-value" :class="stat.color">{{ stat.value }}</div>
            <div class="stat-target">目标: {{ stat.target }}</div>
          </div>
        </el-card>
      </el-col>
    </el-row>

    <!-- 记录列表 -->
    <el-card shadow="hover" style="margin-top: 16px">
      <template #header>
        <span>饮食记录 - {{ mealTypeMap[selectedMeal] }}</span>
      </template>
      <el-table :data="records" stripe style="width: 100%">
        <el-table-column prop="meal_type" label="餐次" width="80">
          <template #default="{ row }">
            <el-tag size="small">{{ mealTypeMap[row.meal_type] }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="record_time" label="时间" width="80" />
        <el-table-column label="食物" min-width="200">
          <template #default="{ row }">
            <div v-for="item in row.items" :key="item.id" class="food-item">
              {{ item.food_name }}
              <span class="food-weight">{{ item.serving_weight ? item.serving_weight + 'g' : '' }}</span>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="热量" width="80">
          <template #default="{ row }">
            {{ row.items?.reduce((s: number, i: any) => s + (i.calories_kcal || 0), 0).toFixed(0) }} kcal
          </template>
        </el-table-column>
        <el-table-column label="蛋白质" width="70">
          <template #default="{ row }">
            {{ row.items?.reduce((s: number, i: any) => s + (i.protein_g || 0), 0).toFixed(1) }}g
          </template>
        </el-table-column>
        <el-table-column label="脂肪" width="60">
          <template #default="{ row }">
            {{ row.items?.reduce((s: number, i: any) => s + (i.fat_g || 0), 0).toFixed(1) }}g
          </template>
        </el-table-column>
        <el-table-column label="碳水" width="60">
          <template #default="{ row }">
            {{ row.items?.reduce((s: number, i: any) => s + (i.carbs_g || 0), 0).toFixed(1) }}g
          </template>
        </el-table-column>
        <el-table-column prop="input_method" label="录入方式" width="100">
          <template #default="{ row }">
            <el-tag size="small" type="info">{{ inputMethodMap[row.input_method] }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="80">
          <template #default="{ row }">
            <el-button type="danger" size="small" text @click="handleDelete(row.id)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <el-empty v-if="records.length === 0" description="暂无记录" />
    </el-card>

    <!-- 添加记录对话框 -->
    <el-dialog v-model="showAddDialog" title="添加饮食记录" width="600px">
      <el-form :model="newRecord" label-width="80px">
        <el-form-item label="食物名称">
          <el-select v-model="newRecord.food_item_id" filterable placeholder="搜索食物..." style="width: 100%">
            <el-option v-for="food in foodOptions" :key="food.id" :label="food.name" :value="food.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="份量"><el-input-number v-model="newRecord.serving_weight" :min="10" :max="1000" /> g</el-form-item>
        <el-form-item label="餐次">
          <el-select v-model="newRecord.meal_type">
            <el-option value="breakfast" label="早餐" />
            <el-option value="lunch" label="午餐" />
            <el-option value="dinner" label="晚餐" />

          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAddDialog = false">取消</el-button>
        <el-button type="primary" @click="handleAddRecord">提交</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'
import { dietApi, userApi } from '@/api'
import dayjs from 'dayjs'

const mealTypeMap: Record<string, string> = { breakfast: '早餐', lunch: '午餐', dinner: '晚餐' }
const inputMethodMap: Record<string, string> = { image: '图片', voice: '语音', barcode: '扫码', manual: '手动', ai_suggest: 'AI' }

const currentDate = ref(dayjs().format('YYYY-MM-DD'))
const selectedMeal = ref('breakfast')
const records = ref<any[]>([])
const showAddDialog = ref(false)
const foodOptions = ref<any[]>([])

const dailyStats = reactive([
  { label: '热量', value: '0 kcal', target: '2000 kcal', color: '' },
  { label: '蛋白质', value: '0 g', target: '60 g', color: '' },
  { label: '脂肪', value: '0 g', target: '55 g', color: '' },
  { label: '碳水', value: '0 g', target: '250 g', color: '' },
])

const newRecord = reactive({
  food_item_id: '',
  serving_weight: 100,
  meal_type: 'breakfast',
})

onMounted(async () => {
  // 加载用户目标，更新每日基准
  try {
    const goalRes = await userApi.getGoal() as any
    const g = goalRes.data
    if (g?.daily_calories) {
      dailyStats[0].target = g.daily_calories + ' kcal'
      dailyStats[1].target = (g.protein_g || 60) + ' g'
      dailyStats[2].target = (g.fat_g || 55) + ' g'
      dailyStats[3].target = (g.carbs_g || 250) + ' g'
    }
  } catch (e) { console.warn(e) }

  loadRecords()
})

const loadRecords = async () => {
  try {
    const res = await dietApi.getRecordsByDate(currentDate.value) as any
    const allRecords: any[] = res.data || []

    // 按餐次过滤显示
    records.value = allRecords.filter((r: any) => r.meal_type === selectedMeal.value)

    // 计算全日营养汇总
    let cal = 0, pro = 0, fat = 0, carb = 0
    for (const r of allRecords) {
      for (const item of (r.items || [])) {
        cal += item.calories_kcal || 0
        pro += item.protein_g || 0
        fat += item.fat_g || 0
        carb += item.carbs_g || 0
      }
    }
    dailyStats[0].value = cal.toFixed(0) + ' kcal'
    dailyStats[1].value = pro.toFixed(1) + ' g'
    dailyStats[2].value = fat.toFixed(1) + ' g'
    dailyStats[3].value = carb.toFixed(1) + ' g'
  } catch (e) { console.error(e) }
}

// 打开添加对话框时加载食物列表，并默认选中当前餐次
watch(() => showAddDialog.value, async (val) => {
  if (val) {
    newRecord.meal_type = selectedMeal.value
    try {
      const res = await dietApi.getFoods() as any
      foodOptions.value = res.data || []
    } catch (e) { console.error(e) }
  }
})

const handleDelete = async (id: string) => {
  await dietApi.deleteRecord(id)
  ElMessage.success('删除成功')
  loadRecords()
}

const handleAddRecord = async () => {
  // 从 foodOptions 中查找选中的食物名称
  const selectedFood = foodOptions.value.find((f: any) => f.id === newRecord.food_item_id)
  const foodName = selectedFood?.name || '未知食物'

  const data = {
    record_date: currentDate.value,
    meal_type: newRecord.meal_type,
    items: [{
      food_item_id: newRecord.food_item_id,
      food_name: foodName,
      quantity: 1,
      unit: '份',
      serving_weight: newRecord.serving_weight,
    }],
  }
  const res = await dietApi.createRecord(data) as any
  if (res.success) {
    ElMessage.success('添加成功')
    showAddDialog.value = false
    loadRecords()
  }
}
</script>

<style scoped>
.food-item {
  padding: 2px 0;
}
.stat-item {
  text-align: center;
}
.stat-label {
  font-size: 13px;
  color: #909399;
}
.stat-value {
  font-size: 24px;
  font-weight: bold;
  margin: 8px 0;
}
.stat-target {
  font-size: 12px;
  color: #909399;
}
</style>
