<template>
  <div class="admin-view">
    <el-tabs v-model="activeTab">
      <!-- 食物库管理 -->
      <el-tab-pane :label="Icons.chicken + ' 食物库管理'" name="foods">
        <!-- 分类卡片视图 -->
        <div v-if="!selectedCategory" class="category-grid">
          <el-card
            v-for="cat in categories"
            :key="cat.id"
            shadow="hover"
            class="category-card"
            @click="handleSelectCategory(cat)"
          >
            <div class="cat-icon">{{ catIcon(cat.name) }}</div>
            <div class="cat-name">{{ cat.name }}</div>
            <div class="cat-count">{{ cat.children?.length || 0 }} 子类</div>
          </el-card>
        </div>

        <!-- 食物列表视图 -->
        <div v-else>
          <el-card shadow="hover">
            <template #header>
              <el-row :gutter="16" align="middle">
                <el-col :span="4">
                  <el-button text @click="handleBackToCategories">
                    <el-icon><ArrowLeft /></el-icon> 返回分类
                  </el-button>
                  <strong style="margin-left: 8px">{{ selectedCategory.name }}</strong>
                </el-col>
                <el-col :span="8">
                  <el-input v-model="foodSearch" placeholder="搜索食物..." clearable @change="loadFoods(true)">
                    <template #prefix><el-icon><Search /></el-icon></template>
                  </el-input>
                </el-col>
                <el-col :span="8">
                  <el-select v-model="foodSubCategoryFilter" placeholder="子分类筛选" clearable @change="loadFoods(true)" style="width: 100%">
                    <el-option v-for="sub in selectedCategory.children || []" :key="sub.id" :label="sub.name" :value="sub.id" />
                  </el-select>
                </el-col>
                <el-col :span="4" style="text-align: right">
                  <el-button type="primary" size="small" @click="showFoodDialog = true">
                    <el-icon><Plus /></el-icon> 添加
                  </el-button>
                </el-col>
              </el-row>
            </template>

            <el-table :data="foodItems" stripe highlight-current-row>
              <el-table-column prop="name" label="食物名称" min-width="120" />
              <el-table-column label="子分类" width="80">
                <template #default="{ row }">
                  <el-tag size="small">{{ row.category?.name || '-' }}</el-tag>
                </template>
              </el-table-column>
              <el-table-column prop="calories_kcal" label="热量" width="60" />
              <el-table-column prop="protein_g" label="蛋白质" width="60" />
              <el-table-column prop="fat_g" label="脂肪" width="60" />
              <el-table-column prop="carbs_g" label="碳水" width="60" />
              <el-table-column label="操作" width="130" align="center">
                <template #default="{ row }">
                  <span style="white-space: nowrap">
                    <el-button size="small" text type="primary" @click="handleEditFood(row)">编辑</el-button>
                    <el-button size="small" text type="danger" @click="handleDeleteFood(row.id)">删除</el-button>
                  </span>
                </template>
              </el-table-column>
            </el-table>

            <el-pagination
              v-model:current-page="foodPage"
              :page-size="10"
              :total="foodTotal"
              layout="prev, pager, next, total"
              style="margin-top: 16px; justify-content: center"
              @current-change="() => loadFoods()"
            />
          </el-card>
        </div>
      </el-tab-pane>

      <!-- 分类管理 -->
      <el-tab-pane :label="Icons.folder + ' 分类管理'" name="categories">
        <el-card shadow="hover">
          <template #header>
            <el-button type="primary" size="small" @click="showCategoryDialog = true">
              <el-icon><Plus /></el-icon> 添加分类
            </el-button>
          </template>

          <el-table :data="categories" stripe row-key="id" default-expand-all>
            <el-table-column prop="name" label="分类名称" min-width="200">
              <template #default="{ row }">
                <span v-if="row.parent_id" style="margin-left: 20px">└ </span>
                <el-tag>{{ row.name }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="父分类" width="120">
              <template #default="{ row }">
                {{ parentName(row.parent_id) || '-' }}
              </template>
            </el-table-column>
            <el-table-column prop="sort_order" label="排序" width="60" />
            <el-table-column label="操作" width="140">
              <template #default="{ row }">
                <el-button size="small" text type="primary" @click="handleEditCategory(row)">编辑</el-button>
                <el-button size="small" text type="danger" @click="handleDeleteCategory(row.id, row.name)">删除</el-button>
              </template>
            </el-table-column>
          </el-table>
        </el-card>
      </el-tab-pane>

      <!-- 数据统计 -->
      <el-tab-pane :label="Icons.chart + ' 数据统计'" name="stats">
        <el-card shadow="hover">
          <el-row :gutter="16">
            <el-col :span="6" v-for="stat in stats" :key="stat.label">
              <el-card shadow="never">
                <div class="stat-value">{{ stat.value }}</div>
                <div class="stat-label">{{ stat.label }}</div>
              </el-card>
            </el-col>
          </el-row>
        </el-card>
      </el-tab-pane>
    </el-tabs>

    <!-- 食物编辑对话框 -->
    <el-dialog v-model="showFoodDialog" :title="editingFood ? '编辑食物' : '添加食物'" width="600px">
      <el-form :model="foodForm" label-width="100px">
        <el-form-item label="食物名称"><el-input v-model="foodForm.name" /></el-form-item>
        <el-form-item label="分类">
          <el-select v-model="foodForm.category_id" placeholder="选择分类" style="width: 100%">
            <el-option v-for="cat in allCategories" :key="cat.id" :label="cat.name" :value="cat.id" />
          </el-select>
        </el-form-item>
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="热量(kcal)"><el-input-number v-model="foodForm.calories_kcal" :min="0" style="width: 100%" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="蛋白质(g)"><el-input-number v-model="foodForm.protein_g" :min="0" style="width: 100%" /></el-form-item>
          </el-col>
        </el-row>
        <el-row :gutter="16">
          <el-col :span="12">
            <el-form-item label="脂肪(g)"><el-input-number v-model="foodForm.fat_g" :min="0" style="width: 100%" /></el-form-item>
          </el-col>
          <el-col :span="12">
            <el-form-item label="碳水(g)"><el-input-number v-model="foodForm.carbs_g" :min="0" style="width: 100%" /></el-form-item>
          </el-col>
        </el-row>
        <el-form-item label="钠(mg)"><el-input-number v-model="foodForm.sodium_mg" :min="0" style="width: 100%" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showFoodDialog = false">取消</el-button>
        <el-button type="primary" @click="handleSaveFood">保存</el-button>
      </template>
    </el-dialog>

    <!-- 分类编辑对话框 -->
    <el-dialog v-model="showCategoryDialog" :title="editingCategory ? '编辑分类' : '添加分类'" width="400px">
      <el-form :model="categoryForm" label-width="80px">
        <el-form-item label="名称"><el-input v-model="categoryForm.name" /></el-form-item>
        <el-form-item label="父分类">
          <el-select v-model="categoryForm.parent_id" placeholder="无（顶级分类）" clearable style="width: 100%">
            <el-option v-for="cat in topCategories" :key="cat.id" :label="cat.name" :value="cat.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="categoryForm.sort_order" :min="0" style="width: 100%" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCategoryDialog = false">取消</el-button>
        <el-button type="primary" @click="handleSaveCategory">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminApi } from '@/api'
