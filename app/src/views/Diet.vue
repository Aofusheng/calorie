<template>
  <div class="page">
    <!-- 头部 -->
    <div class="page-header">
      <div style="display:flex;align-items:center;justify-content:space-between;position:relative;z-index:1">
        <div>
          <div style="font-size:22px;font-weight:700">饮食记录</div>
          <div style="font-size:13px;opacity:.8;margin-top:2px" @click="showCalendar = true">{{ dateLabel }}</div>
        </div>
        <div class="add-btn" @click="showAdd = true">+</div>
      </div>
    </div>
    <van-calendar v-model:show="showCalendar" @confirm="onDateConfirm" :min-date="minDate" :max-date="new Date()" />

    <!-- 每日汇总 -->
    <div class="stat-grid">
      <div class="stat-item" v-for="s in stats" :key="s.label">
        <div class="stat-label">{{ s.label }}</div>
        <div class="stat-val" :style="{color:s.color}">{{ s.val }}</div>
      </div>
    </div>

    <!-- 餐次标签 -->
    <div class="meal-tabs">
      <van-tabs v-model:active="mealTab" @change="loadData" color="#3b82f6" line-width="20">
        <van-tab title="早餐" name="breakfast" />
        <van-tab title="午餐" name="lunch" />
        <van-tab title="晚餐" name="dinner" />
      </van-tabs>
    </div>

    <!-- 当前餐次气泡小计 -->
    <div v-if="records.length > 0" class="bubble-wrap">
      <div class="bubble">
        <div class="bubble-arrow" :style="{ left: arrowPos }"></div>
        <div class="bubble-title">{{ mealTabLabel }} · 本餐营养</div>
        <div class="bubble-grid">
          <div class="bubble-item"><span class="bub-icon">{{ Icons.fire }}</span><span class="bub-val">{{ mealStats.cal }}</span><span class="bub-unit">kcal</span></div>
          <div class="bubble-item"><span class="bub-icon">{{ Icons.muscle }}</span><span class="bub-val">{{ mealStats.pro }}</span><span class="bub-unit">g</span></div>
          <div class="bubble-item"><span class="bub-icon">{{ Icons.butter }}</span><span class="bub-val">{{ mealStats.fat }}</span><span class="bub-unit">g</span></div>
          <div class="bubble-item"><span class="bub-icon">{{ Icons.grain }}</span><span class="bub-val">{{ mealStats.carb }}</span><span class="bub-unit">g</span></div>
        </div>
      </div>
    </div>

    <!-- 记录列表 -->
    <div style="padding:0 12px;margin-top:8px">
      <div v-if="records.length===0" style="text-align:center;padding:40px 0;color:#94a3b8">
        <van-icon name="notes-o" size="48" color="#cbd5e1" />
        <p style="margin:8px 0 0;font-size:13px">暂无记录</p>
      </div>
      <div v-for="r in records" :key="r.id" class="card" style="padding:10px 14px;margin-bottom:8px">
        <div v-for="item in r.items" :key="item.id" style="padding:6px 0;border-bottom:1px solid #f1f5f9">
          <div style="display:flex;justify-content:space-between;align-items:center">
            <div>
              <span style="font-weight:500;font-size:14px">{{ item.food_name }}</span>
              <span style="font-size:12px;color:#94a3b8;margin-left:6px">{{ item.serving_weight ? item.serving_weight+'g' : '' }}</span>
            </div>
            <van-icon name="delete" color="#ef4444" size="16" @click="handleDelete(r.id)" />
          </div>
          <div style="display:flex;gap:12px;margin-top:4px;font-size:12px;color:#64748b">
            <span>{{ Icons.fire }}{{ Math.round(item.calories_kcal||0) }}kcal</span>
            <span>{{ Icons.muscle }}{{ (item.protein_g||0).toFixed(1) }}g</span>
            <span>{{ Icons.butter }}{{ (item.fat_g||0).toFixed(1) }}g</span>
            <span>{{ Icons.grain }}{{ (item.carbs_g||0).toFixed(1) }}g</span>
          </div>
        </div>
      </div>

    </div>

    <!-- 添加记录 -->
    <van-action-sheet v-model:show="showAdd" title="添加记录" closeable>
      <van-form @submit="handleAdd" style="padding:16px">
        <van-field label="食物" is-link readonly @click="openPicker">
          <template #input>
            <span :style="{color: form.food_name ? '#333' : '#c8c9cc'}">{{ form.food_name || '点击选择食物' }}</span>
          </template>
        </van-field>
        <van-field v-model="form.serving_weight" label="份量" type="number" placeholder="克(g)" suffix="g" />
        <van-field label="餐次">
          <template #input>
            <van-radio-group v-model="form.meal_type" direction="horizontal">
              <van-radio name="breakfast">早餐</van-radio>
              <van-radio name="lunch">午餐</van-radio>
              <van-radio name="dinner">晚餐</van-radio>
            </van-radio-group>
          </template>
        </van-field>
        <div style="margin:20px 0"><van-button round block type="primary" native-type="submit" style="border-radius:22px;height:44px">提交</van-button></div>
      </van-form>
    </van-action-sheet>

    <!-- 食物选择器 -->
    <van-action-sheet v-model:show="showPicker" title="选择食物" closeable>
      <van-search v-model="foodSearch" placeholder="输入关键字过滤..." @input="filterFoods" />
      <div style="max-height:350px;overflow-y:auto">
        <van-cell v-for="f in filteredFoods" :key="f.id" @click="onFoodPick(f)">
          <template #title>
            <span style="font-weight:500">{{ f.name }}</span>
          </template>
          <template #label>
            <span style="font-size:11px;color:#94a3b8">{{ Math.round(f.calories_kcal||0) }}kcal · P{{ (f.protein_g||0).toFixed(1) }} · F{{ (f.fat_g||0).toFixed(1) }} · C{{ (f.carbs_g||0).toFixed(1) }}</span>
          </template>
        </van-cell>
        <div v-if="filteredFoods.length===0" style="text-align:center;padding:30px;color:#94a3b8">无匹配食物</div>
      </div>
    </van-action-sheet>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { showSuccessToast, showToast } from 'vant'
