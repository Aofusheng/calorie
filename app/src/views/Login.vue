<template>
  <div class="page" style="min-height:100vh;background:linear-gradient(135deg,#3b82f6,#8b5cf6);display:flex;align-items:center;justify-content:center;padding:24px">
    <div style="width:100%;max-width:400px;background:#fff;border-radius:20px;padding:32px 24px;box-shadow:0 20px 60px rgba(0,0,0,.15)">
      <div style="text-align:center;margin-bottom:24px">
        <div style="font-size:48px;margin-bottom:8px">{{ Icons.salad }}</div>
        <h1 style="margin:0;font-size:20px;font-weight:700;color:#1e293b">卡路里向导平台</h1>
        <p style="margin:4px 0 0;font-size:13px;color:#94a3b8">科学饮食，从记录开始</p>
      </div>
      <van-tabs v-model:active="tabActive" color="#3b82f6" style="--van-tabs-line-height:40px">
        <van-tab title="登录">
          <van-form @submit="handleLogin" style="margin-top:16px">
            <van-field v-model="form.username" label="用户名" placeholder="请输入用户名" :rules="[{required:true,message:'请输入用户名'}]" clearable />
            <van-field v-model="form.password" type="password" label="密码" placeholder="请输入密码" :rules="[{required:true,message:'请输入密码'}]" clearable />
            <div style="margin:20px 0">
              <van-button round block type="primary" native-type="submit" style="height:44px;font-size:16px;border-radius:22px">登 录</van-button>
            </div>
          </van-form>
        </van-tab>
        <van-tab title="注册">
          <van-form @submit="handleRegister" style="margin-top:16px">
            <van-field v-model="reg.email" label="邮箱" placeholder="请输入邮箱" :rules="[{required:true,message:'请输入邮箱'}]" clearable />
            <van-field v-model="reg.username" label="用户名" placeholder="请输入用户名" :rules="[{required:true,message:'请输入用户名'}]" clearable />
            <van-field v-model="reg.password" type="password" label="密码" placeholder="请输入密码" :rules="[{required:true,message:'请输入密码'}]" clearable />
            <div style="margin:20px 0">
              <van-button round block type="success" native-type="submit" style="height:44px;font-size:16px;border-radius:22px">注 册</van-button>
            </div>
          </van-form>
        </van-tab>
      </van-tabs>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { showSuccessToast, showFailToast } from 'vant'
import { authApi } from '@/api'
import { Icons } from '@/config/icons'

const router = useRouter()
const tabActive = ref(0)
const form = reactive({ username: '', password: '' })
const reg = reactive({ email: '', username: '', password: '' })

const handleLogin = async () => {
  try {
    const r: any = await authApi.login(form.username, form.password)
    if (r.success && r.data?.token) {
      localStorage.setItem('token', r.data.token)
      localStorage.setItem('username', r.data.username)
      localStorage.setItem('role', r.data.role || 'user')
      showSuccessToast('登录成功')
      router.replace('/diet')
    }
  } catch (e: any) { showFailToast(e?.response?.data?.error || '登录失败') }
}

const handleRegister = async () => {
  try {
    const r: any = await authApi.register(reg.email, reg.username, reg.password)
    if (r.success) { showSuccessToast('注册成功，请登录'); tabActive.value = 0; reg.email = ''; reg.username = ''; reg.password = '' }
  } catch (e: any) { showFailToast(e?.response?.data?.error || '注册失败') }
}
</script>
