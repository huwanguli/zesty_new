<template>
  <div>
    <div style="display:flex;justify-content:space-between;align-items:center;margin-bottom:16px">
      <h2>用例管理</h2>
      <el-button type="primary" @click="$router.push('/cases/new')">创建用例</el-button>
    </div>

    <el-table :data="cases" stripe v-loading="loading">
      <el-table-column prop="id" label="ID" width="60" />
      <el-table-column prop="case_key" label="标识" width="140" />
      <el-table-column prop="name" label="名称" />
      <el-table-column prop="method" label="方法" width="80" />
      <el-table-column prop="base_url" label="目标地址" min-width="200" />
      <el-table-column prop="path" label="路径" min-width="200" />
      <el-table-column label="操作" width="200">
        <template #default="{ row }">
          <el-button size="small" @click="$router.push(`/cases/${row.id}`)">编辑</el-button>
          <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-pagination
      v-if="total > pageSize"
      v-model:current-page="page"
      :page-size="pageSize"
      :total="total"
      layout="prev,pager,next"
      style="margin-top:16px;justify-content:center"
      @current-change="load"
    />
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { getCases, deleteCase } from '../../api/endpoints'
import { ElMessageBox, ElMessage } from 'element-plus'

const cases = ref([])
const loading = ref(false)
const page = ref(1)
const total = ref(0)
const pageSize = 20

async function load() {
  loading.value = true
  try {
    const res = await getCases(page.value, pageSize)
    cases.value = res.data.data.list || res.data.data || []
    total.value = res.data.data.total || 0
  } finally {
    loading.value = false
  }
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
