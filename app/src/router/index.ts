import { createRouter, createWebHashHistory } from 'vue-router'

const routes = [
  { path: '/', redirect: '/login' },
  { path: '/login', name: 'Login', component: () => import('../views/Login.vue') },
  { path: '/user', name: 'User', component: () => import('../views/User.vue'), meta: { title: '用户' } },
  { path: '/diet', name: 'Diet', component: () => import('../views/Diet.vue'), meta: { title: '饮食' } },
  { path: '/analysis', name: 'Analysis', component: () => import('../views/Analysis.vue'), meta: { title: '分析' } },
  { path: '/alert', name: 'Alert', component: () => import('../views/Alert.vue'), meta: { title: '预警' } },
  { path: '/recommend', name: 'Recommend', component: () => import('../views/Recommend.vue'), meta: { title: '推荐' } },
]

const router = createRouter({ history: createWebHashHistory(), routes })

router.beforeEach((to, _from, next) => {
  if (to.path !== '/login' && !localStorage.getItem('token')) return next('/login')
  next()
})

export default router
