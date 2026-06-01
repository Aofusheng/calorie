<template>
  <div class="user-center">
    <el-row :gutter="20">
      <!-- 健康档案 -->
      <el-col :span="12">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <span><el-icon><UserFilled /></el-icon> 健康档案</span>
              <el-button type="primary" size="small" @click="handleEditProfile">编辑</el-button>
            </div>
          </template>
          <el-descriptions :column="2" border size="small">
            <el-descriptions-item label="昵称">{{ profile.nickname || '-' }}</el-descriptions-item>
            <el-descriptions-item label="性别">{{ genderMap[profile.gender] || '-' }}</el-descriptions-item>
            <el-descriptions-item label="出生日期">{{ (profile.birth_date || '').slice(0, 10) || '-' }}</el-descriptions-item>
            <el-descriptions-item label="身高">{{ profile.height_cm ? profile.height_cm + ' cm' : '-' }}</el-descriptions-item>
            <el-descriptions-item label="当前体重">{{ profile.weight_kg ? profile.weight_kg + ' kg' : '-' }}</el-descriptions-item>
            <el-descriptions-item label="体脂率">{{ profile.body_fat_percent ? profile.body_fat_percent + '%' : '-' }}</el-descriptions-item>
          </el-descriptions>
          <el-row :gutter="16" style="margin-top: 16px">
            <el-col :span="12">
              <el-statistic title="基础代谢率 (BMR)" :value="profile.bmr || 0" suffix="kcal" />
            </el-col>
            <el-col :span="12">
              <el-statistic title="身体质量指数 (BMI)" :value="profile.bmi || 0" :precision="1" />
            </el-col>
          </el-row>
        </el-card>
      </el-col>

      <!-- 目标设定 -->
      <el-col :span="12">
        <el-card shadow="hover">
          <template #header>
            <div class="card-header">
              <span><el-icon><Flag /></el-icon> 目标设定</span>
              <el-button type="primary" size="small" @click="handleEditGoal">设定</el-button>
            </div>
          </template>
          <div v-if="goal.goal_type">
            <el-tag :type="goal.goal_type === 'lose_weight' ? 'danger' : goal.goal_type === 'gain_muscle' ? 'success' : 'info'">
              {{ goalTypeMap[goal.goal_type] }}
            </el-tag>
            <el-tag v-if="goal.activity_level" type="info" size="small" style="margin-left: 8px">
              {{ activityLevelMap[goal.activity_level] || goal.activity_level }}
            </el-tag>
            <el-descriptions :column="2" border size="small" style="margin-top: 12px">
              <el-descriptions-item label="每日热量">{{ goal.daily_calories || '-' }} kcal</el-descriptions-item>
              <el-descriptions-item label="蛋白质">{{ goal.protein_g || '-' }} g ({{ goal.protein_ratio || '-' }}%)</el-descriptions-item>
              <el-descriptions-item label="脂肪">{{ goal.fat_g || '-' }} g ({{ goal.fat_ratio || '-' }}%)</el-descriptions-item>
              <el-descriptions-item label="碳水">{{ goal.carbs_g || '-' }} g ({{ goal.carbs_ratio || '-' }}%)</el-descriptions-item>
            </el-descriptions>
          </div>
          <el-empty v-else description="尚未设定饮食目标" />
        </el-card>
      </el-col>
    </el-row>

    <!-- 健康标签 -->
    <el-card shadow="hover" style="margin-top: 20px">
      <template #header>
        <div class="card-header">
          <span><el-icon><Warning /></el-icon> 标签管理</span>
          <el-button type="primary" size="small" @click="showTagDialog = true">添加标签</el-button>
        </div>
      </template>
      <el-tag
        v-for="tag in healthTags"
        :key="tag.id"
        :type="tag.tag_type === 'chronic_disease' ? 'danger' : 'warning'"
        closable
        style="margin: 4px"
        @close="handleRemoveTag(tag.id)"
      >
        {{ tag.tag_name }}
      </el-tag>
      <el-empty v-if="healthTags.length === 0" description="暂无健康标签" :image-size="60" />
    </el-card>

    <!-- 编辑档案对话框 -->
    <el-dialog v-model="showProfileDialog" title="编辑健康档案" width="500px">
      <el-form :model="profileForm" label-width="100px">
        <el-form-item label="昵称"><el-input v-model="profileForm.nickname" /></el-form-item>
        <el-form-item label="性别">
          <el-radio-group v-model="profileForm.gender">
            <el-radio value="male">男</el-radio>
            <el-radio value="female">女</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="出生日期"><el-date-picker v-model="profileForm.birth_date" type="date" value-format="YYYY-MM-DD" /></el-form-item>
        <el-form-item label="身高(cm)"><el-input-number v-model="profileForm.height_cm" :min="50" :max="250" /></el-form-item>
        <el-form-item label="体重(kg)"><el-input-number v-model="profileForm.weight_kg" :min="20" :max="300" :precision="1" /></el-form-item>
        <el-form-item label="腰围(cm)"><el-input-number v-model="profileForm.waist_cm" :min="30" :max="200" /></el-form-item>
        <el-form-item label="体脂率(%)"><el-input-number v-model="profileForm.body_fat_percent" :min="5" :max="60" :precision="1" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showProfileDialog = false">取消</el-button>
        <el-button type="primary" @click="handleSaveProfile">保存</el-button>
      </template>
    </el-dialog>

    <!-- 设定目标对话框 -->
    <el-dialog v-model="showGoalDialog" title="设定饮食目标" width="500px">
      <el-form :model="goalForm" label-width="120px">
        <el-form-item label="目标类型">
          <el-select v-model="goalForm.goal_type" style="width: 100%">
            <el-option value="lose_weight" label="减脂" />
            <el-option value="gain_muscle" label="增肌" />
            <el-option value="maintain" label="保持体重" />
          </el-select>
        </el-form-item>
        <el-form-item label="活动水平">
          <el-select v-model="goalForm.activity_level" style="width: 100%">
            <el-option value="sedentary" label="久坐（几乎不运动）" />
            <el-option value="light" label="轻度（每周1-3天）" />
            <el-option value="moderate" label="中等（每周3-5天）" />
            <el-option value="active" label="活跃（每周6-7天）" />
            <el-option value="very_active" label="高强度（每天运动）" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="goalForm.goal_type === 'lose_weight'" label="每周减重(kg)">
          <el-input-number v-model="goalForm.weekly_loss_kg" :min="0.25" :max="1" :step="0.25" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showGoalDialog = false">取消</el-button>
        <el-button type="primary" @click="handleSaveGoal">保存</el-button>
      </template>
    </el-dialog>

    <!-- 添加标签对话框 -->
    <el-dialog v-model="showTagDialog" title="添加健康标签" width="400px">
      <el-form :model="tagForm" label-width="100px">
        <el-form-item label="标签类型">
          <el-select v-model="tagForm.tag_type" style="width: 100%">
            <el-option value="chronic_disease" label="慢性疾病" />
            <el-option value="allergy" label="过敏" />
            <el-option value="dietary_preference" label="饮食偏好" />
          </el-select>
        </el-form-item>
        <el-form-item label="标签名称"><el-input v-model="tagForm.tag_name" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showTagDialog = false">取消</el-button>
        <el-button type="primary" @click="handleAddTag">添加</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { userApi } from '@/api'

