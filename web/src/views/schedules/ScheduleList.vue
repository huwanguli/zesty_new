<template>
  <div>
    <div class="page-header">
      <h2>定时任务</h2>
      <el-button type="primary" @click="openCreate">+ 创建任务</el-button>
    </div>

    <el-table :data="schedules" stripe v-loading="loading">
      <el-table-column prop="name" label="名称" min-width="140" />
      <el-table-column label="执行规则" width="160">
        <template #default="{ row }"><span class="code">{{ cronLabel(row.cron_expr) }}</span></template>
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
    <el-dialog v-model="showDialog" :title="editing ? '编辑任务' : '创建任务'" width="520px">
      <el-form>
        <el-form-item label="名称">
          <el-input v-model="form.name" placeholder="例: 每天冒烟测试" />
        </el-form-item>

        <el-form-item label="执行频率">
          <div class="preset-row">
            <el-button
              v-for="p in presets" :key="p.value"
              :type="scheduleMode === p.value ? 'primary' : 'default'"
              size="small"
              @click="selectPreset(p.value)"
            >{{ p.label }}</el-button>
          </div>

          <div v-if="scheduleMode === 'day' || scheduleMode === 'week' || scheduleMode === 'custom'" class="custom-row">
            <span v-if="scheduleMode === 'custom'">每</span>
            <el-input v-if="scheduleMode === 'custom'" v-model.number="customInterval" type="number" :min="1" :max="59" size="small" style="width:70px" />
            <el-select v-if="scheduleMode === 'custom'" v-model="customUnit" size="small" style="width:90px">
              <el-option value="minute" label="分钟" />
              <el-option value="hour" label="小时" />
            </el-select>
            <span v-if="scheduleMode === 'custom'">，</span>

            <span v-if="scheduleMode === 'week'">每周</span>
            <el-select v-if="scheduleMode === 'week'" v-model="weekDay" size="small" style="width:100px">
              <el-option v-for="d in weekDays" :key="d.value" :value="d.value" :label="d.label" />
            </el-select>

            <el-input v-model="customHour" type="number" :min="0" :max="23" size="small" style="width:60px" />
            <span>:</span>
            <el-input v-model="customMinute" type="number" :min="0" :max="59" size="small" style="width:60px" />
            <span style="margin-left:4px;color:var(--text-muted)">{{ scheduleMode === 'day' ? '每天' : '' }}</span>
          </div>
        </el-form-item>

        <el-form-item label="Cron 表达式">
          <el-input v-model="form.cron_expr" placeholder="自动生成" readonly />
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
import { ref, reactive, watch, onMounted } from 'vue'
import { getSchedules, createSchedule, updateSchedule, deleteSchedule } from '../../api/endpoints'
import { ElMessageBox, ElMessage } from 'element-plus'

const schedules = ref([])
const loading = ref(false)
const showDialog = ref(false)
const saving = ref(false)
const editing = ref(false)
const editId = ref(0)

const form = reactive({ name: '', cron_expr: '', target_type: 'suite', target_id: 0 })
const scheduleMode = ref('every5m')
const customInterval = ref(1)
const customUnit = ref('minute')
const customHour = ref('09')
const customMinute = ref('00')
const weekDay = ref(1)

const weekDays = [
  { label: '周一', value: 1 }, { label: '周二', value: 2 }, { label: '周三', value: 3 },
  { label: '周四', value: 4 }, { label: '周五', value: 5 }, { label: '周六', value: 6 }, { label: '周日', value: 0 },
]

const presets = [
  { label: '每5分钟', value: 'every5m' },
  { label: '每30分钟', value: 'every30m' },
  { label: '每小时', value: 'everyHour' },
  { label: '每天', value: 'day' },
  { label: '每周', value: 'week' },
  { label: '自定义', value: 'custom' },
]

function buildCron() {
  const h = parseInt(customHour.value) || 0
  const m = parseInt(customMinute.value) || 0
  const interval = parseInt(customInterval.value) || 1
  switch (scheduleMode.value) {
    case 'every5m':   form.cron_expr = '0 */5 * * * ?'; break
    case 'every30m':  form.cron_expr = '0 */30 * * * ?'; break
    case 'everyHour': form.cron_expr = '0 0 * * * ?'; break
    case 'day':       form.cron_expr = `0 ${m} ${h} * * ?`; break
    case 'week':      form.cron_expr = `0 ${m} ${h} ? * ${weekDay.value}`; break
    case 'custom':
      if (customUnit.value === 'minute') form.cron_expr = `0 */${interval} * * * ?`
      else form.cron_expr = `0 ${m} */${interval} * * ?`
      break
  }
}

watch([scheduleMode, customInterval, customUnit, customHour, customMinute, weekDay], buildCron)

function selectPreset(mode) {
  scheduleMode.value = mode
  buildCron()
}

function openCreate() {
  editing.value = false; editId.value = 0
  form.name = ''; form.target_type = 'suite'; form.target_id = 0
  scheduleMode.value = 'every5m'
  customHour.value = '09'; customMinute.value = '00'; customInterval.value = 1; customUnit.value = 'minute'; weekDay.value = 1
  buildCron()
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
  const m = {
    '0 */5 * * * ?': '每5分钟',
    '0 */30 * * * ?': '每30分钟',
    '0 0 * * * ?': '每小时',
  }
  return m[expr] || expr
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
.preset-row { display: flex; flex-wrap: wrap; gap: 6px; margin-bottom: 8px; }
.custom-row { display: flex; align-items: center; gap: 4px; margin-top: 8px; font-size: 13px; color: var(--text-secondary); }
</style>
