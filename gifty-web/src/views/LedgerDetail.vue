<template>
  <div class="ledger-detail">
    <!-- Header -->
    <div class="detail-header">
      <div class="header-left">
        <el-button :icon="ArrowLeft" @click="router.back()" circle text />
        <div>
          <h1 class="page-title">{{ ledger?.title }}</h1>
          <p class="page-sub">{{ formatDate(ledger?.event_date) }} &middot; {{ totalEntries }} 条记录</p>
        </div>
      </div>
      <div class="header-actions">
        <el-button :icon="Camera" @click="router.push(`/ledgers/${ledgerId}/ai-upload`)">AI 识别录入</el-button>
        <el-button :icon="Plus" type="primary" @click="showAddDialog = true">手动添加</el-button>
        <el-button :icon="Download" @click="handleExport">导出 Excel</el-button>
      </div>
    </div>

    <!-- Tabs: 礼金记录 / 礼品清单 -->
    <el-tabs v-model="activeTab" class="detail-tabs">
      <!-- Entries Tab -->
      <el-tab-pane label="礼金记录" name="entries">
        <!-- Filters -->
        <div class="filter-bar glass-card">
          <el-input v-model="filters.keyword" placeholder="搜索姓名..." clearable style="width:200px" @change="fetchEntries" />
          <el-select v-model="filters.category" placeholder="全部分类" clearable style="width:140px" @change="fetchEntries">
            <el-option v-for="c in categories" :key="c" :label="c" :value="c" />
          </el-select>
          <el-select v-model="filters.is_returned" placeholder="还礼状态" clearable style="width:130px" @change="fetchEntries">
            <el-option label="未还礼" :value="false" />
            <el-option label="已还礼" :value="true" />
          </el-select>
          <el-button @click="resetFilters">重置</el-button>
        </div>

        <!-- Table -->
        <div class="table-wrap glass-card" v-loading="loading">
          <el-table :data="entries" style="width:100%">
            <el-table-column type="index" label="#" width="55" />
            <el-table-column label="姓名" prop="guest_name" min-width="100" />
            <el-table-column label="金额" min-width="110">
              <template #default="{ row }">
                <span class="amount">¥ {{ row.amount.toLocaleString() }}</span>
              </template>
            </el-table-column>
            <el-table-column label="分类" prop="category" width="110">
              <template #default="{ row }">
                <el-tag size="small" effect="plain" round>{{ row.category || '未分类' }}</el-tag>
              </template>
            </el-table-column>
            <el-table-column label="还礼" width="90">
              <template #default="{ row }">
                <el-tag :type="row.is_returned ? 'success' : 'warning'" size="small" round>
                  {{ row.is_returned ? '已还' : '待还' }}
                </el-tag>
              </template>
            </el-table-column>
            <el-table-column label="备注" prop="remark" min-width="120" show-overflow-tooltip />
            <el-table-column label="操作" width="130" fixed="right">
              <template #default="{ row }">
                <el-button size="small" text :icon="Edit" @click="openEditEntry(row)">编辑</el-button>
                <el-button size="small" text :icon="Delete" style="color:#ef4444" @click="handleDeleteEntry(row)">删</el-button>
              </template>
            </el-table-column>
          </el-table>

          <div class="pagination-bar">
            <el-pagination
              v-model:current-page="pagination.page"
              v-model:page-size="pagination.pageSize"
              :total="totalEntries"
              :page-sizes="[10, 20, 50]"
              layout="total, sizes, prev, pager, next"
              @change="fetchEntries"
            />
          </div>
        </div>
      </el-tab-pane>

      <!-- Gift List Tab -->
      <el-tab-pane label="礼品清单" name="gifts">
        <GiftList :ledger-id="ledgerId" />
      </el-tab-pane>
    </el-tabs>

    <!-- Stats bottom bar (only for entries tab) -->
    <div class="stats-bar glass-card" v-if="totalEntries > 0 && activeTab === 'entries'">
      <div class="stat-item">
        <span class="stat-label">总人数</span>
        <span class="stat-val">{{ stats?.total_guests || 0 }}</span>
      </div>
      <div class="stat-item">
        <span class="stat-label">总金额</span>
        <span class="stat-val primary">¥ {{ (stats?.total_amount || 0).toLocaleString() }}</span>
      </div>
      <div class="stat-item">
        <span class="stat-label">最大礼金</span>
        <span class="stat-val">{{ stats?.max_entry ? `${stats.max_entry.guest_name} ¥${stats.max_entry.amount}` : '-' }}</span>
      </div>
      <div class="stat-item">
        <span class="stat-label">已还礼</span>
        <span class="stat-val">{{ stats?.return_stats?.returned || 0 }} / {{ totalEntries }}</span>
      </div>
    </div>

    <!-- Add / Edit Dialog -->
    <el-dialog v-model="showAddDialog" :title="editEntry ? '编辑条目' : '添加礼金记录'" width="480px" align-center>
      <el-form ref="entryFormRef" :model="entryForm" :rules="entryRules" label-width="80px">
        <el-form-item label="姓名" prop="guest_name">
          <el-input v-model="entryForm.guest_name" placeholder="送礼人姓名" />
        </el-form-item>
        <el-form-item label="金额" prop="amount">
          <!-- Smart amount quick-select chips -->
          <div class="amount-chips">
            <el-tag
              v-for="amt in smartAmounts"
              :key="amt"
              :type="entryForm.amount === amt ? 'primary' : 'info'"
              class="amount-chip"
              :class="{ active: entryForm.amount === amt }"
              @click="entryForm.amount = amt"
              effect="plain"
              round
              style="cursor:pointer; margin:2px 4px 2px 0;"
            >¥{{ amt.toLocaleString() }}</el-tag>
          </div>
          <el-input-number v-model="entryForm.amount" :min="0.01" :precision="2" style="width:100%; margin-top:6px" />
        </el-form-item>
        <el-form-item label="分类">
          <el-select v-model="entryForm.category" placeholder="选择关系" allow-create filterable style="width:100%">
            <el-option v-for="c in categories" :key="c" :label="c" :value="c" />
          </el-select>
        </el-form-item>
        <el-form-item label="已还礼" v-if="editEntry">
          <el-switch v-model="entryForm.is_returned" />
        </el-form-item>
        <el-form-item label="备注">
          <el-input v-model="entryForm.remark" type="textarea" :rows="2" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showAddDialog = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="handleSaveEntry">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { ArrowLeft, Plus, Camera, Download, Edit, Delete } from '@element-plus/icons-vue'
