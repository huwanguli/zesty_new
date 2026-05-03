<template>
  <div>
    <div class="page-header"><h2>概览</h2></div>
    <div class="stats-grid">
      <div class="stat-card" @click="$router.push('/cases')">
        <div class="stat-num">{{ stats.cases }}</div>
        <div class="stat-label">用例总数</div>
      </div>
      <div class="stat-card" @click="$router.push('/suites')">
        <div class="stat-num">{{ stats.suites }}</div>
        <div class="stat-label">集合总数</div>
      </div>
      <div class="stat-card" @click="$router.push('/jobs')">
        <div class="stat-num">{{ stats.jobs }}</div>
        <div class="stat-label">执行任务</div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { reactive, onMounted } from 'vue'
import { getCases, getSuites, getJobs } from '../api/endpoints'
const stats = reactive({ cases: 0, suites: 0, jobs: 0 })
onMounted(async () => {
  try {
    const [c, s, j] = await Promise.all([getCases(), getSuites(), getJobs()])
    stats.cases = c.data.data.total || c.data.data.length || 0
    stats.suites = s.data.data.length || 0
    stats.jobs = j.data.data.total || j.data.data.length || 0
  } catch {}
})
</script>

<style scoped>
.stats-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 16px; }
.stat-card {
  background: var(--bg-card); border: 1px solid var(--border); border-radius: var(--radius-lg);
  padding: 24px; cursor: pointer; transition: all 0.15s;
}
.stat-card:hover { border-color: var(--accent); background: var(--bg-hover); }
.stat-num { font-size: 36px; font-weight: 700; color: var(--accent); font-family: var(--font-mono); }
.stat-label { font-size: 13px; color: var(--text-muted); margin-top: 4px; }
</style>
