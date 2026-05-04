<template>
  <div>
    <div class="page-header">
      <h2>用例管理</h2>
      <div style="display:flex;gap:8px">
        <el-button v-if="selected.length" type="success" @click="runSelected">执行选中 ({{ selected.length }})</el-button>
        <el-button v-if="selected.length" type="danger" @click="batchDelete">删除选中 ({{ selected.length }})</el-button>
        <el-input v-model="search" placeholder="搜索标识/名称/路径..." size="small" style="width:200px" clearable @input="onSearch" />
        <el-button @click="showImport = true">导入</el-button>
        <el-button type="primary" @click="$router.push('/cases/new')">+ 创建用例</el-button>
      </div>
    </div>

    <el-table :data="cases" stripe v-loading="loading" @selection-change="onSelect">
      <el-table-column type="selection" width="40" />
      <el-table-column prop="case_key" label="标识" width="160">
        <template #default="{ row }"><span class="code">{{ row.case_key }}</span></template>
      </el-table-column>
      <el-table-column prop="name" label="名称" min-width="160" />
      <el-table-column prop="method" label="方法" width="70">
        <template #default="{ row }"><span :class="methodClass(row.method)" class="method-tag">{{ row.method }}</span></template>
      </el-table-column>
      <el-table-column label="地址" min-width="280">
        <template #default="{ row }"><span style="color:var(--text-muted);font-size:12px;font-family:var(--font-mono)">{{ row.base_url }}{{ row.path }}</span></template>
      </el-table-column>
      <el-table-column label="最近执行" width="100">
        <template #default="{ row }">
          <span v-if="row.latest_status && row.latest_job_id"
            :class="'badge-'+row.latest_status"
            style="cursor:pointer"
            @click="$router.push('/jobs/'+row.latest_job_id)">{{ row.latest_status }}</span>
          <span v-else style="color:var(--text-muted);font-size:12px">—</span>
        </template>
      </el-table-column>
      <el-table-column label="执行时间" width="160">
        <template #default="{ row }">
          <span v-if="row.latest_run_at" style="color:var(--text-muted);font-size:12px">{{ row.latest_run_at }}</span>
          <span v-else style="color:var(--text-muted);font-size:12px">—</span>
        </template>
      </el-table-column>
      <el-table-column label="操作" width="200" fixed="right">
        <template #default="{ row }">
          <el-button size="small" type="success" :loading="running === row.id" @click="runSingle(row)">▶</el-button>
          <el-button size="small" @click="$router.push(`/cases/${row.id}`)">编辑</el-button>
          <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>
    <el-empty v-if="!cases.length && !loading" description="暂无用例" :image-size="60" />

    <div style="display:flex;justify-content:center;margin-top:16px" v-if="total > pageSize">
      <el-pagination v-model:current-page="page" :page-size="pageSize" :total="total" layout="prev,pager,next" @current-change="load" />
    </div>

    <ImportDialog v-model="showImport" @done="load" />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getCases, deleteCase, runJob } from '../../api/endpoints'
import { ElMessageBox, ElMessage } from 'element-plus'
import ImportDialog from './ImportDialog.vue'

const router = useRouter()
const cases = ref([])
const loading = ref(false)
const page = ref(1)
const total = ref(0)
const pageSize = 20
const selected = ref([])
const running = ref(null)
const showImport = ref(false)
const search = ref('')
let searchTimer = null

function methodClass(m) {
  return { GET: 'method-get', POST: 'method-post', PUT: 'method-put', DELETE: 'method-del' }[m] || ''
}

async function load() {
  loading.value = true
  try {
    const res = await getCases(page.value, pageSize, search.value)
    cases.value = res.data.data.list || res.data.data || []
    total.value = res.data.data.total || 0
    selected.value = []
  } finally { loading.value = false }
}

function onSelect(rows) { selected.value = rows }

function onSearch() {
  clearTimeout(searchTimer)
  searchTimer = setTimeout(() => { page.value = 1; load() }, 300)
}

async function runSingle(row) {
  running.value = row.id
  try {
    const name = window.prompt('任务名称（可选）', row.name) || ''
    const res = await runJob({ case_ids: [row.id], name })
    router.push(`/jobs/${res.data.data.job_id}`)
  } catch (e) {
    ElMessage.error(e.response?.data?.msg || '执行失败')
  } finally { running.value = null }
}

async function runSelected() {
  try {
    const name = window.prompt('任务名称（可选）') || ''
    const ids = selected.value.map(r => r.id)
    const res = await runJob({ case_ids: ids, name })
    router.push(`/jobs/${res.data.data.job_id}`)
  } catch (e) {
    ElMessage.error(e.response?.data?.msg || '执行失败')
  }
}

async function batchDelete() {
  try {
    await ElMessageBox.confirm(`确定删除选中的 ${selected.value.length} 个用例？`, '确认', { type: 'warning' })
    for (const row of selected.value) {
      await deleteCase(row.id).catch(() => {})
    }
    ElMessage.success('已删除')
    load()
  } catch {}
}

async function handleDelete(row) {
  try {
    await ElMessageBox.confirm(`确定删除用例 "${row.name}"？`, '确认', { type: 'warning' })
    await deleteCase(row.id)
    ElMessage.success('已删除')
    load()
  } catch {}
}

onMounted(load)
</script>

<style scoped>
.method-tag { display: inline-block; padding: 1px 6px; border-radius: 3px; font-size: 11px; font-weight: 700; font-family: var(--font-mono); letter-spacing: 0.5px; }
.method-get { color: var(--green); background: var(--green-dim); }
.method-post { color: var(--accent); background: var(--accent-dim); }
.method-put { color: var(--orange); background: var(--orange-dim); }
.method-del { color: var(--red); background: var(--red-dim); }
</style>
