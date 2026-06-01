import { createRouter, createWebHashHistory, RouteRecordRaw } from 'vue-router'

const routes: RouteRecordRaw[] = [
  {
    path: '/',
    redirect: '/user',
  },
  {
    path: '/login',
    name: 'Login',
    component: () => import('@/views/Login.vue'),
    meta: { title: '登录' },
  },
  {
    path: '/user',
    name: 'User',
    component: () => import('@/views/user/UserCenter.vue'),
    meta: { title: '用户中心' },
  },
  {
    path: '/diet',
    name: 'Diet',
    component: () => import('@/views/diet/DietRecord.vue'),
    meta: { title: '饮食记录' },
  },
  {
    path: '/analysis',
    name: 'Analysis',
    component: () => import('@/views/analysis/AnalysisDashboard.vue'),
    meta: { title: '营养分析' },
  },
  {
    path: '/recommend',
    name: 'Recommend',
    component: () => import('@/views/recommend/RecommendView.vue'),
    meta: { title: '智能推荐' },
  },
  {
    path: '/alert',
    name: 'Alert',
    component: () => import('@/views/alert/AlertView.vue'),
    meta: { title: '健康预警' },
  },
  {
    path: '/admin',
    name: 'Admin',
    component: () => import('@/views/admin/AdminView.vue'),
    meta: { title: '后台管理' },
  },
]

const router = createRouter({
  history: createWebHashHistory(),
  routes,
})

// 路由守卫
router.beforeEach((to, _from, next) => {
  const token = localStorage.getItem('token')
  if (to.path !== '/login' && !token) {
    next('/login')
    return
  }
  // 非管理员不能访问后台
  if (to.path === '/admin' && localStorage.getItem('role') !== 'admin') {
    next('/user')
    return
  }
  next()
})

export default router
