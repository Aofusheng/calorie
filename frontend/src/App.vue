<template>
  <div id="app-container">
    <el-container v-if="!isLoginPage" style="min-height: 100vh">
      <!-- 侧边栏 -->
      <el-aside :width="isCollapsed ? '64px' : '220px'" class="app-sidebar">
        <div class="sidebar-header">
          <h3 v-show="!isCollapsed" class="sidebar-title">{{ Icons.plate }} 卡路里向导平台</h3>
          <el-button :icon="Fold" text @click="toggleCollapse" />
        </div>
        <el-menu
          :default-active="route.path"
          :collapse="isCollapsed"
          router
          background-color="#001529"
          text-color="#ffffffbf"
          active-text-color="#fff"
        >
          <el-menu-item index="/user">
            <el-icon><User /></el-icon>
            <span>用户中心</span>
          </el-menu-item>
          <el-menu-item index="/diet">
            <el-icon><Edit /></el-icon>
            <span>饮食记录</span>
          </el-menu-item>
          <el-menu-item index="/analysis">
            <el-icon><DataAnalysis /></el-icon>
            <span>营养分析</span>
          </el-menu-item>
          <el-menu-item index="/recommend">
            <el-icon><MagicStick /></el-icon>
            <span>智能推荐</span>
          </el-menu-item>
          <el-menu-item index="/alert">
            <el-icon><WarningFilled /></el-icon>
            <span>健康预警</span>
          </el-menu-item>
          <el-menu-item v-if="isAdmin" index="/admin">
            <el-icon><Setting /></el-icon>
            <span>后台管理</span>
          </el-menu-item>
        </el-menu>
      </el-aside>

      <el-container>
        <!-- 顶部栏 -->
        <el-header class="app-header">
          <div class="header-left">
            <el-breadcrumb>
              <el-breadcrumb-item :to="{ path: '/' }">首页</el-breadcrumb-item>
              <el-breadcrumb-item>{{ route.meta.title }}</el-breadcrumb-item>
            </el-breadcrumb>
          </div>
          <div class="header-right">
            <el-dropdown>
              <span class="user-info">
                <el-avatar :size="32" icon="UserFilled" />
                <span style="margin-left: 8px">{{ username }}</span>
              </span>
              <template #dropdown>
                <el-dropdown-menu>
                  <el-dropdown-item @click="router.push('/user')">个人中心</el-dropdown-item>
                  <el-dropdown-item divided @click="handleLogout">退出登录</el-dropdown-item>
                </el-dropdown-menu>
              </template>
            </el-dropdown>
          </div>
        </el-header>

        <!-- 主内容 -->
        <el-main class="app-main">
          <router-view />
        </el-main>
      </el-container>
    </el-container>

    <!-- 登录页不分栏 -->
    <router-view v-else />
  </div>
</template>

<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { Fold } from '@element-plus/icons-vue'
import { Icons } from '@/config/icons'

const route = useRoute()
const router = useRouter()

const isCollapsed = ref(false)
const toggleCollapse = () => { isCollapsed.value = !isCollapsed.value }

const isLoginPage = computed(() => route.path === '/login')
const isAdmin = computed(() => localStorage.getItem('role') === 'admin')
const username = ref(localStorage.getItem('username') || '用户')

// 路由变化时刷新用户名（登录/切换用户后生效）
watch(() => route.path, () => {
  username.value = localStorage.getItem('username') || '用户'
})

const handleLogout = () => {
  localStorage.removeItem('token')
  localStorage.removeItem('username')
  localStorage.removeItem('role')
  router.replace('/login')
}
</script>

<style>
body {
  margin: 0;
  font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, sans-serif;
}
.app-sidebar {
  background-color: #001529;
  transition: width 0.3s;
  overflow: hidden;
}
.sidebar-header {
  height: 60px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  border-bottom: 1px solid rgba(255,255,255,0.1);
}
.sidebar-title {
  margin: 0 8px 0 0;
  font-size: 16px;
  white-space: nowrap;
}
.app-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  background: #fff;
  border-bottom: 1px solid #e4e7ed;
  padding: 0 20px;
  height: 60px;
}
.header-right .user-info {
  cursor: pointer;
  display: flex;
  align-items: center;
}
.app-main {
  background: #f0f2f5;
  padding: 20px;
  min-height: calc(100vh - 60px);
}
.el-menu {
  border-right: none;
}
</style>