import { Icons } from '@/config/icons'

const activeTab = ref(localStorage.getItem('admin_activeTab') || 'foods')
watch(activeTab, v => localStorage.setItem('admin_activeTab', v))

// 食物库 - 分类导航+列表
const foodItems = ref<any[]>([])
const selectedCategory = ref<any>(null)
const foodSearch = ref('')
const foodSubCategoryFilter = ref(null)
const foodPage = ref(1)
const foodTotal = ref(0)
const showFoodDialog = ref(false)
const editingFood = ref<any>(null)
const foodForm = reactive<any>({ name: '', category_id: null, calories_kcal: 0, protein_g: 0, fat_g: 0, carbs_g: 0, sodium_mg: 0 })

// 分类
const categories = ref<any[]>([])
const allCategories = ref<any[]>([])
const showCategoryDialog = ref(false)
const editingCategory = ref<any>(null)
const categoryForm = reactive({ name: '', parent_id: null, sort_order: 0 })

const topCategories = computed(() => categories.value)

const parentName = (id: number) => {
  const c = allCategories.value.find((c: any) => c.id === id)
  return c?.name || ''
}

// 分类图标
const catIcon = (name: string) => {
  const map: Record<string, string> = {
    '主食': '🍚', '肉类': '🥩', '蔬菜': '🥬', '水果': '🍎', '乳制品': '🥛',
    '豆制品': '🫘', '蛋类': '🥚', '海鲜': '🦐', '油脂': '🫒', '饮料': '🧃',
    '零食': '🍿', '调味品': '🧂',
  }
  return map[name] || '📦'
}

// 分类导航
const handleSelectCategory = (cat: any) => {
  selectedCategory.value = cat
  foodPage.value = 1
  foodSearch.value = ''
  foodSubCategoryFilter.value = null
  loadFoods(true)
}

const handleBackToCategories = () => {
  selectedCategory.value = null
}

