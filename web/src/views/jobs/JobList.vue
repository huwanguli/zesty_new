<template>
  <div>
    <h2 style="margin-bottom:16px">执行任务</h2>
    <el-table :data="jobs" stripe v-loading="loading">
      <el-table-column prop="job_id" label="Job ID" min-width="260" />
      <el-table-column prop="run_type" label="类型" width="80" />
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="statusType(row.status)">{{ row.status }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column label="进展" width="120">
        <template #default="{ row }">
          {{ row.passed }}/{{ row.total }}
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="创建时间" width="180" />
      <el-table-column label="操作" width="100">
        <template #default="{ row }">
          <el-button size="small" @click="$router.push(`/jobs/${row.job_id}`)">详情</el-button>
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
import { getJobs } from '../../api/endpoints'

const jobs = ref([])
const loading = ref(false)
const page = ref(1)
const total = ref(0)
const pageSize = 20

function statusType(s) {
  const m = { pending: 'info', running: 'warning', completed: 'success', failed: 'danger' }
  return m[s] || 'info'
}

async function load() {
  loading.value = true
  try {
    const res = await getJobs(page.value, pageSize)
    jobs.value = res.data.data.list || res.data.data || []
    total.value = res.data.data.total || 0
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>
