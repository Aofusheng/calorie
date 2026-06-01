<template>
  <div class="app-wrapper">
    <router-view v-if="!showTab" />
    <div v-else class="app-layout">
      <div class="page-content"><router-view /></div>
      <van-tabbar v-model="active" route fixed active-color="#3b82f6" inactive-color="#999">
        <van-tabbar-item icon="home-o" to="/diet">首页</van-tabbar-item>
        <van-tabbar-item icon="notes-o" to="/analysis">分析</van-tabbar-item>
        <van-tabbar-item icon="gem-o" to="/recommend">推荐</van-tabbar-item>
        <van-tabbar-item icon="info-o" to="/alert">预警</van-tabbar-item>
        <van-tabbar-item icon="contact" to="/user">我的</van-tabbar-item>
      </van-tabbar>
    </div>
  </div>
</template>

<script setup lang="ts">
import { computed, ref } from 'vue'
import { useRoute } from 'vue-router'

const route = useRoute()
const active = ref(0)
const noTabPages = ['Login']
const showTab = computed(() => !noTabPages.includes(route.name as string))
</script>

<style>
:root { --primary: #3b82f6; --success: #10b981; --warning: #f59e0b; --danger: #ef4444; --bg: #f8fafc; --card: #fff; --text: #1e293b; --text2: #64748b; --border: #e2e8f0; }
* { box-sizing: border-box; }
body { margin: 0; background: var(--bg); color: var(--text); font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', Roboto, Helvetica, Arial, sans-serif; font-size: 14px; line-height: 1.5; -webkit-font-smoothing: antialiased; }
.page-content { padding-bottom: 56px; min-height: 100vh; }
.page { min-height: 100vh; }
.section-title { font-size: 15px; font-weight: 600; padding: 16px 16px 8px; color: var(--text); }
.card { background: var(--card); border-radius: 12px; margin: 0 12px 12px; padding: 16px; box-shadow: 0 1px 3px rgba(0,0,0,.04); }
.stat-grid { display: grid; grid-template-columns: repeat(4, 1fr); gap: 8px; padding: 0 12px 12px; margin-top: 0; }
.stat-item { background: var(--card); border-radius: 12px; padding: 12px 8px; text-align: center; box-shadow: 0 1px 3px rgba(0,0,0,.04); }
.stat-label { font-size: 11px; color: var(--text2); }
.stat-val { font-size: 18px; font-weight: 700; margin-top: 4px; }
.meal-tabs { padding: 0 12px; }
.mb-8 { margin-bottom: 8px; }

/* 动画头部 */
.page-header {
  padding: 28px 16px 20px;
  color: #fff;
  position: relative;
  overflow: hidden;
  background: linear-gradient(-45deg, #3b82f6, #10b981, #8b5cf6, #f59e0b, #3b82f6);
  background-size: 600% 600%;
  animation: gradientShift 6s ease infinite;
}
@keyframes gradientShift {
  0% { background-position: 0% 50%; }
  50% { background-position: 100% 50%; }
  100% { background-position: 0% 50%; }
}
.page-header::before {
  content: '';
  position: absolute;
  top: -50%; left: -50%;
  width: 200%; height: 200%;
  background: radial-gradient(circle at 30% 50%, rgba(255,255,255,.08) 0%, transparent 50%);
  animation: floatGlow 6s ease-in-out infinite;
}
@keyframes floatGlow {
  0%, 100% { transform: translate(0, 0); }
  50% { transform: translate(20px, -10px); }
}
.user-header { padding: 36px 20px 32px; }
.avatar-circle {
  width: 64px; height: 64px; border-radius: 50%;
  background: rgba(255,255,255,.15);
  display: flex; align-items: center; justify-content: center;
  margin: 0 auto 12px; font-size: 28px;
  animation: pulse 2s ease-in-out infinite;
}
@keyframes pulse {
  0%, 100% { transform: scale(1); box-shadow: 0 0 0 0 rgba(255,255,255,.3); }
  50% { transform: scale(1.05); box-shadow: 0 0 20px 8px rgba(255,255,255,.1); }
}
.add-btn {
  width: 40px; height: 40px; border-radius: 50%;
  background: rgba(255,255,255,.2);
  backdrop-filter: blur(4px);
  display: flex; align-items: center; justify-content: center;
  font-size: 22px; font-weight: 300;
  animation: pulse 2s ease-in-out infinite;
  cursor: pointer;
}
.mini-stat {
  background: #fff;
  border-radius: 8px;
  padding: 6px 12px;
  text-align: center;
  flex: 1;
  min-width: 60px;
  box-shadow: 0 1px 2px rgba(0,0,0,.04);
}
.mini-label { display: block; font-size: 10px; color: #94a3b8; }
.mini-val { display: block; font-size: 14px; font-weight: 600; color: #3b82f6; margin-top: 2px; }
.bubble-wrap { padding: 0 12px; margin: 8px 0 4px; }
.bubble {
  background: #eff6ff; border: 1px solid #bfdbfe; border-radius: 12px;
  padding: 10px 14px; position: relative;
}
.bubble-arrow {
  position: absolute; top: -7px; left: 18%;
  width: 12px; height: 12px;
  background: #eff6ff; border-left: 1px solid #bfdbfe; border-top: 1px solid #bfdbfe;
  transform: rotate(45deg);
}
.bubble-title { font-size: 12px; font-weight: 600; color: #3b82f6; margin-bottom: 6px; }
.bubble-grid { display: flex; gap: 6px; }
.bubble-item { flex: 1; text-align: center; background: #fff; border-radius: 8px; padding: 4px 2px; }
.bub-icon { display: block; font-size: 14px; }
.bub-val { display: block; font-size: 15px; font-weight: 700; color: #1e293b; }
.bub-unit { display: block; font-size: 9px; color: #94a3b8; }
</style>
