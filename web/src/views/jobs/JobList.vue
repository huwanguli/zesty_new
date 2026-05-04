<template>
  <div>
    <div class="page-header">
      <h2>执行任务</h2>
      <el-input v-model="search" placeholder="搜索名称..." size="small" style="width:180px" clearable />
    </div>

    <el-table :data="filteredJobs" stripe v-loading="loading">
      <el-table-column prop="name" label="名称" min-width="160">
        <template #default="{ row }">
          <span v-if="row.name" style="color:var(--text-primary);font-weight:500">{{ row.name }}</span>
          <span v-else class="code" style="font-size:12px">{{ row.job_id.slice(0,8) }}...</span>
        </template>
      </el-table-column>
      <el-table-column prop="run_type" label="类型" width="80" />
      <el-table-column label="状态" width="100">
        <template #default="{ row }"><span :class="'badge-'+row.status">{{ row.status }}</span></template>
      </el-table-column>
      <el-table-column label="结果" width="120">
        <template #default="{ row }">
          <span style="color:var(--green)">{{ row.passed }}</span>
          /
          <span style="color:var(--red)">{{ row.failed }}</span>
          /
          <span style="color:var(--text-muted)">{{ row.total }}</span>
        </template>
      </el-table-column>
      <el-table-column prop="created_at" label="创建时间" width="180" />
      <el-table-column label="操作" width="100">
        <template #default="{ row }">
          <el-button size="small" @click="$router.push(`/jobs/${row.job_id}`)">详情</el-button>
        </template>
      </el-table-column>
    </el-table>

    <div style="display:flex;justify-content:center;margin-top:16px" v-if="total > pageSize">
      <el-pagination v-model:current-page="page" :page-size="pageSize" :total="total" layout="prev,pager,next" @current-change="load" />
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { getJobs } from '../../api/endpoints'
const jobs = ref([]); const loading = ref(false)
const page = ref(1); const total = ref(0); const pageSize = 20
const search = ref('')
const filteredJobs = computed(() => {
  if (!search.value) return jobs.value
  const q = search.value.toLowerCase()
  return jobs.value.filter(j => (j.name || '').toLowerCase().includes(q) || (j.job_id || '').toLowerCase().includes(q))
})

async function load() {
  loading.value = true
  try {
    const res = await getJobs(page.value, pageSize)
    jobs.value = res.data.data.list || res.data.data || []
    total.value = res.data.data.total || 0
  } finally { loading.value = false }
}

onMounted(load)
</script>
