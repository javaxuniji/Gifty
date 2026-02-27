<template>
  <div class="ledger-list">
    <div class="page-header">
      <div>
        <h1 class="page-title">📚 账本管理</h1>
        <p class="page-sub">管理您的所有礼金账本</p>
      </div>
      <el-button type="primary" :icon="Plus" @click="router.push('/dashboard')">前往创建</el-button>
    </div>

    <div v-if="ledgers.length === 0 && !loading" class="empty-state glass-card">
      <div class="empty-icon">📖</div>
      <p>还没有账本，去仪表盘创建吧</p>
      <el-button type="primary" @click="router.push('/dashboard')">去创建</el-button>
    </div>

    <div class="ledger-table-wrap glass-card" v-loading="loading">
      <el-table :data="ledgers" style="width:100%" @row-click="(row) => router.push(`/ledgers/${row.id}`)">
        <el-table-column label="活动名称" prop="title" min-width="160">
          <template #default="{ row }">
            <div class="ledger-name-cell">
              <span class="event-icon-sm">{{ eventIcon(row.event_type) }}</span>
              <strong>{{ row.title }}</strong>
            </div>
          </template>
        </el-table-column>
        <el-table-column label="日期" prop="event_date" width="130">
          <template #default="{ row }">{{ formatDate(row.event_date) }}</template>
        </el-table-column>
        <el-table-column label="备注" prop="description" min-width="160" show-overflow-tooltip />
        <el-table-column label="创建时间" width="160">
          <template #default="{ row }">{{ formatDate(row.created_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="200" fixed="right">
          <template #default="{ row }">
            <el-button size="small" type="primary" @click.stop="router.push(`/ledgers/${row.id}`)">查看</el-button>
            <el-button size="small" @click.stop="router.push(`/ledgers/${row.id}/ai-upload`)">AI录入</el-button>
          </template>
        </el-table-column>
      </el-table>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { Plus } from '@element-plus/icons-vue'
import { getLedgers } from '@/api/ledger.js'

const router = useRouter()
const loading = ref(false)
const ledgers = ref([])

const eventIcons = { wedding: '🎊', birthday: '🎂', funeral: '🕊️', fullmoon: '🌕', other: '🎉' }
const eventIcon = (t) => eventIcons[t] || '🎁'
const formatDate = (d) => d ? new Date(d).toLocaleDateString('zh-CN') : '—'

async function fetchLedgers() {
  loading.value = true
  try { ledgers.value = await getLedgers() || [] } finally { loading.value = false }
}

onMounted(fetchLedgers)
</script>

<style scoped>
.ledger-list { max-width: 1000px; }
.page-header { display: flex; justify-content: space-between; align-items: flex-start; margin-bottom: 24px; }
.page-title { font-size: 22px; font-weight: 700; color: var(--text-primary); }
.page-sub { font-size: 13px; color: var(--text-secondary); margin-top: 4px; }
.ledger-table-wrap { padding: 0; overflow: hidden; border-radius: 16px; }
.ledger-name-cell { display: flex; align-items: center; gap: 8px; cursor: pointer; }
.event-icon-sm { font-size: 20px; }
.empty-state { text-align: center; padding: 60px; display: flex; flex-direction: column; align-items: center; gap: 12px; }
.empty-icon { font-size: 48px; }
</style>