import { dietApi } from '@/api'
import { Icons } from '@/config/icons'
import dayjs from 'dayjs'

const selectedDate = ref(dayjs().format('YYYY-MM-DD'))
const showCalendar = ref(false)
const minDate = new Date(2024, 0, 1)
const dateLabel = computed(() => {
  const d = dayjs(selectedDate.value)
  const today = dayjs()
  if (d.format('YYYY-MM-DD') === today.format('YYYY-MM-DD')) return '今天 · ' + d.format('M月D日')
  return d.format('M月D日 ddd')
})
const mealTab = ref('breakfast')
const records = ref<any[]>([])
const showAdd = ref(false)
const showPicker = ref(false)
const foodSearch = ref('')
const allFoods = ref<any[]>([])

const form = reactive({ food_item_id: '', food_name: '', serving_weight: 100, meal_type: 'lunch' })

const stats = ref([
  { label: '热量', val: '0', color: '#3b82f6' },
  { label: '蛋白质', val: '0', color: '#10b981' },
  { label: '脂肪', val: '0', color: '#f59e0b' },
  { label: '碳水', val: '0', color: '#ef4444' },
])

// 当前餐次汇总
const arrowPos = computed(() => {
  const map: Record<string, string> = { breakfast: '17%', lunch: '50%', dinner: '83%' }
  return map[mealTab.value] || '17%'
})
const mealTabLabel = computed(() => {
  const map: Record<string, string> = { breakfast: '早餐', lunch: '午餐', dinner: '晚餐' }
  return map[mealTab.value] || mealTab.value
})
const mealStats = computed(() => {
  let cal = 0, pro = 0, fat = 0, carb = 0
  for (const r of records.value) {
    for (const i of (r.items || [])) {
      cal += i.calories_kcal || 0
      pro += i.protein_g || 0
      fat += i.fat_g || 0
      carb += i.carbs_g || 0
    }
  }
  return { cal: Math.round(cal), pro: pro.toFixed(1), fat: fat.toFixed(1), carb: carb.toFixed(1) }
})

// 实时过滤食物
const filteredFoods = computed(() => {
  if (!foodSearch.value) return allFoods.value.slice(0, 100)
  const kw = foodSearch.value.toLowerCase()
  return allFoods.value.filter((f: any) => f.name.toLowerCase().includes(kw)).slice(0, 100)
})

const filterFoods = () => { /* computed handles it */ }

const onDateConfirm = (date: Date) => {
  selectedDate.value = dayjs(date).format('YYYY-MM-DD')
  showCalendar.value = false
  loadData()
}

const loadData = async () => {
  try {
    const res: any = await dietApi.getRecordsByDate(selectedDate.value)
    const all = res.data || []
    records.value = all.filter((r: any) => r.meal_type === mealTab.value)
    let c = 0, p = 0, f = 0, cb = 0
    for (const r of all) for (const i of (r.items || [])) { c += i.calories_kcal||0; p += i.protein_g||0; f += i.fat_g||0; cb += i.carbs_g||0 }
    stats.value[0].val = c.toFixed(1); stats.value[1].val = p.toFixed(1); stats.value[2].val = f.toFixed(1); stats.value[3].val = cb.toFixed(1)
  } catch (e) { console.error(e) }
}

// 打开选择器时加载所有食物
const openPicker = async () => {
  showPicker.value = true
  if (allFoods.value.length === 0) {
    try {
      const res: any = await dietApi.getFoods('')
      allFoods.value = res.data || []
    } catch (e) { console.error(e) }
  }
}

const onFoodPick = (f: any) => { form.food_item_id = f.id; form.food_name = f.name; showPicker.value = false }

const handleAdd = async () => {
  if (!form.food_item_id) { showToast('请选择食物'); return }
  const data = {
    record_date: selectedDate.value,
    meal_type: form.meal_type || mealTab.value,
    items: [{ food_item_id: form.food_item_id, food_name: form.food_name || '食物', quantity: 1, unit: '份', serving_weight: form.serving_weight }],
  }
  const r: any = await dietApi.createRecord(data)
  if (r.success) { showSuccessToast('添加成功'); showAdd.value = false; form.food_item_id = ''; form.food_name = ''; loadData() }
}

const handleDelete = async (id: string) => { await dietApi.deleteRecord(id); showSuccessToast('已删除'); loadData() }

onMounted(loadData)
</script>
