<template>
  <div>
    <h2>{{ isCreate ? '创建用例' : '编辑用例' }}</h2>
    <el-form :model="form" label-width="110px" style="max-width:800px;margin-top:20px">
      <el-form-item label="标识 (case_key)" required>
        <el-input v-model="form.case_key" :disabled="!isCreate" />
      </el-form-item>
      <el-form-item label="名称" required>
        <el-input v-model="form.name" />
      </el-form-item>
      <el-form-item label="描述">
        <el-input v-model="form.description" type="textarea" :rows="2" />
      </el-form-item>
      <el-form-item label="目标地址">
        <el-input v-model="form.base_url" placeholder="http://localhost" />
      </el-form-item>
      <el-row :gutter="16">
        <el-col :span="8">
          <el-form-item label="方法" required>
            <el-select v-model="form.method">
              <el-option v-for="m in ['GET','POST','PUT','DELETE','PATCH']" :key="m" :value="m" />
            </el-select>
          </el-form-item>
        </el-col>
        <el-col :span="16">
          <el-form-item label="路径" required>
            <el-input v-model="form.path" placeholder="/api/users" />
          </el-form-item>
        </el-col>
      </el-row>
      <el-form-item label="请求头">
        <div v-for="(v, k, i) in form.headers" :key="i" style="display:flex;gap:8px;margin-bottom:4px">
          <el-input v-model="form.headers[k]" style="flex:3" placeholder="值" />
          <el-input :model-value="k" disabled style="flex:2" placeholder="键" />
          <el-button @click="delete form.headers[k]">删</el-button>
        </div>
        <el-button @click="addHeader">+ 添加</el-button>
      </el-form-item>
      <el-form-item label="请求体 (JSON)">
        <el-input v-model="bodyStr" type="textarea" :rows="4" placeholder='{"key":"value"}' />
      </el-form-item>
      <el-form-item label="变量 (JSON)">
        <el-input v-model="varsStr" type="textarea" :rows="2" placeholder='{"token":"xxx"}' />
      </el-form-item>
      <el-form-item label="断言规则" required>
        <div v-for="(rule, i) in form.validate_rules" :key="i" style="display:flex;gap:8px;margin-bottom:4px;align-items:center">
          <el-select v-model="ruleKeys[i]" style="width:160px" @change="onRuleChange(i)">
            <el-option v-for="r in ruleTypes" :key="r" :value="r" />
          </el-select>
          <el-input v-model="form.validate_rules[i][ruleKeys[i]]" :placeholder="rulePlaceholder(ruleKeys[i])" />
          <el-button @click="form.validate_rules.splice(i,1);ruleKeys.splice(i,1)">删</el-button>
        </div>
        <el-button @click="addRule">+ 添加断言</el-button>
      </el-form-item>
      <el-form-item label="提取规则 (JSON)">
        <el-input v-model="extractStr" type="textarea" :rows="2" placeholder='{"token":"body.data.token"}' />
      </el-form-item>
      <el-form-item label="依赖 (needs)">
        <el-select v-model="form.needs" multiple filterable allow-create placeholder="依赖的 case_key" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="submit" :loading="saving">保存</el-button>
        <el-button @click="$router.back()">取消</el-button>
      </el-form-item>
    </el-form>
  </div>
</template>

<script setup>
import { ref, reactive, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { getCase, createCase, updateCase } from '../../api/endpoints'
import { ElMessage } from 'element-plus'

const route = useRoute()
const router = useRouter()
const isCreate = computed(() => route.params.id === 'new')
const saving = ref(false)

const ruleTypes = ['equals', 'not_equals', 'contains', 'not_contains', 'exists', 'not_exists', 'in', 'not_in', 'regex_match', 'greater_than', 'greater_or_equals', 'less_than', 'less_or_equals', 'length_equals']
const ruleKeys = ref([])

const form = reactive({
  case_key: '',
  name: '',
  description: '',
  base_url: '',
  method: 'GET',
  path: '/',
  headers: {},
  body_type: 'json',
  variables: {},
  validate_rules: [],
  extract_rules: {},
  needs: [],
  protocol: 'http',
})

const bodyStr = ref('')
const varsStr = ref('')
const extractStr = ref('')

function addHeader() {
  const k = prompt('Header 名称')
  if (k) form.headers[k] = ''
}

function addRule() {
  form.validate_rules.push({ equals: ['status_code', 200] })
  ruleKeys.value.push('equals')
}

function onRuleChange(i) {
  const k = ruleKeys.value[i]
  form.validate_rules[i] = { [k]: '' }
}

function rulePlaceholder(type) {
  const m = {
    equals: '["status_code", 200]',
    contains: '["body", "text"]',
    exists: '["body.data"]',
    in: '["body.role", ["admin","user"]]',
    greater_than: '["body.data.age", 18]',
  }
  return m[type] || '路径, 值'
}

async function submit() {
  saving.value = true
  try {
    if (bodyStr.value) {
      try { form.body = JSON.parse(bodyStr.value) } catch {}
    }
    if (varsStr.value) {
      try { form.variables = JSON.parse(varsStr.value) } catch {}
    }
    if (extractStr.value) {
      try { form.extract_rules = JSON.parse(extractStr.value) } catch {}
    }
    form.validate_rules = form.validate_rules.map((r, i) => {
      const k = ruleKeys.value[i]
      const v = r[k]
      let val
      try { val = JSON.parse(v) } catch { val = v }
      return { [k]: val }
    })

    if (isCreate.value) {
      await createCase(form)
      ElMessage.success('创建成功')
    } else {
      await updateCase(route.params.id, form)
      ElMessage.success('保存成功')
    }
    router.push('/cases')
  } catch (e) {
    ElMessage.error(e.response?.data?.msg || '保存失败')
  } finally {
    saving.value = false
  }
}

onMounted(async () => {
  if (!isCreate.value) {
    try {
      const res = await getCase(route.params.id)
      const d = res.data.data
      Object.keys(form).forEach(k => {
        if (k in d) form[k] = d[k]
      })
      bodyStr.value = d.body ? JSON.stringify(d.body, null, 2) : ''
      varsStr.value = d.variables ? JSON.stringify(d.variables, null, 2) : ''
      extractStr.value = d.extract_rules ? JSON.stringify(d.extract_rules, null, 2) : ''
      form.validate_rules = d.validate_rules || []
      ruleKeys.value = form.validate_rules.map(r => Object.keys(r)[0] || 'equals')
    } catch (e) {
      ElMessage.error('加载失败')
    }
  }
})
</script>
