<template>
  <div class="login-page">
    <div class="login-bg">
      <div class="bg-orb orb1"></div>
      <div class="bg-orb orb2"></div>
      <div class="bg-orb orb3"></div>
    </div>

    <div class="login-container">
      <div class="login-card glass-card">
        <div class="brand">
          <div class="brand-icon">🎁</div>
          <h1 class="brand-name">礼数 Gifty</h1>
          <p class="brand-sub">智能电子礼簿，礼往来，心有数</p>
        </div>

        <el-tabs v-model="activeTab" class="login-tabs">
          <el-tab-pane label="登录" name="login">
            <el-form ref="loginFormRef" :model="loginForm" :rules="loginRules" @submit.prevent="handleLogin">
              <el-form-item prop="username">
                <el-input v-model="loginForm.username" placeholder="用户名" prefix-icon="User" size="large" />
              </el-form-item>
              <el-form-item prop="password">
                <el-input v-model="loginForm.password" placeholder="密码" prefix-icon="Lock" type="password" show-password size="large" @keyup.enter="handleLogin" />
              </el-form-item>
              <el-button type="primary" size="large" :loading="loading" @click="handleLogin" class="login-btn w-full mt-2">
                登 录
              </el-button>
            </el-form>
          </el-tab-pane>

          <el-tab-pane label="注册" name="register">
            <el-form ref="regFormRef" :model="regForm" :rules="regRules" @submit.prevent="handleRegister">
              <el-form-item prop="username">
                <el-input v-model="regForm.username" placeholder="用户名（3-32字符）" prefix-icon="User" size="large" />
              </el-form-item>
              <el-form-item prop="nickname">
                <el-input v-model="regForm.nickname" placeholder="昵称（可选）" prefix-icon="Avatar" size="large" />
              </el-form-item>
              <el-form-item prop="password">
                <el-input v-model="regForm.password" placeholder="密码（≥6位）" prefix-icon="Lock" type="password" show-password size="large" />
              </el-form-item>
              <el-button type="primary" size="large" :loading="loading" @click="handleRegister" class="login-btn w-full mt-2">
                注 册
              </el-button>
            </el-form>
          </el-tab-pane>
        </el-tabs>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/stores/user.js'

const router = useRouter()
const userStore = useUserStore()

const activeTab = ref('login')
const loading = ref(false)

const loginForm = reactive({ username: '', password: '' })
const regForm = reactive({ username: '', nickname: '', password: '' })
const loginFormRef = ref()
const regFormRef = ref()

const loginRules = {
  username: [{ required: true, message: '请输入用户名', trigger: 'blur' }],
  password: [{ required: true, message: '请输入密码', trigger: 'blur' }],
}
const regRules = {
  username: [
    { required: true, message: '请输入用户名', trigger: 'blur' },
    { min: 3, max: 32, message: '用户名为3-32个字符', trigger: 'blur' },
  ],
  password: [
    { required: true, message: '请输入密码', trigger: 'blur' },
    { min: 6, message: '密码至少6位', trigger: 'blur' },
  ],
}

async function handleLogin() {
  await loginFormRef.value?.validate()
  loading.value = true
  try {
    await userStore.login(loginForm.username, loginForm.password)
    ElMessage.success('登录成功，欢迎回来！')
    router.push('/dashboard')
  } catch {
    // Error handled by request interceptor
  } finally {
    loading.value = false
  }
}

async function handleRegister() {
  await regFormRef.value?.validate()
  loading.value = true
  try {
    await userStore.register(regForm)
    ElMessage.success('注册成功，已自动登录！')
    router.push('/dashboard')
  } catch {
    // Error handled by request interceptor
  } finally {
    loading.value = false
  }
}
</script>

<style scoped>
.login-page {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  position: relative;
  overflow: hidden;
  background: var(--bg-dark);
}

.login-bg {
  position: fixed;
  inset: 0;
  overflow: hidden;
  pointer-events: none;
}

.bg-orb {
  position: absolute;
  border-radius: 50%;
  filter: blur(80px);
  opacity: 0.25;
}
.orb1 { width: 500px; height: 500px; background: #6366f1; top: -100px; left: -100px; animation: float 8s ease-in-out infinite; }
.orb2 { width: 400px; height: 400px; background: #8b5cf6; bottom: -80px; right: -80px; animation: float 10s ease-in-out infinite reverse; }
.orb3 { width: 300px; height: 300px; background: #06b6d4; top: 40%; left: 60%; animation: float 6s ease-in-out infinite; }

@keyframes float {
  0%, 100% { transform: translateY(0px) scale(1); }
  50% { transform: translateY(-20px) scale(1.05); }
}

.login-container {
  position: relative;
  z-index: 10;
  width: 100%;
  max-width: 420px;
  padding: 24px;
}

.login-card {
  padding: 40px 36px;
}

.brand {
  text-align: center;
  margin-bottom: 32px;
}

.brand-icon {
  font-size: 48px;
  filter: drop-shadow(0 0 20px rgba(99, 102, 241, 0.6));
  animation: pulse 2s ease-in-out infinite;
}

@keyframes pulse {
  0%, 100% { transform: scale(1); }
  50% { transform: scale(1.08); }
}

.brand-name {
  font-size: 28px;
  font-weight: 700;
  margin-top: 8px;
  background: linear-gradient(135deg, #e2e8f0, #818cf8);
  -webkit-background-clip: text;
  -webkit-text-fill-color: transparent;
  background-clip: text;
}

.brand-sub {
  font-size: 13px;
  color: var(--text-secondary);
  margin-top: 4px;
}

.login-tabs :deep(.el-tabs__item) {
  color: var(--text-secondary);
  font-size: 15px;
}
.login-tabs :deep(.el-tabs__item.is-active) {
  color: var(--primary-light);
}
.login-tabs :deep(.el-tabs__active-bar) {
  background: var(--primary);
}
.login-tabs :deep(.el-tabs__nav-wrap::after) {
  background: var(--border-color);
}

.login-btn {
  background: linear-gradient(135deg, #6366f1, #4f46e5) !important;
  border: none !important;
  font-size: 16px;
  letter-spacing: 4px;
  height: 46px;
  transition: all 0.2s;
}
.login-btn:hover {
  box-shadow: 0 8px 24px rgba(99, 102, 241, 0.45);
  transform: translateY(-1px);
}
</style>
