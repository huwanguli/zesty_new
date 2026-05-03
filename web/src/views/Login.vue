<template>
  <div class="login-page">
    <div class="login-card">
      <div class="login-logo">⚡ Zest</div>
      <div class="login-subtitle">API Test Platform</div>
      <el-tabs v-model="mode" class="login-tabs">
        <el-tab-pane label="登录" name="login" />
        <el-tab-pane label="注册" name="register" />
      </el-tabs>
      <form @submit.prevent="handleSubmit">
        <el-input v-model="form.username" placeholder="用户名" size="large" style="margin-bottom:12px" />
        <el-input v-model="form.password" type="password" placeholder="密码" show-password size="large" style="margin-bottom:16px" />
        <button type="submit" class="submit-btn" :disabled="loading">
          {{ loading ? '...' : (mode === 'login' ? 'Sign In' : 'Create Account') }}
        </button>
      </form>
      <p v-if="error" class="login-error">{{ error }}</p>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const router = useRouter()
const auth = useAuthStore()
const mode = ref('login')
const loading = ref(false)
const error = ref('')
const form = reactive({ username: '', password: '' })

async function handleSubmit() {
  loading.value = true; error.value = ''
  try {
    if (mode.value === 'login') await auth.doLogin(form)
    else await auth.doRegister(form)
    router.replace('/')
  } catch (e) {
    error.value = e.response?.data?.msg || '请求失败'
  } finally { loading.value = false }
}
</script>

<style scoped>
.login-page {
  height: 100vh; display: flex; align-items: center; justify-content: center;
  background: var(--bg-primary);
  background-image:
    radial-gradient(ellipse at 20% 50%, rgba(31,111,235,0.04) 0%, transparent 50%),
    radial-gradient(ellipse at 80% 20%, rgba(63,185,80,0.03) 0%, transparent 50%);
}
.login-card { width: 360px; padding: 32px; }
.login-logo { text-align: center; font-size: 32px; font-weight: 700; color: var(--text-primary); margin-bottom: 4px; }
.login-subtitle { text-align: center; color: var(--text-muted); font-size: 13px; margin-bottom: 24px; }
.login-tabs { margin-bottom: 20px; }
.submit-btn {
  width: 100%; padding: 10px; background: #1f6feb; color: #fff; border: none;
  border-radius: var(--radius); font-size: 15px; font-weight: 600; cursor: pointer;
  transition: background 0.15s, box-shadow 0.15s;
}
.submit-btn:hover:not(:disabled) { background: #388bfd; box-shadow: 0 0 16px rgba(31,111,235,0.3); }
.submit-btn:disabled { opacity: 0.5; cursor: default; }
.login-error { color: var(--red); text-align: center; margin-top: 12px; font-size: 13px; }
</style>
