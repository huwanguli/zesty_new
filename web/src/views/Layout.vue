<template>
  <div class="layout">
    <aside class="sidebar">
      <div class="sidebar-brand">
        <span class="brand-icon">⚡</span>
        <span class="brand-text">Zest</span>
      </div>
      <nav>
        <router-link to="/" class="nav-item" exact-active-class="active">
          <span class="nav-icon">◫</span> 概览
        </router-link>
        <router-link to="/cases" class="nav-item" active-class="active">
          <span class="nav-icon">▣</span> 用例管理
        </router-link>
        <router-link to="/suites" class="nav-item" active-class="active">
          <span class="nav-icon">⊞</span> 集合管理
        </router-link>
        <router-link to="/jobs" class="nav-item" active-class="active">
          <span class="nav-icon">⊟</span> 执行任务
        </router-link>
        <router-link to="/schedules" class="nav-item" active-class="active">
          <span class="nav-icon">◎</span> 定时任务
        </router-link>
      </nav>
      <div class="sidebar-footer">
        <div class="theme-toggle" @click="toggleTheme" :title="theme === 'dark' ? '切换浅色' : '切换深色'">
          <span class="theme-option" :class="{ on: theme === 'light' }">☀️ 浅色</span>
          <span class="theme-option" :class="{ on: theme === 'dark' }">🌙 深色</span>
        </div>
        <router-link to="/profile" class="nav-item" active-class="active">
          <span class="nav-icon">◉</span> {{ auth.username }}
        </router-link>
      </div>
    </aside>
    <main class="main">
      <router-view />
    </main>
  </div>
</template>

<script setup>
import { ref } from 'vue'
import { useAuthStore } from '../stores/auth'

const auth = useAuthStore()
const theme = ref(localStorage.getItem('theme') || 'dark')

function toggleTheme() {
  theme.value = theme.value === 'dark' ? 'light' : 'dark'
  localStorage.setItem('theme', theme.value)
  document.documentElement.setAttribute('data-theme', theme.value)
}
</script>

<style scoped>
.layout { display: flex; height: 100vh; }
.sidebar {
  width: 220px; background: var(--bg-secondary); border-right: 1px solid var(--border);
  display: flex; flex-direction: column; flex-shrink: 0;
}
.sidebar-brand {
  padding: 20px 20px 16px; display: flex; align-items: center; gap: 10px;
  border-bottom: 1px solid var(--border);
}
.brand-icon { font-size: 20px; }
.brand-text { font-size: 18px; font-weight: 700; color: var(--text-primary); }
nav { flex: 1; padding: 12px 8px; }
.nav-item {
  display: flex; align-items: center; gap: 10px; padding: 8px 12px; border-radius: var(--radius);
  color: var(--text-secondary); font-size: 14px; font-weight: 500; margin-bottom: 2px;
  text-decoration: none; transition: all 0.12s;
}
.nav-item:hover { background: var(--bg-hover); color: var(--text-primary); }
.nav-item.active { background: var(--accent-dim); color: var(--accent); }
.nav-icon { font-size: 16px; width: 20px; text-align: center; opacity: 0.7; }
.nav-item.active .nav-icon { opacity: 1; }
.sidebar-footer { padding: 12px 8px; border-top: 1px solid var(--border); }
.theme-toggle {
  display: flex; border: 1px solid var(--border); border-radius: var(--radius);
  overflow: hidden; margin-bottom: 8px;
}
.theme-option {
  flex: 1; padding: 6px 0; text-align: center; font-size: 12px;
  cursor: pointer; transition: all 0.15s; color: var(--text-muted);
  user-select: none;
}
.theme-option.on {
  background: var(--accent); color: #fff; font-weight: 600;
}
.theme-option:first-child { border-right: 1px solid var(--border); }
.main { flex: 1; overflow-y: auto; padding: 24px 32px; background: var(--bg-primary); }
</style>
