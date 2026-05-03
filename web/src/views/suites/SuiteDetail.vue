<template>
  <div>
    <div class="page-header">
      <h2>{{ suite.name }}</h2>
      <div style="display:flex;gap:8px">
        <el-button type="success" @click="handleRun">▶ 执行</el-button>
        <el-button @click="openAddCase">+ 添加用例</el-button>
      </div>
    </div>
    <p v-if="suite.description" style="color:var(--text-muted);margin-bottom:16px">{{ suite.description }}</p>

    <el-table :data="suite.cases || []" stripe>
      <el-table-column label="#" width="50">
        <template #default="{ $index }">{{ $index + 1 }}</template>
      </el-table-column>
      <el-table-column prop="case.case_key" label="标识">
        <template #default="{ row }"><span class="code">{{ row.case?.case_key }}</span></template>
      </el-table-column>
      <el-table-column prop="case.name" label="名称" />
      <el-table-column label="方法" width="80">
        <template #default="{ row }">
          <span :class="'method-tag method-'+(row.case?.method||'GET').toLowerCase()">{{ row.case?.method }}</span>
        </template>
      </el-table-column>
      <el-table-column label="路径" min-width="200">
        <template #default="{ row }"><span class="code" style="font-size:12px">{{ row.case?.path }}</span></template>
      </el-table-column>
      <el-table-column label="操作" width="80">
        <template #default="{ row }">
          <el-button size="small" type="danger" @click="handleRemove(row)">移除</el-button>
        </template>
      </el-table-column>
    </el-table>
    <el-empty v-if="!suite.cases?.length" description="暂无用例" :image-size="60" />

    <!-- Add Case Dialog -->
    <el-dialog v-model="showAddCase" title="选择用例" width="600px">
      <div class="case-selector">
        <div class="selector-list">
          <div v-for="c in availableCases" :key="c.id" class="selector-item" @click="doAddCase(c.id)">
            <span class="code" style="margin-right:8px">{{ c.case_key }}</span>
            <span style="flex:1">{{ c.name }}</span>
            <span :class="'method-tag method-'+(c.method||'GET').toLowerCase()">{{ c.method }}</span>
            <el-button size="small" style="margin-left:8px">+ 添加</el-button>
          </div>
          <el-empty v-if="!availableCases.length" description="没有可添加的用例" :image-size="60" />
        </div>
      </div>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getSuite, getCases, addCaseToSuite, removeCaseFromSuite, runJob } from '../../api/endpoints'
import { ElMessageBox, ElMessage } from 'element-plus'

const route = useRoute()
const router = useRouter()
const suite = reactive({ id: 0, name: '', description: '', cases: [] })
const showAddCase = ref(false)
const allCases = ref([])

const existingCaseIds = computed(() => new Set((suite.cases || []).map(c => c.case_id || c.case?.id)))
const availableCases = computed(() => allCases.value.filter(c => !existingCaseIds.value.has(c.id)))

async function load() {
  const res = await getSuite(route.params.id)
  Object.assign(suite, res.data.data)
}

async function handleRun() {
  try {
    await ElMessageBox.confirm(`执行 "${suite.name}"？`, '确认')
    const name = window.prompt('任务名称（可选）', suite.name) || ''
    const res = await runJob({ suite_id: suite.id, name })
    router.push(`/jobs/${res.data.data.job_id}`)
  } catch {}
}

async function openAddCase() {
  try {
    const res = await getCases(1, 200)
    allCases.value = res.data.data.list || res.data.data || []
  } catch { allCases.value = [] }
  showAddCase.value = true
}

async function doAddCase(caseId) {
  await addCaseToSuite(suite.id, caseId)
  ElMessage.success('已添加')
  showAddCase.value = false
  load()
}

async function handleRemove(row) {
  try {
    await ElMessageBox.confirm('移除此用例？', '确认', { type: 'warning' })
    await removeCaseFromSuite(suite.id, row.case_id || row.case?.id)
    ElMessage.success('已移除')
    load()
  } catch {}
}

onMounted(load)
</script>

<style scoped>
.case-selector { max-height: 320px; }
.selector-list { max-height: 280px; overflow-y: auto; border: 1px solid var(--border); border-radius: var(--radius); }
.selector-item {
  display: flex; align-items: center; padding: 8px 12px; cursor: pointer;
  border-bottom: 1px solid var(--border); font-size: 13px; transition: background 0.1s;
}
.selector-item:hover { background: var(--bg-hover); }
.method-tag { display: inline-block; padding: 1px 6px; border-radius: 3px; font-size: 11px; font-weight: 700; font-family: var(--font-mono); }
.method-get { color: var(--green); background: var(--green-dim); }
.method-post { color: var(--accent); background: var(--accent-dim); }
.method-put { color: var(--orange); background: var(--orange-dim); }
.method-delete { color: var(--red); background: var(--red-dim); }
</style>
