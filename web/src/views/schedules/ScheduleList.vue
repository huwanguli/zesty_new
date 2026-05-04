<template>
  <div>
    <div class="page-header">
      <h2>定时任务</h2>
      <div style="display:flex;gap:8px">
        <el-input v-model="search" placeholder="搜索名称..." size="small" style="width:180px" clearable />
        <el-button type="primary" @click="openCreate">+ 创建任务</el-button>
      </div>
    </div>

    <el-table :data="filteredSchedules" stripe v-loading="loading">
      <el-table-column prop="name" label="任务名称" min-width="140" />
      <el-table-column label="目标" min-width="180">
        <template #default="{ row }">
          <span v-if="row.target_type === 'suite'" style="color:var(--accent)">集合: </span>
          <span v-else style="color:var(--green)">用例: </span>
          <span class="code">{{ targetName(row.target_type, row.target_id) }}</span>
        </template>
      </el-table-column>
      <el-table-column label="执行规则" width="160">
        <template #default="{ row }"><span class="code">{{ cronLabel(row.cron_expr) }}</span></template>
      </el-table-column>
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-switch :model-value="row.enabled" @change="toggle(row)" size="small" />
        </template>
      </el-table-column>
      <el-table-column label="最近执行" width="100">
        <template #default="{ row }">
          <span v-if="row.latest_status && row.latest_job_id"
            :class="'badge-'+row.latest_status"
            style="cursor:pointer"
            @click="$router.push('/jobs/'+row.latest_job_id)">{{ row.latest_status }}</span>
          <span v-else style="color:var(--text-muted);font-size:12px">—</span>
        </template>
      </el-table-column>
      <el-table-column label="执行时间" width="160">
        <template #default="{ row }">
          <span v-if="row.latest_run_at" style="color:var(--text-muted);font-size:12px">{{ row.latest_run_at }}</span>
          <span v-else style="color:var(--text-muted);font-size:12px">—</span>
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
        <el-form-item label="任务名称">
          <el-input v-model="form.name" placeholder="例: 每日冒烟测试" />
        </el-form-item>

        <el-form-item label="执行目标">
          <el-radio-group v-model="form.target_type" style="margin-bottom:8px" @change="onTargetTypeChange">
            <el-radio value="case">用例</el-radio>
            <el-radio value="suite">集合</el-radio>
          </el-radio-group>
          <el-select v-model="form.target_id" placeholder="选择目标" style="width:100%" filterable>
            <el-option
              v-for="t in targetOptions"
              :key="t.id"
              :value="t.id"
              :label="form.target_type === 'case' ? (t.case_key + ' - ' + t.name) : t.name"
            />
          </el-select>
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
          </div>
        </el-form-item>

        <el-form-item label="Cron 表达式">
          <el-input v-model="form.cron_expr" readonly style="font-family:var(--font-mono);font-size:13px;color:var(--green)" />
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
import { ref, reactive, computed, onMounted } from 'vue'
import { getSchedules, createSchedule, updateSchedule, deleteSchedule, getCases, getSuites } from '../../api/endpoints'
import { ElMessageBox, ElMessage } from 'element-plus'

const schedules = ref([])
const loading = ref(false)
const search = ref('')
const filteredSchedules = computed(() => {
  if (!search.value) return schedules.value
  const q = search.value.toLowerCase()
  return schedules.value.filter(s => s.name.toLowerCase().includes(q) || (s.cron_expr || '').toLowerCase().includes(q))
})
const showDialog = ref(false)
const saving = ref(false)
const editing = ref(false)
const editId = ref(0)
const scheduleMode = ref('every5m')
const customInterval = ref(1)
const customUnit = ref('minute')

const allCases = ref([])
const allSuites = ref([])
const targetOptions = ref([])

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

function onTargetTypeChange() {
  form.target_id = 0
  targetOptions.value = form.target_type === 'case' ? allCases.value : allSuites.value
}

function setPreset(p) {
  scheduleMode.value = p.value
  form.cron_expr = p.cron || ''
  if (!p.cron) buildCustom()
}

function buildCustom() {
  const n = Math.max(1, parseInt(customInterval.value) || 1)
  customInterval.value = n
  form.cron_expr = customUnit.value === 'minute' ? `0 */${n} * * * ?` : `0 0 */${n} * * ?`
}

function cronLabel(expr) {
  const labels = {
    '0 */5 * * * ?': '每 5 分钟', '0 */30 * * * ?': '每 30 分钟',
    '0 0 * * * ?': '每小时', '0 0 6 * * ?': '每天 06:00',
    '0 0 9 * * ?': '每天 09:00', '0 0 12 * * ?': '每天 12:00',
    '0 0 20 * * ?': '每天 20:00', '0 0 9 ? * 1': '每周一 09:00',
  }
  return labels[expr] || expr
}

function targetName(type, id) {
  const list = type === 'case' ? allCases.value : allSuites.value
  const found = list.find(c => c.id === id)
  if (!found) return `#${id}`
  return type === 'case' ? (found.case_key + ' ' + found.name) : found.name
}

async function load() {
  loading.value = true
  try {
    const [sc, ca, su] = await Promise.all([getSchedules(), getCases(1,500), getSuites()])
    schedules.value = sc.data.data || []
    allCases.value = ca.data.data?.list || ca.data.data || []
    allSuites.value = su.data.data || []
  } finally { loading.value = false }
}

async function openCreate() {
  editing.value = false; editId.value = 0
  form.name = ''; form.target_type = 'suite'; form.target_id = 0; form.cron_expr = '0 */5 * * * ?'
  scheduleMode.value = 'every5m'; customInterval.value = 1; customUnit.value = 'minute'
  targetOptions.value = allSuites.value
  showDialog.value = true
}

async function openEdit(row) {
  editing.value = true; editId.value = row.id
  form.name = row.name; form.cron_expr = row.cron_expr
  form.target_type = row.target_type; form.target_id = row.target_id
  scheduleMode.value = 'custom'
  targetOptions.value = row.target_type === 'case' ? allCases.value : allSuites.value
  showDialog.value = true
}

async function doSave() {
  saving.value = true
  try {
    if (editing.value) { await updateSchedule(editId.value, { ...form }); ElMessage.success('已更新') }
    else { await createSchedule({ ...form }); ElMessage.success('已创建') }
    showDialog.value = false
    load()
  } catch (e) { ElMessage.error(e.response?.data?.msg || '保存失败') }
  finally { saving.value = false }
}

async function toggle(row) {
  try { await updateSchedule(row.id, { enabled: !row.enabled }); row.enabled = !row.enabled } catch {}
}

async function handleDelete(row) {
  try {
    await ElMessageBox.confirm(`删除 "${row.name}"？`, '确认', { type: 'warning' })
    await deleteSchedule(row.id); ElMessage.success('已删除'); load()
  } catch {}
}

onMounted(load)
</script>

<style scoped>
.preset-grid { display: grid; grid-template-columns: repeat(3, 1fr); gap: 6px; }
.preset-item {
  padding: 6px 8px; border: 1px solid var(--border); border-radius: var(--radius);
  font-size: 13px; text-align: center; cursor: pointer; transition: all 0.1s; color: var(--text-secondary);
}
.preset-item:hover { border-color: var(--accent); color: var(--text-primary); background: var(--bg-hover); }
.preset-item.active { border-color: var(--accent); background: var(--accent-dim); color: var(--accent); font-weight: 600; }
.custom-row { display: flex; align-items: center; gap: 6px; margin-top: 8px; }
</style>
