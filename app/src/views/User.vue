<template>
  <div class="page">
    <!-- 用户信息头 -->
    <div class="page-header user-header">
      <div style="position:relative;z-index:1;text-align:center">
        <div class="avatar-circle">{{ Icons.user }}</div>
        <div style="font-size:20px;font-weight:600">{{ username }}</div>
        <div style="font-size:12px;opacity:.7;margin-top:2px">健康管理 · 从今天开始</div>
      </div>
    </div>

    <!-- 健康档案 -->
    <div class="section-title">健康档案</div>
    <div class="card">
      <van-cell center :value="profile.nickname || '未设置'" is-link @click="openProfile">
        <template #title><span style="font-size:13px">昵称</span></template>
      </van-cell>
      <van-cell center :value="genderMap[profile.gender] || '未设置'" is-link @click="openProfile">
        <template #title><span style="font-size:13px">性别</span></template>
      </van-cell>
      <van-cell center :value="(profile.birth_date || '').slice(0, 10) || '未设置'" is-link @click="openProfile">
        <template #title><span style="font-size:13px">出生日期</span></template>
      </van-cell>
      <van-cell center :value="profile.height_cm ? profile.height_cm+'cm' : '未设置'" is-link @click="openProfile">
        <template #title><span style="font-size:13px">身高</span></template>
      </van-cell>
      <van-cell center :value="profile.weight_kg ? profile.weight_kg+'kg' : '未设置'" is-link @click="openProfile">
        <template #title><span style="font-size:13px">体重</span></template>
      </van-cell>
      <van-cell :value="profile.bmr ? profile.bmr+'kcal' : '-'">
        <template #title><span style="font-size:13px">基础代谢(BMR)</span></template>
      </van-cell>
      <van-cell :value="profile.bmi ?? '-'">
        <template #title><span style="font-size:13px">身体质量(BMI)</span></template>
      </van-cell>
    </div>

    <!-- 饮食目标 -->
    <div class="section-title">饮食目标</div>
    <div class="card">
      <van-cell center :value="goalTypeMap[goal.goal_type] || '未设定'" is-link @click="openGoal">
        <template #title><span style="font-size:13px">目标类型</span></template>
      </van-cell>
      <van-cell :value="activityLevelMap[goal.activity_level] || '-'">
        <template #title><span style="font-size:13px">活动水平</span></template>
      </van-cell>
      <van-cell center :value="goal.daily_calories ? goal.daily_calories+'kcal' : '-'">
        <template #title><span style="font-size:13px">每日热量</span></template>
      </van-cell>
      <van-cell center :value="goal.protein_g ? goal.protein_g+'g' : '-'">
        <template #title><span style="font-size:13px">蛋白质</span></template>
      </van-cell>
      <van-cell center :value="goal.fat_g ? goal.fat_g+'g' : '-'">
        <template #title><span style="font-size:13px">脂肪</span></template>
      </van-cell>
      <van-cell center :value="goal.carbs_g ? goal.carbs_g+'g' : '-'">
        <template #title><span style="font-size:13px">碳水</span></template>
      </van-cell>
    </div>

    <!-- 健康标签 -->
    <div class="section-title">健康标签</div>
    <div class="card">
      <div v-if="healthTags.length > 0" style="padding:4px 0">
        <van-tag
          v-for="t in healthTags" :key="t.id"
          :type="t.tag_type === 'chronic_disease' ? 'danger' : t.tag_type === 'allergy' ? 'warning' : 'primary'"
          size="medium" closable style="margin:4px"
          @close="handleRemoveTag(t.id)"
        >
          {{ t.tag_name }}
        </van-tag>
      </div>
      <van-empty v-else description="暂无标签" :image-size="60" />
      <van-button size="small" round type="primary" plain @click="showTagDialog = true" style="margin-top:8px">+ 添加标签</van-button>
    </div>

    <!-- 退出 -->
    <div style="padding:20px 16px">
      <van-button round block plain color="#ef4444" @click="handleLogout" style="border-radius:22px;height:44px">退出登录</van-button>
    </div>

    <!-- 添加标签 -->
    <van-action-sheet v-model:show="showTagDialog" title="添加健康标签" closeable>
      <van-form @submit="saveTag" style="padding:16px">
        <van-field label="标签类型" is-link readonly :model-value="tagTypeLabel(tagForm.tag_type)" @click="showTagTypePicker = true" />
        <van-field v-model="tagForm.tag_name" label="标签名称" placeholder="如：花生、高血压" />
        <div style="margin:20px 0"><van-button round block type="primary" native-type="submit" style="border-radius:22px;height:44px">添加</van-button></div>
      </van-form>
    </van-action-sheet>
    <van-action-sheet v-model:show="showTagTypePicker" title="选择类型">
      <van-picker :columns="tagTypeColumns" @confirm="onTagTypeConfirm" @cancel="showTagTypePicker = false" />
    </van-action-sheet>

    <!-- 编辑档案 -->
    <van-action-sheet v-model:show="showProfile" title="编辑档案" closeable>
      <van-form @submit="saveProfile" style="padding:16px">
        <van-field v-model="pf.nickname" label="昵称" placeholder="昵称" clearable />
        <van-field label="性别" is-link readonly :model-value="genderLabel(pf.gender)" @click="showGenderPicker = true" />
        <van-field label="出生日期" is-link readonly :model-value="pf.birth_date || '请选择'" @click="showDatePicker = true" />
        <van-field v-model="pf.height_cm" label="身高(cm)" type="number" placeholder="身高" />
        <van-field v-model="pf.weight_kg" label="体重(kg)" type="number" placeholder="体重" />
        <div style="margin:20px 0"><van-button round block type="primary" native-type="submit" style="border-radius:22px;height:44px">保存</van-button></div>
      </van-form>
    </van-action-sheet>
    <van-action-sheet v-model:show="showGenderPicker" title="选择性别">
      <van-picker :columns="genderColumns" @confirm="onGenderConfirm" @cancel="showGenderPicker = false" />
    </van-action-sheet>
    <van-action-sheet v-model:show="showDatePicker" title="选择日期">
      <van-date-picker @confirm="onDateConfirm" @cancel="showDatePicker = false" :min-date="minDate" :max-date="new Date()" />
    </van-action-sheet>

    <!-- 编辑目标 -->
    <van-action-sheet v-model:show="showGoal" title="设定目标" closeable>
      <van-form @submit="saveGoal" style="padding:16px">
        <van-field label="目标类型" is-link readonly :model-value="goalTypeLabel(gf.goal_type)" @click="showGoalPicker = true" />
        <van-field v-if="gf.goal_type === 'lose_weight'" v-model="gf.weekly_loss_kg" label="周减重(kg)" type="number" placeholder="0.25-1" />
        <van-field label="活动水平" is-link readonly :model-value="activityLabel(gf.activity_level)" @click="showActivityPicker = true" />
        <div style="margin:20px 0"><van-button round block type="primary" native-type="submit" style="border-radius:22px;height:44px">保存</van-button></div>
      </van-form>
    </van-action-sheet>
    <van-action-sheet v-model:show="showGoalPicker" title="选择目标">
      <van-picker :columns="goalColumns" @confirm="onGoalConfirm" @cancel="showGoalPicker = false" />
    </van-action-sheet>
    <van-action-sheet v-model:show="showActivityPicker" title="选择活动水平">
      <van-picker :columns="activityColumns" @confirm="onActivityConfirm" @cancel="showActivityPicker = false" />
    </van-action-sheet>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { showSuccessToast, showDialog, showToast } from 'vant'
