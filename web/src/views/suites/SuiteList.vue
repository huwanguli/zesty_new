<template>
  <div>
    <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:16px">
      <h2>集合管理</h2>
      <el-button type="primary" @click="showCreate = true">创建集合</el-button>
    </div>

    <el-table :data="suites" stripe v-loading="loading">
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="name" label="名称" />
      <el-table-column prop="description" label="描述" />
      <el-table-column label="fail_fast" width="100">
        <template #default="{ row }">{{ row.fail_fast ? '是' : '否' }}</template>
      </el-table-column>
      <el-table-column label="操作" width="260">
        <template #default="{ row }">
          <el-button size="small" @click="$router.push(`/suites/${row.id}`)">详情</el-button>
          <el-button size="small" @click="handleRun(row)">执行</el-button>
          <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-dialog v-model="showCreate" title="创建集合" width="400px">
      <el-form :model="newSuite">
        <el-form-item label="名称">
          <el-input v-model="newSuite.name" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="newSuite.description" />
        </el-form-item>
        <el-form-item label="fail_fast">
          <el-switch v-model="newSuite.fail_fast" />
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
import { ref, reactive, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { getSuites, createSuite, deleteSuite, runJob } from '../../api/endpoints'
import { ElMessageBox, ElMessage } from 'element-plus'

const router = useRouter()
const suites = ref([])
const loading = ref(false)
const showCreate = ref(false)
const creating = ref(false)
const newSuite = reactive({ name: '', description: '', fail_fast: false })

async function load() {
  loading.value = true
  try {
    const res = await getSuites()
    suites.value = res.data.data || []
  } finally {
    loading.value = false
  }
}

async function doCreate() {
  creating.value = true
  try {
    await createSuite(newSuite)
    ElMessage.success('创建成功')
    showCreate.value = false
    newSuite.name = ''
    newSuite.description = ''
    load()
  } catch (e) {
    ElMessage.error(e.response?.data?.msg || '创建失败')
  } finally {
    creating.value = false
  }
}

async function handleRun(row) {
  try {
    await ElMessageBox.confirm(`确定执行集合 "${row.name}"？`, '确认')
    const res = await runJob({ suite_id: row.id })
    router.push(`/jobs/${res.data.data.job_id}`)
  } catch {}
}

async function handleDelete(row) {
  try {
    await ElMessageBox.confirm(`确定删除集合 "${row.name}"？`, '确认', { type: 'warning' })
    await deleteSuite(row.id)
    ElMessage.success('已删除')
    load()
  } catch {}
}

onMounted(load)
</script>
