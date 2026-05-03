<template>
  <div>
    <div class="page-header">
      <h2>定时任务</h2>
      <el-button type="primary" @click="openCreate">+ 创建任务</el-button>
    </div>

    <el-table :data="schedules" stripe v-loading="loading">
      <el-table-column prop="name" label="名称" min-width="140" />
      <el-table-column label="Cron 表达式" width="160">
        <template #default="{ row }"><span class="code">{{ row.cron_expr }}</span></template>
      </el-table-column>
      <el-table-column label="目标" width="120">
        <template #default="{ row }">{{ row.target_type === 'suite' ? '集合 #' : '用例 #' }}{{ row.target_id }}</template>
      </el-table-column>
      <el-table-column label="状态" width="80">
        <template #default="{ row }">
          <el-switch :model-value="row.enabled" @change="toggle(row)" size="small" />
        </template>
      </el-table-column>
      <el-table-column label="操作" width="160">
        <template #default="{ row }">
          <el-button size="small" @click="openEdit(row)">编辑</el-button>
          <el-button size="small" type="danger" @click="handleDelete(row)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>

    <el-empty v-if="!schedules.length && !loading" description="暂无定时任务" :image-size="60" />

    <!-- Create / Edit Dialog -->
    <el-dialog v-model="showDialog" :title="editing ? '编辑任务' : '创建任务'" width="500px">
      <el-form>
        <el-form-item label="名称">
          <el-input v-model="form.name" placeholder="定时任务名称" />
        </el-form-item>
        <el-form-item label="Cron 表达式">
          <el-input v-model="form.cron_expr" placeholder="0 */1 * * * ?" />
          <div style="font-size:12px;color:var(--text-muted);margin-top:4px">
            秒 分 时 日 月 周 | 例: 0 0 9 * * ? 每天9点 | 0 */5 * * * ? 每5分钟
          </div>
        </el-form-item>
        <el-form-item label="目标类型">
          <el-radio-group v-model="form.target_type">
            <el-radio value="case">单个用例</el-radio>
            <el-radio value="suite">集合</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="目标 ID">
          <el-input v-model.number="form.target_id" type="number" placeholder="用例ID 或 集合ID" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showDialog = false">取消</el-button>
        <el-button type="primary" @click="doSave" :loading="saving">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted } from 'vue'
import { getSchedules, createSchedule, updateSchedule, deleteSchedule } from '../../api/endpoints'
import { ElMessageBox, ElMessage } from 'element-plus'

const schedules = ref([])
const loading = ref(false)
const showDialog = ref(false)
const saving = ref(false)
const editing = ref(false)
const editId = ref(0)

const form = reactive({ name: '', cron_expr: '', target_type: 'suite', target_id: 0 })

async function load() {
  loading.value = true
  try {
    const res = await getSchedules()
    schedules.value = res.data.data || []
  } finally { loading.value = false }
}

function openCreate() {
  editing.value = false; editId.value = 0
  form.name = ''; form.cron_expr = ''; form.target_type = 'suite'; form.target_id = 0
  showDialog.value = true
}

function openEdit(row) {
  editing.value = true; editId.value = row.id
  form.name = row.name; form.cron_expr = row.cron_expr
  form.target_type = row.target_type; form.target_id = row.target_id
  showDialog.value = true
}

async function doSave() {
  saving.value = true
  try {
    if (editing.value) {
      await updateSchedule(editId.value, { ...form })
      ElMessage.success('已更新')
    } else {
      await createSchedule({ ...form })
      ElMessage.success('已创建')
    }
    showDialog.value = false
    load()
  } catch (e) {
    ElMessage.error(e.response?.data?.msg || '保存失败')
  } finally { saving.value = false }
}

async function toggle(row) {
  try {
    await updateSchedule(row.id, { enabled: !row.enabled })
    row.enabled = !row.enabled
    ElMessage.success(row.enabled ? '已开启' : '已关闭')
  } catch (e) {
    ElMessage.error('操作失败')
  }
}

async function handleDelete(row) {
  try {
    await ElMessageBox.confirm(`删除 "${row.name}"？`, '确认', { type: 'warning' })
    await deleteSchedule(row.id)
    ElMessage.success('已删除')
    load()
  } catch {}
}

onMounted(load)
</script>