import { userApi } from '@/api'
import { Icons } from '@/config/icons'
import dayjs from 'dayjs'

const router = useRouter()
const username = localStorage.getItem('username') || '用户'
const genderMap: Record<string, string> = { male: '男', female: '女' }
const goalTypeMap: Record<string, string> = { lose_weight: '减脂', gain_muscle: '增肌', maintain: '保持' }
const activityLevelMap: Record<string, string> = { sedentary: '久坐', light: '轻度', moderate: '中等', active: '活跃', very_active: '高强度' }

const profile = reactive<any>({})
const pf = reactive<any>({})
const showProfile = ref(false)
const goal = reactive<any>({})
const gf = reactive<any>({ goal_type: 'maintain', activity_level: 'moderate', weekly_loss_kg: 0.5 })
const showGoal = ref(false)

// 选择器
const showGenderPicker = ref(false)
const showDatePicker = ref(false)
const showGoalPicker = ref(false)
const showActivityPicker = ref(false)
const showTagDialog = ref(false)
const showTagTypePicker = ref(false)
const healthTags = ref<any[]>([])
const tagForm = reactive({ tag_type: 'chronic_disease', tag_name: '' })
const tagTypeColumns = [[
  { text: '慢性疾病', value: 'chronic_disease' },
  { text: '过敏', value: 'allergy' },
  { text: '饮食偏好', value: 'dietary_preference' },
]]
const tagTypeMap: Record<string, string> = { chronic_disease: '慢性疾病', allergy: '过敏', dietary_preference: '饮食偏好' }
const tagTypeLabel = (v: string) => tagTypeMap[v] || '请选择'
const minDate = new Date(1940, 0, 1)
const genderColumns = [[{ text: '男', value: 'male' }, { text: '女', value: 'female' }]]
const goalColumns = [[
  { text: '减脂', value: 'lose_weight' },
  { text: '增肌', value: 'gain_muscle' },
  { text: '保持体重', value: 'maintain' },
]]
const activityColumns = [[
  { text: '久坐（几乎不运动）', value: 'sedentary' },
  { text: '轻度（每周1-3天）', value: 'light' },
  { text: '中等（每周3-5天）', value: 'moderate' },
  { text: '活跃（每周6-7天）', value: 'active' },
  { text: '高强度（每天）', value: 'very_active' },
]]

