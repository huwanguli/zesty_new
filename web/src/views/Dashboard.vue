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
        <div class="stat-num">{{ stats.totalJobs }}</div>
        <div class="stat-label">总执行次数</div>
      </div>
      <div class="stat-card">
        <div class="stat-num" :style="'color:'+(passRate>=90 ? 'var(--green)' : passRate>=70 ? 'var(--orange)' : 'var(--red)')">{{ passRate.toFixed(1) }}%</div>
        <div class="stat-label">通过率（最近任务）</div>
      </div>
    </div>

    <div v-if="trend.length" class="section">
      <h3 class="section-title">最近 7 天趋势</h3>
      <div class="bar-row">
        <div v-for="d in trend" :key="d.date" class="bar-col">
          <div class="bar-stack">
            <div class="bar bar-pass" :style="{height: d.passPct + '%'}"></div>
          </div>
          <div class="bar-stack">
            <div class="bar bar-fail" :style="{height: d.failPct + '%'}"></div>
          </div>
          <div class="bar-label">{{ d.date.slice(5) }}</div>
          <div class="bar-count">{{ d.passed }}/{{ d.total }}</div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { getCases, getSuites, getJobs } from '../api/endpoints'

const stats = reactive({ cases: 0, suites: 0, totalJobs: 0 })
const passRate = ref(0)
const trend = ref([])

onMounted(async () => {
  try {
    const [cRes, sRes, jRes] = await Promise.all([
      getCases(), getSuites(), getJobs(1, 200)
    ])
    stats.cases = cRes.data.data.total || 0
    stats.suites = sRes.data.data.length || 0

    const jobs = jRes.data.data.list || jRes.data.data || []
    stats.totalJobs = jRes.data.data.total || jobs.length

    // Pass rate from recent completed jobs
    const completed = jobs.filter(j => j.status === 'completed')
    const totalResults = completed.reduce((s, j) => s + j.total, 0)
    const totalPassed = completed.reduce((s, j) => s + j.passed, 0)
    passRate.value = totalResults > 0 ? (totalPassed / totalResults * 100) : 0

    // 7-day trend
    const now = new Date()
    const days = []
    for (let i = 6; i >= 0; i--) {
      const d = new Date(now)
      d.setDate(d.getDate() - i)
      const key = d.toISOString().slice(0, 10)
      const dayJobs = jobs.filter(j => j.created_at && j.created_at.startsWith(key) && j.status === 'completed')
      const p = dayJobs.reduce((s, j) => s + j.passed, 0)
      const t = dayJobs.reduce((s, j) => s + j.total, 0)
      const f = t - p
      const max = Math.max(t, 1)
      days.push({
        date: key,
        total: t,
        passed: p,
        failed: f,
        passPct: (p / max) * 100,
        failPct: (f / max) * 100,
      })
    }
    trend.value = days
  } catch {}
})
</script>

<style scoped>
.stats-grid { display: grid; grid-template-columns: repeat(4, 1fr); gap: 12px; margin-bottom: 24px; }
.stat-card {
  background: var(--bg-card); border: 1px solid var(--border); border-radius: var(--radius-lg);
  padding: 20px; cursor: pointer; transition: all 0.15s; text-align: center;
}
.stat-card:hover { border-color: var(--accent); background: var(--bg-hover); }
.stat-num { font-size: 28px; font-weight: 700; font-family: var(--font-mono); color: var(--accent); }
.stat-label { font-size: 12px; color: var(--text-muted); margin-top: 2px; }
.section { margin-top: 16px; }
.section-title { font-size: 14px; color: var(--text-secondary); margin-bottom: 12px; }
.bar-row { display: flex; gap: 12px; }
.bar-col { flex: 1; display: flex; flex-direction: column; align-items: center; gap: 2px; }
.bar-stack { width: 100%; height: 120px; background: var(--bg-secondary); border-radius: 4px; display: flex; flex-direction: column-reverse; overflow: hidden; }
.bar { width: 100%; transition: height 0.3s; }
.bar-pass { background: var(--green); }
.bar-fail { background: var(--red); }
.bar-label { font-size: 11px; color: var(--text-muted); margin-top: 4px; }
.bar-count { font-size: 11px; color: var(--text-secondary); }
</style>