// 加载食物列表（按当前选中的大类和子分类筛选）
const loadFoods = async (resetPage = false) => {
  try {
    if (resetPage) foodPage.value = 1
    const params: any = { page: foodPage.value, page_size: 10 }
    if (foodSearch.value) params.search = foodSearch.value

    // 大类：选中分类及其所有子分类的 ID
    if (selectedCategory.value) {
      const catIds = [selectedCategory.value.id]
      if (selectedCategory.value.children) {
        selectedCategory.value.children.forEach((sub: any) => catIds.push(sub.id))
      }
      // 如果有子分类筛选，只筛选子分类
      if (foodSubCategoryFilter.value) {
        params.category_id = foodSubCategoryFilter.value
      } else {
        params.category_ids = catIds.join(',')
      }
    }

    const res = await adminApi.getFoods(params) as any
    if (res.success) {
      foodItems.value = res.data.items || []
      foodTotal.value = res.data.total || 0
    }
  } catch (e) { console.error(e) }
}

const handleResetFilter = () => {
  foodSearch.value = ''
  foodSubCategoryFilter.value = null
  foodPage.value = 1
  loadFoods(true)
}

const stats = ref([
  { label: '注册人数', value: '0' },
  { label: '食物总数', value: '0' },
  { label: '分类数', value: '0' },
])

const loadCategories = async () => {
  try {
    const [treeRes, flatRes] = await Promise.all([
      adminApi.getCategories(),
      adminApi.getAllCategories(),
    ])
    categories.value = (treeRes as any).data || []
    allCategories.value = (flatRes as any).data || []
  } catch (e) { console.error(e) }
}

const handleEditFood = (row: any) => {
  editingFood.value = row
  Object.assign(foodForm, {
    name: row.name,
    category_id: row.category_id,
    calories_kcal: row.calories_kcal || 0,
    protein_g: row.protein_g || 0,
    fat_g: row.fat_g || 0,
    carbs_g: row.carbs_g || 0,
    sodium_mg: row.sodium_mg || 0,
  })
  showFoodDialog.value = true
}

const handleSaveFood = async () => {
  if (editingFood.value) {
    await adminApi.updateFood(editingFood.value.id, foodForm)
    ElMessage.success('更新成功')
  } else {
    await adminApi.createFood(foodForm)
    ElMessage.success('添加成功')
  }
  showFoodDialog.value = false
  editingFood.value = null
  loadFoods()
}

const handleDeleteFood = async (id: string) => {
  try {
    await ElMessageBox.confirm('确定删除该食物？', '提示')
    await adminApi.deleteFood(id)
    ElMessage.success('已删除')
    loadFoods()
  } catch { }
}

const handleEditCategory = (row: any) => {
  editingCategory.value = row
  categoryForm.name = row.name
  categoryForm.parent_id = row.parent_id
  categoryForm.sort_order = row.sort_order || 0
  showCategoryDialog.value = true
}

const handleSaveCategory = async () => {
  try {
    if (editingCategory.value) {
      await adminApi.updateCategory(editingCategory.value.id, categoryForm)
      ElMessage.success('更新成功')
    } else {
      await adminApi.createCategory(categoryForm)
      ElMessage.success('添加成功')
    }
    showCategoryDialog.value = false
    editingCategory.value = null
    categoryForm.name = ''
    categoryForm.parent_id = null
    categoryForm.sort_order = 0
    await loadCategories()
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.error || '操作失败')
  }
}

const handleDeleteCategory = async (id: number, name: string) => {
  try {
    await ElMessageBox.confirm(`确定删除分类「${name}」？`, '提示')
    await adminApi.deleteCategory(id)
    ElMessage.success('已删除')
    await loadCategories()
  } catch (e: any) {
    ElMessage.error(e?.response?.data?.error || '删除失败')
  }
}

onMounted(async () => {
  await Promise.all([loadFoods(), loadCategories()])
  // 统计数据
  try {
    const res = await adminApi.getStats() as any
    if (res.success && res.data) {
      stats.value[0].value = String(res.data.user_count || 0)
      stats.value[1].value = String(res.data.food_count || 0)
      stats.value[2].value = String(res.data.category_count || 0)
    }
  } catch {}
})
</script>

<style scoped>
.stat-value {
  font-size: 28px;
  font-weight: bold;
  color: #409eff;
}
.stat-label {
  font-size: 13px;
  color: #909399;
  margin-top: 4px;
}
.category-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(140px, 1fr));
  gap: 16px;
  padding: 8px;
}
.category-card {
  cursor: pointer;
  text-align: center;
  transition: transform 0.2s;
}
.category-card:hover {
  transform: translateY(-4px);
}
.cat-icon {
  font-size: 40px;
  margin-bottom: 8px;
}
.cat-name {
  font-size: 14px;
  font-weight: bold;
  margin-bottom: 4px;
}
.cat-count {
  font-size: 12px;
  color: #909399;
}
</style>
