import axios from 'axios'
import { showToast } from 'vant'

const request = axios.create({ baseURL: '/api', timeout: 15000 })

request.interceptors.request.use(config => {
  const token = localStorage.getItem('token')
  if (token) config.headers.Authorization = `Bearer ${token}`
  return config
})

request.interceptors.response.use(
  res => res.data,
  err => {
    if (err.response?.status === 401) {
      localStorage.clear()
      window.location.href = '/#/login'
      showToast('登录已过期')
    }
    return Promise.reject(err)
  }
)

export default request

export const authApi = {
  login: (u: string, p: string) => request.post('/auth/login', { username: u, password: p }),
  register: (e: string, u: string, p: string) => request.post('/auth/register', { email: e, username: u, password: p }),
}

export const userApi = {
  getProfile: () => request.get('/user/profile'),
  saveProfile: (d: any) => request.put('/user/profile', d),
  getGoal: () => request.get('/user/goal'),
  saveGoal: (d: any) => request.put('/user/goal', d),
  getHealthTags: () => request.get('/user/health-tags'),
  addHealthTag: (d: any) => request.post('/user/health-tags', d),
  removeHealthTag: (id: string) => request.delete(`/user/health-tags/${id}`),
}

export const dietApi = {
  getRecordsByDate: (d: string) => request.get('/diet/records', { params: { date: d } }),
  createRecord: (d: any) => request.post('/diet/records', d),
  deleteRecord: (id: string) => request.delete(`/diet/records/${id}`),
  getFoods: (s?: string) => request.get('/diet/foods', { params: { search: s } }),
}

export const analysisApi = {
  getDailySummary: (d: string) => request.get('/analysis/daily', { params: { date: d } }),
  getMealEnergy: (d: string) => request.get('/analysis/meal-energy', { params: { date: d } }),
  getMacroRatio: (d: string) => request.get('/analysis/macro-ratio', { params: { date: d } }),
  getTrend: (s: string, e: string) => request.get('/analysis/trend', { params: { start: s, end: e } }),
}

export const recommendApi = {
  generateDailyPlan: () => request.post('/recommend/generate-daily'),
  generateFoodSwaps: (date: string) => request.post('/recommend/food-swaps', {}, { params: { date } }),
  generateShoppingList: () => request.post('/recommend/shopping-list'),
  getList: () => request.get('/recommend/list'),
  getAlerts: (d: string) => request.get('/recommend/alerts', { params: { date: d } }),
  checkAlerts: (d: string) => request.post('/recommend/check-alerts', {}, { params: { date: d } }),
}
