<template>
  <el-dialog v-model="visible" title="批量导入用例" width="720px" @close="$emit('close')">
    <div class="import-tabs">
      <el-radio-group v-model="format" size="small" @change="preview = null">
        <el-radio-button value="swagger">Swagger / OpenAPI</el-radio-button>
        <el-radio-button value="postman">Postman Collection</el-radio-button>
        <el-radio-button value="url_list">URL 列表</el-radio-button>
      </el-radio-group>
    </div>

    <div style="margin-top:12px">
      <div v-if="!preview">
        <el-input
          v-model="content"
          type="textarea"
          :rows="10"
          :placeholder="placeholder"
          style="font-family:var(--font-mono);font-size:12px"
        />
        <div style="margin-top:8px;display:flex;align-items:center;gap:8px">
          <span style="color:var(--text-muted);font-size:12px">目标 base_url</span>
          <el-input v-model="baseURL" size="small" style="width:260px" placeholder="http://localhost" />
          <el-button type="primary" size="small" @click="doParse" :loading="parsing" style="margin-left:auto">分析</el-button>
        </div>
        <div v-if="parseError" style="color:var(--red);font-size:12px;margin-top:4px">{{ parseError }}</div>
      </div>

      <div v-else>
        <div style="margin-bottom:8px;color:var(--text-secondary);font-size:13px">
          解析到 {{ preview.length }} 个用例，base_url: <span class="code">{{ baseURL || '(使用用例自带的地址)' }}</span>
        </div>
        <el-table :data="preview" stripe max-height="280px">
          <el-table-column prop="case_key" label="标识" width="140">
            <template #default="{ row }"><span class="code">{{ row.case_key }}</span></template>
          </el-table-column>
          <el-table-column prop="name" label="名称" min-width="160" />
          <el-table-column prop="method" label="方法" width="70">
            <template #default="{ row }"><span :class="'method-tag method-'+(row.method||'get').toLowerCase()">{{ row.method }}</span></template>
          </el-table-column>
          <el-table-column prop="path" label="路径" min-width="180">
            <template #default="{ row }"><span class="code" style="font-size:12px">{{ row.path }}</span></template>
          </el-table-column>
        </el-table>
      </div>
    </div>

    <template #footer v-if="preview">
      <div style="display:flex;align-items:center;gap:8px;width:100%">
        <el-checkbox v-model="createSuite" label="同时创建集合" />
        <el-input v-if="createSuite" v-model="suiteName" size="small" style="width:180px" placeholder="集合名称" />
        <div style="flex:1" />
        <el-button @click="preview = null">返回修改</el-button>
        <el-button type="primary" @click="doImport" :loading="importing">确认导入 {{ preview.length }} 个用例</el-button>
      </div>
    </template>
    <template #footer v-else>
      <el-button @click="visible = false">取消</el-button>
    </template>
  </el-dialog>
</template>

<script setup>
import { ref, computed, watch } from 'vue'
import { importCases, createSuite as apiCreateSuite, addCaseToSuite } from '../../api/endpoints'
import { ElMessage } from 'element-plus'

const props = defineProps({ modelValue: Boolean })
const emit = defineEmits(['update:modelValue', 'close', 'done'])
const visible = computed({
  get: () => props.modelValue,
  set: (v) => emit('update:modelValue', v),
})

const format = ref('swagger')
const content = ref('')
const baseURL = ref('')
const preview = ref(null)
const parseError = ref('')
const parsing = ref(false)
const importing = ref(false)
const createSuite = ref(false)
const suiteName = ref('')

watch(createSuite, (val) => {
  if (val && !suiteName.value) suiteName.value = '导入 ' + new Date().toLocaleString()
})

const placeholder = computed(() => {
  const m = {
    swagger: '粘贴 Swagger/OpenAPI JSON...',
    postman: '粘贴 Postman Collection JSON v2.1...',
    url_list: `GET /api/users\nPOST /api/login {"email":"admin","password":"123"}\nPUT /api/users/1 {"name":"new"}`,
  }
  return m[format.value] || ''
})

async function doParse() {
  if (!content.value.trim()) return
  parsing.value = true
  parseError.value = ''
  try {
    const res = await importCases({
      format: format.value,
      content: content.value,
      base_url: baseURL.value,
      dry_run: true,
    })
    preview.value = res.data.data.cases || []
  } catch (e) {
    parseError.value = e.response?.data?.msg || '解析失败'
  } finally {
    parsing.value = false
  }
}

async function doImport() {
  importing.value = true
  try {
    const res = await importCases({
      format: format.value,
      content: content.value,
      base_url: baseURL.value,
    })
    const d = res.data.data
    if (createSuite.value && d.cases.length) {
      const name = suiteName.value || ('导入 ' + new Date().toLocaleString())
      const suiteRes = await apiCreateSuite({ name, description: '批量导入' })
      const suiteId = suiteRes.data.data.id
      for (const c of d.cases) {
        await addCaseToSuite(suiteId, c.id).catch(() => {})
      }
      ElMessage.success(`导入 ${d.created} 个用例并创建集合，${d.skipped ? '跳过 ' + d.skipped + ' 个' : ''}`)
    } else {
      ElMessage.success(`导入成功，创建 ${d.created} 个用例` + (d.skipped ? `，跳过 ${d.skipped} 个` : ''))
    }
    emit('done')
    visible.value = false
  } catch (e) {
    ElMessage.error(e.response?.data?.msg || '导入失败')
  } finally {
    importing.value = false
  }
}
</script>

<style scoped>
.import-tabs { display: flex; justify-content: center; }
.method-tag {
  display: inline-block; padding: 1px 6px; border-radius: 3px;
  font-size: 11px; font-weight: 700; font-family: var(--font-mono);
}
.method-get { color: var(--green); background: var(--green-dim); }
.method-post { color: var(--accent); background: var(--accent-dim); }
.method-put { color: var(--orange); background: var(--orange-dim); }
.method-delete { color: var(--red); background: var(--red-dim); }
</style>