const genderMap: Record<string, string> = { male: '男', female: '女' }
const goalTypeMap: Record<string, string> = { lose_weight: '减脂', gain_muscle: '增肌', maintain: '保持体重' }
const activityLevelMap: Record<string, string> = {
  sedentary: '久坐', light: '轻度', moderate: '中等', active: '活跃', very_active: '高强度',
}

// 健康档案
const profile = reactive<any>({})
const profileForm = reactive<any>({})
const showProfileDialog = ref(false)

// 目标
const goal = reactive<any>({})
const goalForm = reactive<any>({ goal_type: 'maintain', activity_level: 'moderate', weekly_loss_kg: 0.5 })
const showGoalDialog = ref(false)

// 标签
const healthTags = ref<any[]>([])
const tagForm = reactive({ tag_type: 'chronic_disease', tag_name: '' })
const showTagDialog = ref(false)

onMounted(async () => {
  await loadData()
})

const loadData = async () => {
  try {
    const [profileRes, goalRes, tagsRes] = await Promise.all([
      userApi.getProfile(),
      userApi.getGoal(),
      userApi.getHealthTags(),
    ])
    Object.assign(profile, (profileRes as any).data || {})
    Object.assign(goal, (goalRes as any).data || {})
    healthTags.value = (tagsRes as any).data || []
  } catch (e) {
    console.error(e)
  }
}

const handleEditGoal = () => {
  // 打开目标对话框时预填已有数据
  Object.assign(goalForm, {
    goal_type: goal.goal_type || 'maintain',
    activity_level: goal.activity_level || 'moderate',
    weekly_loss_kg: goal.weekly_loss_kg || 0.5,
  })
  showGoalDialog.value = true
}

const handleEditProfile = () => {
  // 打开编辑对话框时，将已有数据拷贝到表单
  Object.assign(profileForm, {
    nickname: profile.nickname || '',
    gender: profile.gender || '',
    birth_date: profile.birth_date || '',
    height_cm: profile.height_cm || undefined,
    weight_kg: profile.weight_kg || undefined,
    waist_cm: profile.waist_cm || undefined,
    hip_cm: profile.hip_cm || undefined,
    body_fat_percent: profile.body_fat_percent || undefined,
  })
  showProfileDialog.value = true
}

const handleSaveProfile = async () => {
  const res = await userApi.saveProfile(profileForm) as any
  if (res.success) {
    Object.assign(profile, res.data)
    showProfileDialog.value = false
    ElMessage.success('保存成功')
  }
}

const handleSaveGoal = async () => {
  const res = await userApi.saveGoal(goalForm) as any
  if (res.success) {
    Object.assign(goal, res.data)
    showGoalDialog.value = false
    ElMessage.success('目标设定成功')
  }
}

const handleAddTag = async () => {
  const res = await userApi.addHealthTag(tagForm) as any
  if (res.success) {
    healthTags.value.push(res.data)
    showTagDialog.value = false
    tagForm.tag_name = ''
    ElMessage.success('添加成功')
  }
}

const handleRemoveTag = async (id: string) => {
  await userApi.removeHealthTag(id)
  healthTags.value = healthTags.value.filter(t => t.id !== id)
  ElMessage.success('已删除')
}
</script>

<style scoped>
.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
}
</style>