const genderLabel = (v: string) => genderMap[v] || '请选择'
const goalTypeLabel = (v: string) => goalTypeMap[v] || '请选择'
const activityLabel = (v: string) => activityLevelMap[v] || '请选择'

const openProfile = () => {
  Object.assign(pf, { nickname: profile.nickname || '', gender: profile.gender || 'male', birth_date: profile.birth_date || dayjs().format('YYYY-MM-DD'), height_cm: profile.height_cm || undefined, weight_kg: profile.weight_kg || undefined })
  showProfile.value = true
}

const openGoal = () => {
  Object.assign(gf, { goal_type: goal.goal_type || 'maintain', activity_level: goal.activity_level || 'moderate', weekly_loss_kg: goal.weekly_loss_kg || 0.5 })
  showGoal.value = true
}

const onGenderConfirm = ({ selectedOptions }: any) => { pf.gender = selectedOptions[0]?.value || 'male'; showGenderPicker.value = false }
const onDateConfirm = ({ selectedValues }: any) => {
  pf.birth_date = dayjs(selectedValues.slice(0, 3).join('-')).format('YYYY-MM-DD')
  showDatePicker.value = false
}
const onGoalConfirm = ({ selectedOptions }: any) => { gf.goal_type = selectedOptions[0]?.value || 'maintain'; showGoalPicker.value = false }
const onActivityConfirm = ({ selectedOptions }: any) => { gf.activity_level = selectedOptions[0]?.value || 'moderate'; showActivityPicker.value = false }
const onTagTypeConfirm = ({ selectedOptions }: any) => { tagForm.tag_type = selectedOptions[0]?.value || 'chronic_disease'; showTagTypePicker.value = false }

const saveTag = async () => {
  if (!tagForm.tag_name) { showToast('请输入标签名称'); return }
  const r: any = await userApi.addHealthTag(tagForm)
  if (r.success) { healthTags.value.push(r.data); showTagDialog.value = false; tagForm.tag_name = ''; showSuccessToast('添加成功') }
}

const handleRemoveTag = async (id: string) => {
  await userApi.removeHealthTag(id)
  healthTags.value = healthTags.value.filter(t => t.id !== id)
  showSuccessToast('已删除')
}

const saveProfile = async () => {
  // 确保数字字段为数值类型（Vant type=number 返回字符串）
  const data: any = { ...pf }
  if (data.height_cm) data.height_cm = Number(data.height_cm)
  if (data.weight_kg) data.weight_kg = Number(data.weight_kg)
  if (data.waist_cm) data.waist_cm = Number(data.waist_cm)
  if (data.body_fat_percent) data.body_fat_percent = Number(data.body_fat_percent)
  const r: any = await userApi.saveProfile(data)
  if (r.success) { Object.assign(profile, r.data); showProfile.value = false; showSuccessToast('保存成功') }
}

const saveGoal = async () => {
  const r: any = await userApi.saveGoal(gf)
  if (r.success) { Object.assign(goal, r.data); showGoal.value = false; showSuccessToast('保存成功') }
}

const handleLogout = () => {
  showDialog({ message: '确定退出登录？', showCancelButton: true }).then((r) => {
    if (r === 'confirm') { localStorage.clear(); router.replace('/login') }
  })
}

onMounted(async () => {
  try {
    const [pr, gr, tr] = await Promise.all([userApi.getProfile(), userApi.getGoal(), userApi.getHealthTags()]) as any[]
    Object.assign(profile, pr.data || {}); Object.assign(goal, gr.data || {})
    healthTags.value = tr.data || []
  } catch (e) { console.error(e) }
})
</script>
