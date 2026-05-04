<template>
  <div>
    <div class="page-header">
      <h2>集合管理</h2>
      <div style="display:flex;gap:8px">
        <el-input v-model="search" placeholder="搜索名称..." size="small" style="width:180px" clearable />
        <el-button type="primary" @click="openCreate">+ 创建集合</el-button>
      </div>
    </div>

    <el-table :data="filteredSuites" stripe v-loading="loading">
      <el-table-column label="名称" min-width="160">
        <template #default="{ row }">
          <a class="suite-name-link" @click.prevent="$router.push(`/suites/${row.id}`)">{{ row.name }}</a>
        </template>
      </el-table-column>
      <el-table-column prop="description" label="描述" min-width="200" />
      <el-table-column label="用例数" width="80">
        <template #default="{ row }">{{ row.cases?.length || 0 }}</template>
      </el-table-column>
      <el-table-column label="fail_fast" width="100">
        <template #default="{ row }"><el-tag :type="row.fail_fast ? 'danger' : 'info'" size="small">{{ row.fail_fast ? 'ON' : 'OFF' }}</el-tag></template>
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
      <el-table-column label="操作" width="260" fixed="right">
        <template #default="{ row }">
          <el-button size="small" type="success" @click="handleRun(row)">▶ 执行</el-button>
          <el-button size="small" @click="$router.push(`/suites/${row.id}`)">详情</el-button>
          <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- Create Suite Dialog with Case Selection -->
    <el-dialog v-model="showCreate" title="创建集合" width="640px">
      <el-form>
        <el-form-item label="名称">
          <el-input v-model="newSuite.name" placeholder="集合名称" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="newSuite.description" type="textarea" :rows="2" placeholder="描述（可选）" />
        </el-form-item>
        <el-form-item label="fail_fast">
          <el-switch v-model="newSuite.fail_fast" />
        </el-form-item>
        <el-form-item label="选择用例">
          <div class="case-selector">
            <div class="selector-list">
              <div v-for="c in allCases" :key="c.id" class="selector-item"
                :class="{ selected: selectedCaseIds.has(c.id) }"
                @click="toggleCase(c.id)">
                <span class="code" style="margin-right:8px">{{ c.case_key }}</span>
                <span style="flex:1">{{ c.name }}</span>
                <span :class="'method-tag method-'+(c.method||'GET').toLowerCase()">{{ c.method }}</span>
              </div>
              <el-empty v-if="!allCases.length" description="暂无可用用例" :image-size="60" />
            </div>
            <div style="margin-top:8px;color:var(--text-muted);font-size:12px">
              已选 {{ selectedCaseIds.size }} 个用例
            </div>
          </div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreate = false">取消</el-button>
        <el-button type="primary" @click="doCreate" :loading="creating">创建</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getSuites, createSuite, deleteSuite, runJob, getCases } from '../../api/endpoints'
import { ElMessageBox, ElMessage } from 'element-plus'

const router = useRouter()
const suites = ref([])
const loading = ref(false)
const search = ref('')
const filteredSuites = computed(() => {
  if (!search.value) return suites.value
  const q = search.value.toLowerCase()
  return suites.value.filter(s => s.name.toLowerCase().includes(q) || (s.description || '').toLowerCase().includes(q))
})
const showCreate = ref(false)
const creating = ref(false)
const allCases = ref([])
const selectedCaseIds = ref(new Set())
const newSuite = reactive({ name: '', description: '', fail_fast: false })

async function load() {
  loading.value = true
  try { const res = await getSuites(); suites.value = res.data.data || [] }
  finally { loading.value = false }
}

async function openCreate() {
  selectedCaseIds.value = new Set()
  newSuite.name = ''; newSuite.description = ''; newSuite.fail_fast = false
  try {
    const res = await getCases(1, 200)
    allCases.value = res.data.data.list || res.data.data || []
  } catch { allCases.value = [] }
  showCreate.value = true
}

function toggleCase(id) {
  if (selectedCaseIds.value.has(id)) selectedCaseIds.value.delete(id)
  else selectedCaseIds.value.add(id)
}

async function doCreate() {
  creating.value = true
  try {
    const res = await createSuite(newSuite)
    const suiteId = res.data.data.id
    for (const caseId of selectedCaseIds.value) {
      await (await import('../../api/endpoints')).addCaseToSuite(suiteId, caseId)
    }
    ElMessage.success('创建成功')
    showCreate.value = false
    load()
  } catch (e) {
    ElMessage.error(e.response?.data?.msg || '创建失败')
  } finally { creating.value = false }
}

async function handleRun(row) {
  try {
    await ElMessageBox.confirm(`执行集合 "${row.name}"？`, '确认')
    const name = window.prompt('任务名称（可选）', row.name) || ''
    const res = await runJob({ suite_id: row.id, name })
    router.push(`/jobs/${res.data.data.job_id}`)
  } catch {}
}

async function handleDelete(row) {
  try {
    await ElMessageBox.confirm(`删除集合 "${row.name}"？`, '确认', { type: 'warning' })
    await deleteSuite(row.id)
    ElMessage.success('已删除')
    load()
  } catch {}
}

onMounted(load)
</script>

<style scoped>
.case-selector { max-height: 280px; }
.selector-list { max-height: 220px; overflow-y: auto; border: 1px solid var(--border); border-radius: var(--radius); }
.selector-item {
  display: flex; align-items: center; padding: 8px 12px; cursor: pointer;
  transition: background 0.1s; border-bottom: 1px solid var(--border);
  font-size: 13px;
}
.selector-item:last-child { border-bottom: none; }
.selector-item:hover { background: var(--bg-hover); }
.selector-item.selected { background: var(--accent-dim); }
.method-tag {
  display: inline-block; padding: 1px 6px; border-radius: 3px;
  font-size: 11px; font-weight: 700; font-family: var(--font-mono);
}
.method-get { color: var(--green); background: var(--green-dim); }
.method-post { color: var(--accent); background: var(--accent-dim); }
.method-put { color: var(--orange); background: var(--orange-dim); }
.method-delete { color: var(--red); background: var(--red-dim); }
.suite-name-link { color: var(--accent); cursor: pointer; font-weight: 500; }
.suite-name-link:hover { text-decoration: underline; }
</style>
