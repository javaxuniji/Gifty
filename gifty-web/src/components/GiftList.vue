<template>
  <div class="gift-list">
    <div class="list-toolbar">
      <div class="toolbar-left">
        <span class="count-badge" v-if="gifts.length">{{ gifts.length }} 件礼品</span>
        <span v-else class="count-badge empty">暂无礼品记录</span>
      </div>
      <div class="toolbar-right">
        <el-button type="primary" :icon="Camera" @click="router.push(`/ledgers/${ledgerId}/gift-upload`)">
          AI 识别礼品
        </el-button>
      </div>
    </div>

    <div v-loading="loading">
      <!-- Empty state -->
      <div v-if="!loading && gifts.length === 0" class="empty-state">
        <div class="empty-icon">🎁</div>
        <p class="empty-title">还没有礼品记录</p>
        <p class="empty-hint">点击「AI 识别礼品」上传照片，自动识别礼物详情和还礼建议</p>
        <el-button type="primary" @click="router.push(`/ledgers/${ledgerId}/gift-upload`)">开始识别</el-button>
      </div>

      <!-- Gift cards grid -->
      <div v-else class="gift-grid">
        <div v-for="gift in gifts" :key="gift.id" class="gift-card glass-card">
          <div class="card-header">
            <div class="gift-icon">🎀</div>
            <div class="gift-meta">
              <div class="gift-name">{{ gift.gift_name }}</div>
              <div class="gift-giver" v-if="gift.giver_name">来自: {{ gift.giver_name }}</div>
            </div>
            <el-button
              text :icon="Delete" size="small"
              style="color:#ef4444; margin-left:auto"
              @click="handleDelete(gift.id)"
            />
          </div>

          <div class="card-body">
            <div class="info-row">
              <span class="label">数量</span>
              <span class="value">{{ gift.quantity }}</span>
            </div>
            <div class="info-row">
              <span class="label">估值区间</span>
              <span class="value price">{{ priceRange(gift) }}</span>
            </div>
            <div class="confidence-bar">
              <div
                class="bar-fill"
                :style="{ width: (gift.confidence * 100) + '%' }"
                :class="confidenceClass(gift.confidence)"
              />
            </div>
          </div>

          <div class="card-footer" v-if="gift.return_suggestion">
            <div class="suggestion-label">💡 还礼建议</div>
            <div class="suggestion-text">{{ gift.return_suggestion }}</div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { Camera, Delete } from '@element-plus/icons-vue'
import { listGifts, deleteGift } from '@/api/gift.js'

const props = defineProps({ ledgerId: { type: Number, required: true } })
const router = useRouter()

const loading = ref(false)
const gifts = ref([])

function priceRange(g) {
  if (!g.value_min && !g.value_max) return '价格未知'
  if (g.value_min === g.value_max) return `¥${g.value_min.toFixed(0)}`
  return `¥${g.value_min.toFixed(0)} ~ ¥${g.value_max.toFixed(0)}`
}

function confidenceClass(c) {
  if (c >= 0.8) return 'bar-high'
  if (c >= 0.6) return 'bar-mid'
  return 'bar-low'
}

async function fetchGifts() {
  loading.value = true
  try {
    const result = await listGifts(props.ledgerId)
    gifts.value = Array.isArray(result) ? result : []
  } finally {
    loading.value = false
  }
}

async function handleDelete(id) {
  try {
    await ElMessageBox.confirm('确认删除该礼品记录？', '提示', { type: 'warning' })
    await deleteGift(id)
    ElMessage.success('已删除')
    gifts.value = gifts.value.filter(g => g.id !== id)
  } catch (_) {}
}

onMounted(fetchGifts)
</script>

<style scoped>
.gift-list { min-height: 200px; }
.list-toolbar { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; }
.count-badge { font-size: 14px; color: var(--text-secondary); }
.count-badge.empty { color: var(--text-secondary); opacity: 0.7; }
.empty-state { text-align: center; padding: 60px 20px; }
.empty-icon { font-size: 56px; margin-bottom: 12px; }
.empty-title { font-size: 18px; font-weight: 600; color: var(--text-primary); margin-bottom: 6px; }
.empty-hint { font-size: 13px; color: var(--text-secondary); margin-bottom: 20px; }
.gift-grid { display: grid; grid-template-columns: repeat(auto-fill, minmax(280px, 1fr)); gap: 16px; }
.gift-card { padding: 16px; border-radius: 12px; display: flex; flex-direction: column; gap: 12px; }
.card-header { display: flex; align-items: center; gap: 10px; }
.gift-icon { font-size: 28px; }
.gift-name { font-size: 15px; font-weight: 600; color: var(--text-primary); }
.gift-giver { font-size: 12px; color: var(--text-secondary); margin-top: 2px; }
.card-body { display: flex; flex-direction: column; gap: 6px; }
.info-row { display: flex; justify-content: space-between; font-size: 13px; }
.label { color: var(--text-secondary); }
.value { color: var(--text-primary); font-weight: 500; }
.value.price { color: var(--primary-light); font-weight: 600; }
.confidence-bar { height: 4px; background: rgba(255,255,255,0.08); border-radius: 2px; overflow: hidden; margin-top: 4px; }
.bar-fill { height: 100%; border-radius: 2px; transition: width 0.5s ease; }
.bar-high { background: var(--success); }
.bar-mid { background: var(--warning); }
.bar-low { background: var(--danger); }
.card-footer { background: rgba(99,102,241,0.06); border-radius: 8px; padding: 10px 12px; }
.suggestion-label { font-size: 12px; color: var(--text-secondary); margin-bottom: 4px; }
.suggestion-text { font-size: 13px; color: var(--text-primary); line-height: 1.5; }
</style>