import { getLedger, getLedgerStats } from '@/api/ledger.js'
import { getEntries, createEntry, updateEntry, deleteEntry, exportExcel } from '@/api/entry.js'
import { getCommonAmounts } from '@/api/gift.js'
import GiftList from '@/components/GiftList.vue'

const route = useRoute()
const router = useRouter()
const ledgerId = computed(() => Number(route.params.id))

const loading = ref(false)
const saving = ref(false)
const ledger = ref(null)
const entries = ref([])
const totalEntries = ref(0)
const stats = ref(null)
const showAddDialog = ref(false)
const editEntry = ref(null)
const entryFormRef = ref()

const categories = ['亲戚', '朋友', '同事', '同学', '邻居', '其他']
const filters = reactive({ keyword: '', category: '', is_returned: undefined })
const pagination = reactive({ page: 1, pageSize: 20 })
const entryForm = reactive({ guest_name: '', amount: 0, category: '亲戚', is_returned: false, remark: '' })

// Tab state
const activeTab = ref('entries')

// Smart amount quick-select
const PRESET_AMOUNTS = [100, 200, 500, 1000, 2000]
const historyAmounts = ref([])
const smartAmounts = computed(() => {
  const merged = [...new Set([...historyAmounts.value, ...PRESET_AMOUNTS])]
  return merged.sort((a, b) => a - b).slice(0, 8)
})

async function fetchCommonAmounts() {
  try {
    const result = await getCommonAmounts(ledgerId.value)
    historyAmounts.value = Array.isArray(result) ? result : []
  } catch (_) {
    historyAmounts.value = []
  }
}

const entryRules = {
  guest_name: [{ required: true, message: '请输入姓名', trigger: 'blur' }],
  amount: [{ required: true, type: 'number', min: 0.01, message: '金额必须大于0', trigger: 'change' }],
}

const formatDate = (d) => d ? new Date(d).toLocaleDateString('zh-CN') : '-'

