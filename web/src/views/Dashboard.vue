<template>
  <div>
    <div class="page-header"><h2>概览</h2></div>

    <div class="stats-row">
      <div class="stat-card" @click="$router.push('/cases')">
        <div class="stat-num">{{ stats.total_cases }}</div>
        <div class="stat-label">用例总数</div>
      </div>
      <div class="stat-card" @click="$router.push('/suites')">
        <div class="stat-num">{{ stats.total_suites }}</div>
        <div class="stat-label">集合总数</div>
      </div>
      <div class="stat-card" @click="$router.push('/jobs')">
        <div class="stat-num">{{ stats.total_jobs }}</div>
        <div class="stat-label">已完成任务</div>
      </div>
      <div class="stat-card">
        <div class="stat-num" :style="passRateColor">{{ (stats.pass_rate * 100).toFixed(1) }}%</div>
        <div class="stat-label">30天通过率</div>
      </div>
    </div>

    <div class="chart-row">
      <div class="chart-card">
        <div class="chart-title">近 7 天执行趋势</div>
        <div ref="trendChart" class="chart-box"></div>
      </div>
      <div class="chart-card">
        <div class="chart-title">失败 TOP5</div>
        <div ref="failChart" class="chart-box" style="height:220px"></div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import * as echarts from 'echarts'
import { getDashboardStats } from '../api/endpoints'

const stats = reactive({ total_cases: 0, total_suites: 0, total_jobs: 0, pass_rate: 0, total_duration: 0, trend: [], top_failures: [] })
const trendChart = ref(null)
const failChart = ref(null)

const passRateColor = computed(() => {
  const p = stats.pass_rate
  if (p >= 0.9) return 'color:var(--green)'
  if (p >= 0.7) return 'color:var(--orange)'
  return 'color:var(--red)'
})

async function load() {
  try {
    const res = await getDashboardStats()
    Object.assign(stats, res.data.data)
  } catch (e) {
    console.error('dashboard stats failed', e)
  }
}

function initTrendChart() {
  if (!trendChart.value || !stats.trend.length) return
  const chart = echarts.init(trendChart.value)
  chart.setOption({
    tooltip: { trigger: 'axis' },
    legend: { data: ['通过', '失败'], textStyle: { color: '#8b949e' }, bottom: 0 },
    grid: { left: 40, right: 20, top: 10, bottom: 30 },
    xAxis: { type: 'category', data: stats.trend.map(d => d.date.slice(5)), axisLine: { lineStyle: { color: '#30363d' } }, axisLabel: { color: '#8b949e' } },
    yAxis: { type: 'value', axisLine: { lineStyle: { color: '#30363d' } }, splitLine: { lineStyle: { color: '#21262d' } }, axisLabel: { color: '#8b949e' } },
    series: [
      { name: '通过', type: 'bar', stack: 'x', data: stats.trend.map(d => d.passed), itemStyle: { color: '#3fb950' }, barWidth: '50%' },
      { name: '失败', type: 'bar', stack: 'x', data: stats.trend.map(d => d.failed), itemStyle: { color: '#f85149' }, barWidth: '50%' },
    ],
    backgroundColor: 'transparent',
  })
}

function initFailChart() {
  if (!failChart.value || !stats.top_failures.length) return
  const chart = echarts.init(failChart.value)
  chart.setOption({
    tooltip: { trigger: 'axis', axisPointer: { type: 'shadow' } },
    grid: { left: 100, right: 40, top: 0, bottom: 0 },
    xAxis: { type: 'value', axisLine: { lineStyle: { color: '#30363d' } }, splitLine: { lineStyle: { color: '#21262d' } }, axisLabel: { color: '#8b949e' } },
    yAxis: { type: 'category', inverse: true, data: stats.top_failures.map(d => d.case_key), axisLine: { lineStyle: { color: '#30363d' } }, axisLabel: { color: '#58a6ff', fontFamily: 'JetBrains Mono, monospace', fontSize: 12 } },
    series: [{ type: 'bar', data: stats.top_failures.map(d => d.count), itemStyle: { color: '#f85149' }, barWidth: '60%' }],
    backgroundColor: 'transparent',
  })
}

onMounted(async () => {
  await load()
  initTrendChart()
  initFailChart()
})
</script>

<style scoped>
.stats-row { display: grid; grid-template-columns: repeat(4, 1fr); gap: 12px; margin-bottom: 20px; }
.stat-card {
  background: var(--bg-card); border: 1px solid var(--border); border-radius: var(--radius-lg);
  padding: 18px; cursor: pointer; transition: all 0.15s; text-align: center;
}
.stat-card:hover { border-color: var(--accent); background: var(--bg-hover); }
.stat-num { font-size: 28px; font-weight: 700; font-family: var(--font-mono); color: var(--accent); }
.stat-label { font-size: 12px; color: var(--text-muted); margin-top: 2px; }
.chart-row { display: grid; grid-template-columns: 1fr 1fr; gap: 16px; }
.chart-card { background: var(--bg-card); border: 1px solid var(--border); border-radius: var(--radius-lg); padding: 16px; }
.chart-title { font-size: 13px; font-weight: 600; color: var(--text-secondary); margin-bottom: 8px; }
.chart-box { width: 100%; height: 220px; }
</style>
