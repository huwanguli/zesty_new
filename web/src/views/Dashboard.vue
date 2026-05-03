<template>
  <div>
    <h2>概览</h2>
    <el-row :gutter="20" style="margin-top:20px">
      <el-col :span="8">
        <el-card shadow="hover">
          <el-statistic title="用例总数" :value="stats.cases" />
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card shadow="hover">
          <el-statistic title="集合总数" :value="stats.suites" />
        </el-card>
      </el-col>
      <el-col :span="8">
        <el-card shadow="hover">
          <el-statistic title="执行任务" :value="stats.jobs" />
        </el-card>
      </el-col>
    </el-row>
  </div>
</template>

<script setup>
import { reactive, onMounted } from 'vue'
import { getCases, getSuites, getJobs } from '../api/endpoints'

const stats = reactive({ cases: 0, suites: 0, jobs: 0 })

onMounted(async () => {
  try {
    const [c, s, j] = await Promise.all([getCases(), getSuites(), getJobs()])
    stats.cases = c.data.data.total || c.data.data.length || 0
    stats.suites = s.data.data.length || 0
    stats.jobs = j.data.data.total || j.data.data.length || 0
  } catch {}
})
</script>