async function fetchAll() {
  loading.value = true
  try {
    const [l, e, s] = await Promise.all([
      getLedger(ledgerId.value),
      getEntries(ledgerId.value, { page: pagination.page, page_size: pagination.pageSize, ...filters }),
      getLedgerStats(ledgerId.value),
    ])
    ledger.value = l
    entries.value = e?.list || []
    totalEntries.value = e?.total || 0
    stats.value = s
  } finally {
    loading.value = false
  }
}

async function fetchEntries() {
  pagination.page = 1
  const [e, s] = await Promise.all([
    getEntries(ledgerId.value, { page: pagination.page, page_size: pagination.pageSize, ...filters }),
    getLedgerStats(ledgerId.value),
  ])
  entries.value = e?.list || []
  totalEntries.value = e?.total || 0
  stats.value = s
}

function resetFilters() {
  Object.assign(filters, { keyword: '', category: '', is_returned: undefined })
  fetchEntries()
}

function openEditEntry(entry) {
  editEntry.value = entry
  Object.assign(entryForm, {
    guest_name: entry.guest_name,
    amount: entry.amount,
    category: entry.category,
    is_returned: entry.is_returned,
    remark: entry.remark,
  })
  showAddDialog.value = true
}

async function handleSaveEntry() {
  await entryFormRef.value?.validate()
  saving.value = true
  try {
    if (editEntry.value) {
      await updateEntry(editEntry.value.id, entryForm)
      ElMessage.success('修改成功')
    } else {
      await createEntry(ledgerId.value, entryForm)
      ElMessage.success('添加成功')
    }
    showAddDialog.value = false
    editEntry.value = null
    Object.assign(entryForm, { guest_name: '', amount: 0, category: '亲戚', is_returned: false, remark: '' })
    fetchAll()
  } finally {
    saving.value = false
  }
}

async function handleDeleteEntry(entry) {
  await ElMessageBox.confirm(`确定删除「${entry.guest_name}」的记录吗？`, '删除确认', { type: 'warning' })
  await deleteEntry(entry.id)
  ElMessage.success('已删除')
  fetchAll()
}

async function handleExport() {
  try {
    const response = await exportExcel(ledgerId.value)
    const blob = new Blob([response], { type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet' })
    const url = URL.createObjectURL(blob)
    const a = document.createElement('a')
    a.href = url
    a.download = `${ledger.value?.title || '礼金明细'}.xlsx`
    a.click()
    URL.revokeObjectURL(url)
    ElMessage.success('导出成功')
  } catch {
    ElMessage.error('导出失败')
  }
}

onMounted(() => { fetchAll(); fetchCommonAmounts() })
</script>

<style scoped>
.ledger-detail { max-width: 1100px; }
.detail-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 20px; flex-wrap: wrap; gap: 12px; }
.header-left { display: flex; align-items: center; gap: 12px; }
.header-actions { display: flex; gap: 8px; flex-wrap: wrap; }
.page-title { font-size: 22px; font-weight: 700; color: var(--text-primary); }
.page-sub { font-size: 13px; color: var(--text-secondary); margin-top: 2px; }

.detail-tabs { margin-bottom: 16px; }

.filter-bar {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 14px 16px;
  margin-bottom: 16px;
  flex-wrap: wrap;
}

.table-wrap { padding: 0; overflow: hidden; border-radius: 16px; margin-bottom: 16px; }

.amount { color: var(--primary-light); font-weight: 600; font-size: 15px; }

.pagination-bar {
  display: flex;
  justify-content: flex-end;
  padding: 12px 16px;
  border-top: 1px solid var(--border-color);
}

.stats-bar {
  display: flex;
  gap: 32px;
  padding: 16px 24px;
  flex-wrap: wrap;
}
.stat-item { display: flex; flex-direction: column; gap: 2px; }
.stat-label { font-size: 12px; color: var(--text-secondary); }
.stat-val { font-size: 18px; font-weight: 700; color: var(--text-primary); }
.stat-val.primary { color: var(--primary-light); }

.amount-chips { display: flex; flex-wrap: wrap; gap: 4px; margin-bottom: 2px; }
.amount-chip.active { border-color: var(--primary); }
</style>
