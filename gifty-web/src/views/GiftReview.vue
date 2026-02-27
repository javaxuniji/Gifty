<template>
  <div class="gift-review">
    <div class="page-header">
      <div class="header-left">
        <el-button :icon="ArrowLeft" @click="router.back()" circle text />
        <div>
          <h1 class="page-title">🎁 礼品识别校对</h1>
          <p class="page-sub">请核对 AI 识别的礼品清单，确认后入库</p>
        </div>
      </div>
      <div class="header-actions">
        <el-button type="primary" :loading="saving" @click="handleConfirm">确认并入库</el-button>
      </div>
    </div>

    <div class="split-pane" v-loading="loading">
      <!-- Left: placeholder (no image stored for gift tasks) -->
      <div class="pane pane-info glass-card">
        <div class="info-header">📊 识别统计</div>
        <div class="stats-grid">
          <div class="stat-box">
            <span class="stat-n">{{ items.length }}</span>
            <span class="stat-label">识别礼品数</span>
          </div>
          <div class="stat-box">
            <span class="stat-n">{{ totalValue }}</span>
            <span class="stat-label">估值总额</span>
          </div>
        </div>
        <div class="info-note">
          <p>🟢 置信度高</p>
          <p>🟡 置信度中等，建议核对</p>
          <p>🔴 置信度低，需人工核查</p>
        </div>
      </div>

      <!-- Right: Editable gift table -->
      <div class="pane pane-right glass-card">
        <div class="table-toolbar">
          <span class="toolbar-title">🎁 礼品清单 ({{ items.length }}件)</span>
          <el-button size="small" :icon="Plus" @click="addRow">添加行</el-button>
        </div>

        <div class="table-container">
          <el-table :data="items" style="width: 100%" height="100%" :row-class-name="tableRowClassName">
            <el-table-column type="index" width="45" />

            <el-table-column label="礼品名称" min-width="120">
              <template #default="{ row }">
                <el-input v-model="row.gift_name" size="small" placeholder="礼品名称" />
              </template>
            </el-table-column>

            <el-table-column label="数量" width="70">
              <template #default="{ row }">
                <el-input-number v-model="row.quantity" :min="1" :controls="false" size="small" style="width:100%" />
              </template>
            </el-table-column>

            <el-table-column label="估值区间(¥)" min-width="140">
              <template #default="{ row }">
                <div class="price-range">
                  <el-input-number v-model="row.value_min" :min="0" :controls="false" size="small" style="width:60px" />
                  <span class="range-sep">~</span>
                  <el-input-number v-model="row.value_max" :min="0" :controls="false" size="small" style="width:60px" />
                </div>
              </template>
            </el-table-column>

            <el-table-column label="还礼建议" min-width="160">
              <template #default="{ row }">
                <el-input v-model="row.return_suggestion" size="small" placeholder="还礼建议" />
              </template>
            </el-table-column>

            <el-table-column label="置信度" width="70" align="center">
              <template #default="{ row }">
                <span :title="row.confidence?.toString()">{{ getConfidenceIcon(row.confidence) }}</span>
              </template>
            </el-table-column>

            <el-table-column width="50" fixed="right">
              <template #default="{ $index }">
                <el-button text :icon="Delete" style="color:#ef4444;padding:4px" @click="removeRow($index)" />
              </template>
            </el-table-column>
          </el-table>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { ArrowLeft, Plus, Delete } from '@element-plus/icons-vue'
import { getGiftTask, confirmGiftTask } from '@/api/gift.js'

const route = useRoute()
const router = useRouter()
const taskId = route.params.taskId

const loading = ref(false)
const saving = ref(false)
const task = ref(null)
const items = ref([])

const totalValue = computed(() => {
  const sum = items.value.reduce((acc, it) => acc + ((it.value_min + it.value_max) / 2 * it.quantity), 0)
  return `¥${sum.toFixed(0)}`
})

async function fetchTask() {
  loading.value = true
  try {
    const data = await getGiftTask(taskId)
    task.value = data
    if (data.parsed_result) {
      try {
        const parsed = JSON.parse(data.parsed_result)
        items.value = (parsed.items || []).map(i => ({
          gift_name: i.gift_name || '',
          quantity: i.quantity || 1,
          value_min: i.value_min || 0,
          value_max: i.value_max || 0,
          return_suggestion: i.return_suggestion || '',
          confidence: i.confidence !== undefined ? i.confidence : 1.0,
        }))
      } catch (e) {
        ElMessage.error('解析AI结果失败')
      }
    }
  } finally {
    loading.value = false
  }
}

function addRow() {
  items.value.push({ gift_name: '', quantity: 1, value_min: 0, value_max: 0, return_suggestion: '', confidence: 1.0 })
}
function removeRow(idx) { items.value.splice(idx, 1) }

function getConfidenceIcon(score) {
  if (score === undefined || score >= 0.8) return '🟢'
  if (score >= 0.6) return '🟡'
  return '🔴'
}
function tableRowClassName({ row }) {
  return (row.confidence !== undefined && row.confidence < 0.6) ? 'warning-row' : ''
}

async function handleConfirm() {
  if (items.value.length === 0) { ElMessage.warning('没有可入库的数据'); return }
  for (let i = 0; i < items.value.length; i++) {
    if (!items.value[i].gift_name) { ElMessage.error(`第 ${i+1} 行礼品名称不能为空`); return }
  }
  saving.value = true
  try {
    await confirmGiftTask(taskId, items.value)
    ElMessage.success('礼品清单已入库！')
    router.replace(`/ledgers/${task.value.ledger_id}`)
  } finally {
    saving.value = false
  }
}

onMounted(fetchTask)
</script>

<style scoped>
.gift-review { height: 100%; display: flex; flex-direction: column; }
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; flex-shrink: 0; }
.header-left { display: flex; align-items: center; gap: 12px; }
.page-title { font-size: 20px; font-weight: 700; color: var(--text-primary); }
.page-sub { font-size: 13px; color: var(--text-secondary); margin-top: 2px; }
.split-pane { flex: 1; display: flex; gap: 16px; min-height: 0; overflow: hidden; }
.pane { flex: 1; display: flex; flex-direction: column; overflow: hidden; border-radius: 12px; }
.pane-info { flex: 0 0 240px; padding: 20px; gap: 16px; }
.info-header { font-size: 15px; font-weight: 600; color: var(--text-primary); margin-bottom: 12px; }
.stats-grid { display: grid; grid-template-columns: 1fr 1fr; gap: 12px; margin-bottom: 16px; }
.stat-box { background: rgba(99,102,241,0.08); border-radius: 10px; padding: 12px; text-align: center; }
.stat-n { font-size: 24px; font-weight: 700; color: var(--primary-light); display: block; }
.stat-label { font-size: 12px; color: var(--text-secondary); }
.info-note { font-size: 12px; color: var(--text-secondary); display: flex; flex-direction: column; gap: 6px; }
.table-toolbar { display: flex; justify-content: space-between; align-items: center; padding: 12px 16px; background: rgba(0,0,0,0.2); border-bottom: 1px solid var(--border-color); flex-shrink: 0; }
.toolbar-title { font-weight: 600; font-size: 14px; }
.table-container { flex: 1; overflow: hidden; }
.price-range { display: flex; align-items: center; gap: 4px; }
.range-sep { color: var(--text-secondary); font-size: 12px; }
:deep(.warning-row) { background-color: rgba(239, 68, 68, 0.1) !important; }
</style>
