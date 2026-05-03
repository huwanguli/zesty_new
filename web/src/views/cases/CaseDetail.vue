<template>
  <div>
    <div class="page-header">
      <h2>{{ isCreate ? '创建用例' : '编辑用例' }}</h2>
    </div>

    <div class="form-grid">
      <div class="form-section">
        <div class="form-section-title">基本信息</div>
        <div class="form-row">
          <div class="form-field">
            <label class="field-label">标识 (case_key) <span class="req">*</span></label>
            <el-input v-model="form.case_key" :disabled="!isCreate" placeholder="get_user" />
          </div>
          <div class="form-field">
            <label class="field-label">名称 <span class="req">*</span></label>
            <el-input v-model="form.name" placeholder="获取用户信息" />
          </div>
        </div>
        <div class="form-field" style="margin-top:12px">
          <label class="field-label">描述</label>
          <el-input v-model="form.description" type="textarea" :rows="2" placeholder="用例描述（可选）" />
        </div>
      </div>

      <div class="form-section">
        <div class="form-section-title">请求配置</div>
        <div class="form-field">
          <label class="field-label">目标地址</label>
          <el-input v-model="form.base_url" placeholder="http://localhost" />
        </div>
        <div class="form-row" style="margin-top:12px">
          <div class="form-field" style="flex:1">
            <label class="field-label">方法 <span class="req">*</span></label>
            <el-select v-model="form.method" style="width:100%">
              <el-option v-for="m in ['GET','POST','PUT','DELETE','PATCH']" :key="m" :value="m" :label="m" />
            </el-select>
          </div>
          <div class="form-field" style="flex:3">
            <label class="field-label">路径 <span class="req">*</span></label>
            <el-input v-model="form.path" placeholder="/api/users/${id}" />
          </div>
        </div>
      </div>

      <div class="form-section">
        <div class="form-section-title">Headers & Body</div>
        <div class="form-field">
          <label class="field-label">请求头</label>
          <div v-for="(v, k, i) in form.headers" :key="i" class="kv-row">
            <el-input :model-value="k" disabled class="kv-key" placeholder="Key" />
            <el-input v-model="form.headers[k]" placeholder="Value" />
            <el-button type="danger" size="small" circle @click="delete form.headers[k]">−</el-button>
          </div>
          <el-button size="small" @click="addHeader" style="margin-top:4px">+ 添加 Header</el-button>
        </div>
        <div class="form-field" style="margin-top:12px">
          <label class="field-label">请求体 (JSON)</label>
          <el-input v-model="bodyStr" type="textarea" :rows="4" placeholder='{"key":"value"}' />
        </div>
      </div>

      <div class="form-section">
        <div class="form-section-title">断言规则 <span class="req">*</span></div>
        <div v-for="(rule, i) in form.validate_rules" :key="i" class="kv-row">
          <el-select v-model="ruleKeys[i]" style="width:170px" @change="onRuleChange(i)">
            <el-option v-for="r in ruleTypes" :key="r" :value="r" :label="r" />
          </el-select>
          <el-input v-model="form.validate_rules[i][ruleKeys[i]]" :placeholder="rulePlaceholder(ruleKeys[i])" />
          <el-button type="danger" size="small" circle @click="form.validate_rules.splice(i,1);ruleKeys.splice(i,1)">−</el-button>
        </div>
        <el-button size="small" @click="addRule" style="margin-top:4px">+ 添加断言</el-button>
      </div>

      <div class="form-section">
        <div class="form-section-title">变量与提取</div>
        <div class="form-field">
          <label class="field-label">请求变量 <span class="hint">— 在 Path / Headers 中用 ${'{'}变量名} 引用</span></label>
          <el-input v-model="varsStr" type="textarea" :rows="2" placeholder='{"token":"xxx","page":1}' />
        </div>
        <div class="form-field" style="margin-top:12px">
          <label class="field-label">提取规则 <span class="hint">— 从响应提取变量，供依赖此用例的其他用例 ${'{'}引用}</span></label>
          <el-input v-model="extractStr" type="textarea" :rows="2" placeholder='{"token":"body.data.token","user_id":"body.data.id"}' />
        </div>
        <div class="form-field" style="margin-top:12px">
          <label class="field-label">依赖的用例 <span class="hint">— 被依赖用例需先执行，其提取的变量通过 ${'{'}xxx} 引用</span></label>
          <el-select v-model="form.needs" multiple filterable allow-create placeholder="选择或输入 case_key" style="width:100%">
            <el-option v-for="k in availableNeeds" :key="k" :value="k" :label="k" />
          </el-select>
        </div>
      </div>

      <div class="form-actions">
        <el-button type="primary" size="large" @click="submit" :loading="saving">保存用例</el-button>
        <el-button size="large" @click="$router.back()">取消</el-button>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getCase, getCases, createCase, updateCase } from '../../api/endpoints'
