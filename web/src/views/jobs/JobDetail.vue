<template>
  <div>
    <h2 style="margin-bottom:16px">
      任务详情
      <el-tag style="margin-left:8px" :type="job.status === 'completed' ? 'success' : job.status === 'running' ? 'warning' : 'info'">
        {{ job.status }}
      </el-tag>
    </h2>
    <el-descriptions :column="3" border style="margin-bottom:20px">
      <el-descriptions-item label="Job ID">{{ job.job_id }}</el-descriptions-item>
      <el-descriptions-item label="类型">{{ job.run_type }}</el-descriptions-item>
      <el-descriptions-item label="进展">{{ job.passed }}/{{ job.total }}</el-descriptions-item>
    </el-descriptions>

    <h3 style="margin-bottom:8px">用例结果</h3>
    <el-table :data="results" stripe>
      <el-table-column prop="case_key" label="标识" />
      <el-table-column prop="case_name" label="名称" />
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="row.status === 'passed' ? 'success' : 'danger'">{{ row.status }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="error_message" label="错误信息" />
      <el-table-column prop="duration_ms" label="耗时(ms)" width="100" />
    </el-table>

    <el-empty v-if="!results.length" description="暂无结果" />

    <div v-if="job.status === 'running'" style="text-align:center;margin-top:16px">
      <el-alert type="warning" :closable="false" title="任务执行中，自动刷新..." />
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, onUnmounted } from 'vue'
import { useRoute } from 'vue-router'
import { getJob } from '../../api/endpoints'
import { ElMessage } from 'element-plus'

const route = useRoute()
const job = reactive({ job_id: '', status: '', total: 0, passed: 0 })
const results = ref([])
let timer = null

async function load() {
  try {
    const res = await getJob(route.params.id)
    const d = res.data.data
    Object.assign(job, d.job || {})
    results.value = d.results || []
    if (job.status === 'completed' || job.status === 'failed') {
      clearInterval(timer)
    }
  } catch {
    ElMessage.error('加载失败')
  }
}

onMounted(() => {
  load()
  timer = setInterval(load, 2000)
})

onUnmounted(() => {
  clearInterval(timer)
})
</script>
