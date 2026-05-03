<template>
  <div>
    <div class="page-header"><h2>个人中心</h2></div>
    <el-card style="max-width:480px">
      <div style="display:flex;align-items:center;gap:16px;margin-bottom:24px">
        <div style="width:56px;height:56px;background:var(--accent-dim);border-radius:50%;
          display:flex;align-items:center;justify-content:center;font-size:24px;font-weight:700;color:var(--accent)">
          {{ auth.username.charAt(0).toUpperCase() }}
        </div>
        <div>
          <div style="font-size:18px;font-weight:600;color:var(--text-primary)">{{ auth.username }}</div>
          <div style="font-size:13px;color:var(--text-muted)">角色: {{ auth.role || 'user' }}</div>
        </div>
      </div>
      <div style="display:flex;flex-direction:column;gap:12px;color:var(--text-secondary);font-size:13px">
        <div style="display:flex;justify-content:space-between">
          <span>用户名</span>
          <span class="code">{{ auth.username }}</span>
        </div>
        <div style="display:flex;justify-content:space-between">
          <span>角色</span>
          <span>{{ auth.role || 'user' }}</span>
        </div>
        <div style="display:flex;justify-content:space-between">
          <span>Token</span>
          <span class="code" style="max-width:280px;overflow:hidden;text-overflow:ellipsis;white-space:nowrap">{{ auth.token.slice(0,20) }}...</span>
        </div>
      </div>
      <div style="margin-top:24px;padding-top:16px;border-top:1px solid var(--border)">
        <button class="logout-btn" @click="handleLogout">退出登录</button>
      </div>
    </el-card>
  </div>
</template>

<script setup>
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'
const router = useRouter()
const auth = useAuthStore()
function handleLogout() { auth.logout(); router.replace('/login') }
</script>

<style scoped>
.logout-btn {
  width: 100%; padding: 8px; background: transparent; color: var(--red);
  border: 1px solid var(--red); border-radius: var(--radius); font-size: 14px;
  cursor: pointer; transition: all 0.15s;
}
.logout-btn:hover { background: var(--red-dim); }
</style>
