import axios from 'axios'
import { ElMessage } from 'element-plus'

const request = axios.create({
  baseURL: '/api',
  timeout: 15000,
})

// 请求拦截 - 添加token
request.interceptors.request.use(
  (config) => {
    const token = localStorage.getItem('token')
    if (token) {
      config.headers.Authorization = `Bearer ${token}`
    }
    return config
  },
  (error) => Promise.reject(error)
)

// 响应拦截 - 统一错误处理
request.interceptors.response.use(
  (response) => {
    return response.data
  },
  (error) => {
    // 网络错误（后端未启动）- 静默处理，不弹窗
    if (!error.response) {
      console.warn('[API] 后端不可用:', error.message)
      return Promise.reject(error)
    }
    // 401 未授权 - 登录接口的 401 直接透传，不弹窗不跳转
    if (error.response?.status === 401) {
      // 登录/注册接口的 401 由页面自己处理
      const url = error.config?.url || ''
      if (url.includes('/auth/')) {
        return Promise.reject(error)
      }
      const token = localStorage.getItem('token')
      if (token && token.startsWith('mock-token-')) {
        console.warn('[API] mock token 不被后端认可，使用空数据')
        return Promise.reject(error)
      }
      localStorage.removeItem('token')
      window.location.href = '/#/login'
      ElMessage.error('登录已过期，请重新登录')
      return Promise.reject(error)
    }
    ElMessage.error(error.response?.data?.error || error.message || '请求失败')
    return Promise.reject(error)
  }
)

export default request

// 认证
export const authApi = {
  login: (username: string, password: string) =>
    request.post('/auth/login', { username, password }),
  register: (email: string, username: string, password: string) =>
    request.post('/auth/register', { email, username, password }),
}

// ============ API 接口封装 ============

// 用户中心
export const userApi = {
  getProfile: () => request.get('/user/profile'),
  saveProfile: (data: any) => request.put('/user/profile', data),
  getGoal: () => request.get('/user/goal'),
  saveGoal: (data: any) => request.put('/user/goal', data),
  getHealthTags: () => request.get('/user/health-tags'),
  addHealthTag: (data: any) => request.post('/user/health-tags', data),
  removeHealthTag: (id: string) => request.delete(`/user/health-tags/${id}`),
}

// 饮食记录
export const dietApi = {
  createRecord: (data: any) => request.post('/diet/records', data),
  getRecordsByDate: (date: string) => request.get('/diet/records', { params: { date } }),
  getRecordsByRange: (start: string, end: string) => request.get('/diet/records/range', { params: { start, end } }),
  deleteRecord: (id: string) => request.delete(`/diet/records/${id}`),
  getFoods: (search?: string) => request.get('/diet/foods', { params: { search } }),
}

// 营养分析
export const analysisApi = {
  getDailySummary: (date: string) => request.get('/analysis/daily', { params: { date } }),
  getMealEnergy: (date: string) => request.get('/analysis/meal-energy', { params: { date } }),
  getMacroRatio: (date: string) => request.get('/analysis/macro-ratio', { params: { date } }),
  getTrend: (start: string, end: string) => request.get('/analysis/trend', { params: { start, end } }),
}

// 推荐 & 预警
export const recommendApi = {
  generateDailyPlan: () => request.post('/recommend/generate-daily'),
  generateFoodSwaps: (date: string) => request.post('/recommend/food-swaps', {}, { params: { date } }),
  generateShoppingList: () => request.post('/recommend/shopping-list'),
  checkAlerts: (date: string) => request.post('/recommend/check-alerts', {}, { params: { date } }),
  getAlerts: (date: string) => request.get('/recommend/alerts', { params: { date } }),
  markAlertRead: (id: string) => request.put(`/recommend/alerts/${id}/read`),
  getList: () => request.get('/recommend/list'),
}

// 后台管理
export const adminApi = {
  getFoods: (params: any) => request.get('/admin/foods', { params }),
  createFood: (data: any) => request.post('/admin/foods', data),
  updateFood: (id: string, data: any) => request.put(`/admin/foods/${id}`, data),
  deleteFood: (id: string) => request.delete(`/admin/foods/${id}`),
  getCategories: () => request.get('/admin/categories'),
  getAllCategories: () => request.get('/admin/categories/flat'),
  createCategory: (data: any) => request.post('/admin/categories', data),
  updateCategory: (id: number, data: any) => request.put(`/admin/categories/${id}`, data),
  deleteCategory: (id: number) => request.delete(`/admin/categories/${id}`),
  getStats: () => request.get('/admin/stats'),
}
