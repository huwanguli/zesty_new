<template>
  <div>
    <div class="page-header">
      <h2>任务详情</h2>
      <div style="display:flex;gap:8px;align-items:center">
        <span :class="'badge-'+job.status" style="font-size:14px;padding:4px 12px">{{ job.status }}</span>
        <el-button v-if="job.status === 'completed'" size="small" @click="openReport">下载报告</el-button>
      </div>
    </div>

    <div class="job-summary">
      <div class="summary-item"><span class="summary-label">名称</span><span>{{ job.name || '—' }}</span></div>
      <div class="summary-item"><span class="summary-label">Job ID</span><span class="code" style="font-size:12px">{{ job.job_id?.slice(0,18) }}...</span></div>
      <div class="summary-item"><span class="summary-label">类型</span><span>{{ job.run_type }}</span></div>
      <div class="summary-item"><span class="summary-label">结果</span>
        <span style="color:var(--green);font-weight:600">{{ job.passed }}</span>
        <span style="color:var(--text-muted)"> / </span>
        <span style="color:var(--red);font-weight:600">{{ job.failed }}</span>
        <span style="color:var(--text-muted)"> / </span>
        <span style="color:var(--text-muted)">{{ job.total }}</span>
      </div>
    </div>

    <h3 style="font-size:15px;color:var(--text-primary);margin:20px 0 10px">用例结果</h3>
    <el-table :data="results" stripe>
      <el-table-column prop="case_key" label="标识">
        <template #default="{ row }"><span class="code">{{ row.case_key }}</span></template>
      </el-table-column>
      <el-table-column prop="case_name" label="名称" min-width="140" />
      <el-table-column label="状态" width="90">
        <template #default="{ row }">
          <span :class="'badge-'+row.status">{{ row.status }}</span>
        </template>
      </el-table-column>
      <el-table-column prop="error_message" label="错误信息" min-width="250">
        <template #default="{ row }">
          <div v-if="row.error_message" style="color:var(--red);font-size:13px;margin-bottom:4px">{{ row.error_message }}</div>
          <template v-if="row.response_snapshot">
            <div style="color:var(--text-muted);font-size:11px;margin-bottom:2px">
              状态码: <span :style="row.response_snapshot.status_code >= 400 ? 'color:var(--red)' : 'color:var(--green)'">{{ row.response_snapshot.status_code }}</span>
            </div>
            <pre class="resp-preview">{{ formatResp(row.response_snapshot) }}</pre>
          </template>
        </template>
      </el-table-column>
      <el-table-column prop="duration_ms" label="耗时" width="90">
        <template #default="{ row }">{{ row.duration_ms }}ms</template>
      </el-table-column>
    </el-table>

    <el-empty v-if="!results.length" description="暂无结果" :image-size="60" />

    <div v-if="job.status === 'running'" style="text-align:center;margin-top:16px">
      <el-alert type="warning" :closable="false" title="执行中，每 2 秒自动刷新..." />
    </div>
  </div>
</template>

<script setup>
import { reactive, ref, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { getJob } from '../../api/endpoints'
import { ElMessage } from 'element-plus'

const route = useRoute()
const job = reactive({ job_id: '', name: '', status: '', total: 0, passed: 0, failed: 0, run_type: '' })
const results = ref([])
let timer = null

async function load() {
  try {
    const res = await getJob(route.params.id)
    const d = res.data.data
    Object.assign(job, d.job || {})
    results.value = d.results || []
    if (job.status === 'completed' || job.status === 'failed') clearInterval(timer)
  } catch { ElMessage.error('加载失败') }
}

onMounted(() => { load(); timer = setInterval(load, 2000) })
onUnmounted(() => clearInterval(timer))

function openReport() {
  const base = 'http://localhost:9090'
  window.open(`${base}/api/jobs/${route.params.id}/report`)
}

function formatResp(snapshot) {
  try {
    const body = snapshot.body || snapshot.raw
    if (typeof body === 'object') return JSON.stringify(body, null, 2)
    return String(body).substring(0, 500)
  } catch { return '' }
}
</script>

<style scoped>
.job-summary { display: flex; gap: 32px; padding: 16px 20px; background: var(--bg-card); border: 1px solid var(--border); border-radius: var(--radius-lg); margin-bottom: 4px; }
.summary-item { display: flex; flex-direction: column; gap: 4px; }
.summary-label { font-size: 12px; color: var(--text-muted); text-transform: uppercase; letter-spacing: 0.5px; }
.resp-preview {
  font-family: var(--font-mono); font-size: 11px; line-height: 1.4;
  color: var(--text-secondary); background: var(--bg-secondary);
  padding: 6px 8px; border-radius: var(--radius); border: 1px solid var(--border);
  max-height: 140px; overflow: auto; white-space: pre-wrap; word-break: break-all;
  margin: 0;
}
</style>
