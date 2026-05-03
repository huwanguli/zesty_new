<template>
  <div>
    <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:16px">
      <h2>{{ suite.name }}</h2>
      <div>
        <el-button type="success" @click="handleRun">执行</el-button>
        <el-button @click="showAddCase = true">添加用例</el-button>
      </div>
    </div>
    <p v-if="suite.description" style="color:#909399">{{ suite.description }}</p>

    <el-table :data="suite.cases || []" stripe>
      <el-table-column prop="case.case_key" label="用例标识" />
      <el-table-column prop="case.name" label="名称" />
      <el-table-column prop="case.method" label="方法" />
      <el-table-column prop="case.path" label="路径" />
      <el-table-column label="操作" width="120">
        <template #default="{ row }">
          <el-button size="small" type="danger" @click="handleRemove(row)">移除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-empty v-if="!suite.cases?.length" description="暂无用例" />

    <el-dialog v-model="showAddCase" title="添加用例" width="500px">
      <el-table :data="allCases" stripe @row-click="onSelectCase" highlight-current-row>
        <el-table-column prop="case_key" label="标识" />
        <el-table-column prop="name" label="名称" />
        <el-table-column prop="method" label="方法" />
        <el-table-column label="操作" width="80">
          <template #default="{ row }">
            <el-button size="small" @click.stop="doAddCase(row.id)">添加</el-button>
          </template>
        </el-table-column>
      </el-table>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getSuite, getCases, addCaseToSuite, removeCaseFromSuite, runJob } from '../../api/endpoints'
import { ElMessageBox, ElMessage } from 'element-plus'

const route = useRoute()
const router = useRouter()
const suite = reactive({ name: '', description: '', cases: [] })
const showAddCase = ref(false)
const allCases = ref([])

async function load() {
  const res = await getSuite(route.params.id)
  Object.assign(suite, res.data.data)
}

async function handleRun() {
  try {
    await ElMessageBox.confirm(`确定执行集合 "${suite.name}"？`, '确认')
    const res = await runJob({ suite_id: suite.id })
    router.push(`/jobs/${res.data.data.job_id}`)
  } catch {}
}

async function doAddCase(caseId) {
  await addCaseToSuite(suite.id, caseId)
  ElMessage.success('已添加')
  showAddCase.value = false
  load()
}

async function handleRemove(row) {
  try {
    await ElMessageBox.confirm('确定移除此用例？', '确认', { type: 'warning' })
    await removeCaseFromSuite(suite.id, row.case_id || row.case?.id)
    ElMessage.success('已移除')
    load()
  } catch {}
}

async function onSelectCase() {
  const res = await getCases(1, 100)
  allCases.value = res.data.data.list || res.data.data || []
  showAddCase.value = true
}

onMounted(load)
</script>