import { ElMessage } from 'element-plus'

const route = useRoute(); const router = useRouter()
const isCreate = computed(() => route.params.id === 'new')
const saving = ref(false)
const allCaseKeys = ref([])

const ruleTypes = ['equals','not_equals','contains','not_contains','exists','not_exists','in','not_in','regex_match','greater_than','greater_or_equals','less_than','less_or_equals','length_equals']
const ruleKeys = ref([])

const availableNeeds = computed(() => {
  const own = isCreate.value ? '' : form.case_key
  return allCaseKeys.value.filter(k => k !== own)
})

const form = reactive({
  case_key:'', name:'', description:'', base_url:'', method:'GET', path:'/',
  headers:{}, body_type:'json', variables:{}, validate_rules:[], extract_rules:{}, needs:[], protocol:'http',
})
const bodyStr = ref(''); const varsStr = ref(''); const extractStr = ref('')

function addHeader() { const k = prompt('Header Key'); if (k) form.headers[k] = '' }
function addRule() { form.validate_rules.push({equals:['status_code',200]}); ruleKeys.value.push('equals') }
function onRuleChange(i) { const k = ruleKeys.value[i]; form.validate_rules[i] = { [k]: '' } }

function rulePlaceholder(type) {
  return { equals:'["status_code",200]', contains:'["body","text"]', exists:'["body.data"]', in:'["body.role",["admin","user"]]', greater_than:'["body.age",18]' }[type] || '路径, 值'
}

async function submit() {
  saving.value = true
  try {
    try { if (bodyStr.value) form.body = JSON.parse(bodyStr.value) } catch {}
    try { if (varsStr.value) form.variables = JSON.parse(varsStr.value) } catch {}
    try { if (extractStr.value) form.extract_rules = JSON.parse(extractStr.value) } catch {}
    form.validate_rules = form.validate_rules.map((r,i) => {
      const k = ruleKeys.value[i]; const v = r[k]; let val
      try { val = JSON.parse(v) } catch { val = v }
      return { [k]: val }
    })
    if (isCreate.value) { await createCase(form); ElMessage.success('创建成功') }
    else { await updateCase(route.params.id, form); ElMessage.success('保存成功') }
    router.push('/cases')
  } catch (e) { ElMessage.error(e.response?.data?.msg || '保存失败') }
  finally { saving.value = false }
}

onMounted(async () => {
  try {
    const res = await getCases(1, 500)
    allCaseKeys.value = (res.data.data.list || res.data.data || []).map(c => c.case_key)
  } catch {}

  if (!isCreate.value) {
    try {
      const res = await getCase(route.params.id); const d = res.data.data
      Object.keys(form).forEach(k => { if (k in d) form[k] = d[k] })
      bodyStr.value = d.body ? JSON.stringify(d.body,null,2) : ''
      varsStr.value = d.variables ? JSON.stringify(d.variables,null,2) : ''
      extractStr.value = d.extract_rules ? JSON.stringify(d.extract_rules,null,2) : ''
      form.validate_rules = d.validate_rules || []
      ruleKeys.value = form.validate_rules.map(r => Object.keys(r)[0] || 'equals')
    } catch { ElMessage.error('加载失败') }
  }
})
</script>

<style scoped>
.form-grid { max-width: 900px; }
.form-section { background: var(--bg-card); border: 1px solid var(--border); border-radius: var(--radius-lg); padding: 20px; margin-bottom: 16px; }
.form-section-title { font-size: 14px; font-weight: 600; color: var(--text-primary); margin-bottom: 16px; padding-bottom: 8px; border-bottom: 1px solid var(--border); }
.form-row { display: flex; gap: 12px; }
.form-field { flex: 1; }
.field-label { display: block; font-size: 13px; color: var(--text-secondary); margin-bottom: 4px; font-weight: 500; }
.req { color: var(--red); }
.hint { color: var(--text-muted); font-weight: 400; font-size: 12px; }
.kv-row { display: flex; gap: 8px; margin-bottom: 4px; align-items: center; }
.kv-key { flex: 1; }
.kv-row .el-input { flex: 3; }
.form-actions { display: flex; gap: 12px; padding-top: 8px; }
</style>
