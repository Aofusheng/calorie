<template>
  <div class="login-page">
    <div class="login-card">
      <h2>🍽 卡路里向导平台</h2>

      <el-tabs v-model="activeTab" stretch style="margin-top: 20px">
        <!-- 登录 -->
        <el-tab-pane label="登录" name="login">
          <el-form ref="formRef" :model="form" :rules="rules" style="margin-top: 10px">
            <el-form-item prop="username">
              <el-input v-model="form.username" placeholder="用户名" prefix-icon="UserFilled" />
            </el-form-item>
            <el-form-item prop="password">
              <el-input v-model="form.password" type="password" placeholder="密码" prefix-icon="Lock" show-password />
            </el-form-item>
            <el-form-item>
              <el-button type="primary" style="width: 100%" @click="handleLogin">登 录</el-button>
            </el-form-item>
          </el-form>
          <div class="login-tip">测试账号: admin / admin123</div>
        </el-tab-pane>

        <!-- 注册 -->
        <el-tab-pane label="注册" name="register">
          <el-form ref="registerFormRef" :model="registerForm" :rules="registerRules" style="margin-top: 10px">
            <el-form-item prop="email">
              <el-input v-model="registerForm.email" placeholder="邮箱" prefix-icon="Message" />
            </el-form-item>
            <el-form-item prop="username">
              <el-input v-model="registerForm.username" placeholder="用户名" prefix-icon="UserFilled" />
            </el-form-item>
            <el-form-item prop="password">
              <el-input v-model="registerForm.password" type="password" placeholder="密码" prefix-icon="Lock" show-password />
            </el-form-item>
            <el-form-item>
              <el-button type="success" style="width: 100%" @click="handleRegister">注 册</el-button>
            </el-form-item>
          </el-form>
        </el-tab-pane>
      </el-tabs>
    </div>
  </div>
</template>

<script setup lang="ts">
import { reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import type { FormInstance } from 'element-plus'
import { authApi } from '@/api'

const router = useRouter()
const activeTab = ref('login')

// 登录表单
const formRef = ref<FormInstance>()
const form = reactive({ username: '', password: '' })
const rules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
}

// 注册表单
const registerFormRef = ref<FormInstance>()
const registerForm = reactive({ email: '', username: '', password: '' })
const registerRules = {
  email: [{ required: true, message: '请输入邮箱', trigger: 'blur' }],
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
}

const handleLogin = async () => {
  try {
    const valid = await formRef.value?.validate().catch(() => false)
    if (!valid) { ElMessage.warning('请填写用户名和密码'); return }
  } catch (e) { console.warn('[Login] 校验跳过:', e) }

  try {
    const res: any = await authApi.login(form.username, form.password)
    if (res.success && res.data?.token) {
      localStorage.setItem('token', res.data.token)
      localStorage.setItem('username', res.data.username)
      localStorage.setItem('role', res.data.role || 'user')
      ElMessage.success('登录成功')
      router.replace('/user')
      return
    }
  } catch (e: any) {
    const errData = e?.response?.data
    if (errData?.error) {
      ElMessage.error(errData.error)
      return
    }
    console.warn('[Login] 后端不可用:', e)
  }

  // 降级模拟登录（仅后端离线时）
  ElMessage.error('无法连接服务器，请检查后端是否启动')
  return
}

const handleRegister = async () => {
  try {
    const valid = await registerFormRef.value?.validate().catch(() => false)
    if (!valid) { ElMessage.warning('请填写完整信息'); return }
  } catch (e) { console.warn('[Register] 校验跳过:', e) }

  try {
    const res: any = await authApi.register(registerForm.email, registerForm.username, registerForm.password)
    if (res.success) {
      ElMessage.success('注册成功，请登录')
      registerForm.email = ''
      registerForm.username = ''
      registerForm.password = ''
      activeTab.value = 'login'
      return
    }
    if (res.error) { ElMessage.error(res.error); return }
  } catch (e: any) {
    const errMsg = e?.response?.data?.error || e?.message || '注册失败'
    ElMessage.error(errMsg)
    console.warn('[Register] 注册失败:', e)
  }
}
</script>

<style scoped>
.login-page {
  height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
}
.login-card {
  width: 420px;
  padding: 40px;
  background: white;
  border-radius: 12px;
  box-shadow: 0 8px 32px rgba(0,0,0,0.1);
  text-align: center;
}
.login-card h2 {
  margin: 0;
  color: #303133;
}
.login-tip {
  margin-top: 12px;
  color: #909399;
  font-size: 12px;
}
</style>
