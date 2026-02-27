<template>
  <div class="dashboard">
    <!-- Summary stats -->
    <div class="stats-grid">
      <div v-for="stat in summaryStats" :key="stat.key" class="stat-card glass-card">
        <div class="stat-icon" :style="{ background: stat.gradient }">
          <el-icon :size="22"><component :is="stat.icon" /></el-icon>
        </div>
        <div class="stat-info">
          <div class="stat-value">{{ stat.value }}</div>
          <div class="stat-label">{{ stat.label }}</div>
        </div>
      </div>
    </div>

    <!-- My ledgers -->
    <div class="section-header">
      <h2 class="section-title">📚 我的账本</h2>
      <el-button type="primary" :icon="Plus" @click="showCreateDialog = true">创建账本</el-button>
    </div>

    <div v-if="ledgers.length === 0 && !loading" class="empty-state">
      <div class="empty-icon">📖</div>
      <p>还没有账本，点击"创建账本"开始记录礼金</p>
    </div>

    <div class="ledger-grid" v-loading="loading">
      <div v-for="ledger in ledgers" :key="ledger.id" class="ledger-card glass-card">
        <div class="ledger-header">
          <span class="ledger-event-icon">{{ eventIcon(ledger.event_type) }}</span>
          <div class="ledger-actions">
            <el-button text :icon="Edit" @click.stop="openEditDialog(ledger)" circle />
            <el-button text :icon="Delete" @click.stop="handleDelete(ledger)" circle style="color:#ef4444" />
          </div>
        </div>
        <h3 class="ledger-title">{{ ledger.title }}</h3>
        <p class="ledger-date">{{ formatDate(ledger.event_date) }}</p>
        <div class="ledger-footer">
          <el-button type="primary" size="small" plain @click="router.push(`/ledgers/${ledger.id}`)">查看明细</el-button>
          <el-button size="small" @click="router.push(`/ledgers/${ledger.id}/ai-upload`)">
            <el-icon><Camera /></el-icon> AI 录入
          </el-button>
        </div>
      </div>
    </div>

    <!-- Create / Edit Dialog -->
    <el-dialog v-model="showCreateDialog" :title="editTarget ? '编辑账本' : '创建账本'" width="480px" align-center>
      <el-form ref="formRef" :model="form" :rules="rules" label-width="80px">
        <el-form-item label="账本名称" prop="title">
          <el-input v-model="form.title" placeholder="如：我的婚礼、父亲六十寿宴" />
        </el-form-item>
        <el-form-item label="活动类型" prop="event_type">
          <el-select v-model="form.event_type" placeholder="选择类型" style="width:100%">
            <el-option v-for="t in eventTypes" :key="t.value" :label="t.label" :value="t.value" />
          </el-select>
        </el-form-item>
        <el-form-item label="活动日期">
          <el-date-picker v-model="form.event_date" type="date" placeholder="选择日期" style="width:100%" value-format="YYYY-MM-DDTHH:mm:ssZ" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="form.description" type="textarea" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreateDialog = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="handleSave">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Plus, Edit, Delete, Camera } from '@element-plus/icons-vue'
import { getLedgers, createLedger, updateLedger, deleteLedger } from '@/api/ledger.js'

const router = useRouter()
const loading = ref(false)
const saving = ref(false)
const ledgers = ref([])
const showCreateDialog = ref(false)
const editTarget = ref(null)
const formRef = ref()

const form = reactive({ title: '', event_type: 'wedding', event_date: null, description: '' })
const rules = {
  title: [{ required: true, message: '请输入账本名称', trigger: 'blur' }],
}

const eventTypes = [
  { value: 'wedding', label: '🎊 婚礼' },
  { value: 'birthday', label: '🎂 寿宴/生日' },
  { value: 'funeral', label: '⚪ 葬礼/白事' },
  { value: 'fullmoon', label: '🌕 满月/百天' },
  { value: 'other', label: '🎉 其他' },
]

const eventIcons = { wedding: '🎊', birthday: '🎂', funeral: '🕊️', fullmoon: '🌕', other: '🎉' }
const eventIcon = (type) => eventIcons[type] || '🎁'

const formatDate = (d) => d ? new Date(d).toLocaleDateString('zh-CN') : '未设置日期'

const summaryStats = computed(() => [
  { key: 'ledgers', label: '账本总数', value: ledgers.value.length, icon: 'Notebook', gradient: 'linear-gradient(135deg,#6366f1,#4f46e5)' },
])

async function fetchLedgers() {
  loading.value = true
  try {
    ledgers.value = await getLedgers() || []
  } finally {
    loading.value = false
  }
}

function openEditDialog(ledger) {
  editTarget.value = ledger
  Object.assign(form, {
    title: ledger.title,
    event_type: ledger.event_type,
    event_date: ledger.event_date,
    description: ledger.description,
  })
  showCreateDialog.value = true
}

async function handleSave() {
  await formRef.value?.validate()
  saving.value = true
  try {
    if (editTarget.value) {
      await updateLedger(editTarget.value.id, form)
      ElMessage.success('账本更新成功')
    } else {
      await createLedger(form)
      ElMessage.success('账本创建成功')
    }
    showCreateDialog.value = false
    editTarget.value = null
    Object.assign(form, { title: '', event_type: 'wedding', event_date: null, description: '' })
    fetchLedgers()
  } finally {
    saving.value = false
  }
}

async function handleDelete(ledger) {
  await ElMessageBox.confirm(`确定删除账本「${ledger.title}」吗？此操作不可恢复。`, '删除确认', {
    type: 'warning',
    confirmButtonText: '确认删除',
    confirmButtonClass: 'el-button--danger',
  })
  await deleteLedger(ledger.id)
  ElMessage.success('已删除')
  fetchLedgers()
}

onMounted(fetchLedgers)
</script>

<style scoped>
.dashboard { max-width: 1200px; }

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(200px, 1fr));
  gap: 16px;
  margin-bottom: 32px;
}

.stat-card {
  display: flex;
  align-items: center;
  gap: 16px;
  padding: 20px;
}

.stat-icon {
  width: 48px;
  height: 48px;
  border-radius: 12px;
  display: flex;
  align-items: center;
  justify-content: center;
  color: #fff;
  flex-shrink: 0;
}

.stat-value {
  font-size: 24px;
  font-weight: 700;
  color: var(--text-primary);
}

.stat-label {
  font-size: 13px;
  color: var(--text-secondary);
  margin-top: 2px;
}

.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.section-title {
  font-size: 18px;
  font-weight: 600;
  color: var(--text-primary);
}

.ledger-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 16px;
}

.ledger-card {
  padding: 20px;
  cursor: pointer;
  transition: all 0.2s;
}

.ledger-card:hover {
  border-color: rgba(99, 102, 241, 0.3);
  box-shadow: 0 8px 32px rgba(99, 102, 241, 0.12);
  transform: translateY(-2px);
}

.ledger-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 10px;
}

.ledger-event-icon { font-size: 32px; }

.ledger-title {
  font-size: 18px;
  font-weight: 600;
  color: var(--text-primary);
  margin-bottom: 4px;
}

.ledger-date {
  font-size: 13px;
  color: var(--text-secondary);
  margin-bottom: 16px;
}

.ledger-footer {
  display: flex;
  gap: 8px;
}

.empty-state {
  text-align: center;
  padding: 60px 0;
  color: var(--text-secondary);
}

.empty-icon { font-size: 48px; margin-bottom: 12px; }
</style>
