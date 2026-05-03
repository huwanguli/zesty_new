<template>
  <div>
    <div class="page-header">
      <h2>定时任务</h2>
      <el-button type="primary" @click="openCreate">+ 创建任务</el-button>
    </div>

    <el-table :data="schedules" stripe v-loading="loading">
      <el-table-column prop="name" label="名称" min-width="140" />
      <el-table-column label="执行规则" width="180">
        <template #default="{ row }"><span class="code">{{ cronLabel(row.cron_expr) }}</span></template>
      </el-table-column>
      <el-table-column label="目标" width="120">
        <template #default="{ row }">{{ row.target_type === 'suite' ? '集合 #' : '用例 #' }}{{ row.target_id }}</template>
      </el-table-column>
      <el-table-column label="状态" width="100">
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
          <el-input v-model="form.name" placeholder="例: 每日冒烟测试" />
        </el-form-item>

        <el-form-item label="执行频率">
          <div class="preset-grid">
            <div v-for="p in presets" :key="p.value" class="preset-item"
              :class="{ active: scheduleMode === p.value }"
              @click="setPreset(p)">{{ p.label }}</div>
          </div>
          <div v-if="scheduleMode === 'custom'" class="custom-row">
            <el-select v-model="customUnit" size="small" style="width:90px" @change="buildCustom">
              <el-option value="minute" label="每隔分钟" />
              <el-option value="hour" label="每隔小时" />
            </el-select>
            <el-input v-model.number="customInterval" size="small" style="width:90px" @input="buildCustom">
              <template #append>{{ customUnit === 'minute' ? '分钟' : '小时' }}</template>
            </el-input>
            <span v-if="customUnit === 'hour'" style="margin-left:4px;color:var(--text-muted);font-size:12px">从 0 点起</span>
          </div>
        </el-form-item>

        <el-form-item label="Cron 表达式">
          <el-input v-model="form.cron_expr" readonly style="font-family:var(--font-mono);font-size:13px;color:var(--green)" />
        </el-form-item>

        <el-form-item label="目标类型">
          <el-radio-group v-model="form.target_type">
            <el-radio value="case">用例</el-radio>
            <el-radio value="suite">集合</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="目标 ID">
          <el-input v-model.number="form.target_id" type="number" placeholder="输入 ID" />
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
const scheduleMode = ref('every5m')
const customInterval = ref(1)
const customUnit = ref('minute')

const form = reactive({ name: '', cron_expr: '', target_type: 'suite', target_id: 0 })

const presets = [
  { label: '每 5 分钟', value: 'every5m',  cron: '0 */5 * * * ?' },
  { label: '每 30 分钟', value: 'every30m', cron: '0 */30 * * * ?' },
  { label: '每小时', value: 'everyHour', cron: '0 0 * * * ?' },
  { label: '每天 06:00', value: 'day6', cron: '0 0 6 * * ?' },
  { label: '每天 09:00', value: 'day9', cron: '0 0 9 * * ?' },
  { label: '每天 12:00', value: 'day12', cron: '0 0 12 * * ?' },
  { label: '每天 20:00', value: 'day20', cron: '0 0 20 * * ?' },
  { label: '每周一 09:00', value: 'mon9', cron: '0 0 9 ? * 1' },
  { label: '自定义', value: 'custom', cron: '' },
]

function setPreset(p) {
  scheduleMode.value = p.value
  if (p.cron) {
    form.cron_expr = p.cron
  } else {
    buildCustom()
  }
}

function buildCustom() {
  const n = Math.max(1, parseInt(customInterval.value) || 1)
  customInterval.value = n
  if (customUnit.value === 'minute') {
    form.cron_expr = `0 */${n} * * * ?`
  } else {
    form.cron_expr = `0 0 */${n} * * ?`
  }
}

function openCreate() {
  editing.value = false; editId.value = 0
  form.name = ''; form.target_type = 'suite'; form.target_id = 0
  scheduleMode.value = 'every5m'; form.cron_expr = '0 */5 * * * ?'
  customInterval.value = 1; customUnit.value = 'minute'
  showDialog.value = true
}

function openEdit(row) {
  editing.value = true; editId.value = row.id
  form.name = row.name; form.cron_expr = row.cron_expr
  form.target_type = row.target_type; form.target_id = row.target_id
  scheduleMode.value = 'custom'
  showDialog.value = true
}

function cronLabel(expr) {
  const labels = {
    '0 */5 * * * ?': '每 5 分钟',
    '0 */30 * * * ?': '每 30 分钟',
    '0 0 * * * ?': '每小时',
    '0 0 6 * * ?': '每天 06:00',
    '0 0 9 * * ?': '每天 09:00',
    '0 0 12 * * ?': '每天 12:00',
    '0 0 20 * * ?': '每天 20:00',
    '0 0 9 ? * 1': '每周一 09:00',
  }
  return labels[expr] || expr
}

async function load() {
  loading.value = true
  try {
    const res = await getSchedules()
    schedules.value = res.data.data || []
  } finally { loading.value = false }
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
  } catch {}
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

<style scoped>
.preset-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 6px; }
.preset-item {
  padding: 6px 8px; border: 1px solid var(--border); border-radius: var(--radius);
  font-size: 13px; text-align: center; cursor: pointer; transition: all 0.1s;
  color: var(--text-secondary);
}
.preset-item:hover { border-color: var(--accent); color: var(--text-primary); background: var(--bg-hover); }
.preset-item.active { border-color: var(--accent); background: var(--accent-dim); color: var(--accent); font-weight: 600; }
.custom-row { display: flex; align-items: center; gap: 6px; margin-top: 8px; }
</style>
