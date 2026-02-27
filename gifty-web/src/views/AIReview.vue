<template>
  <div class="ai-review">
    <div class="page-header">
      <div class="header-left">
        <el-button :icon="ArrowLeft" @click="router.back()" circle text />
        <div>
          <h1 class="page-title">校对单张礼簿</h1>
          <p class="page-sub">请核对 AI 识别的结果，标记红色的为低置信度数据</p>
        </div>
      </div>
      <div class="header-actions">
        <el-button type="primary" :loading="saving" @click="handleConfirm">确认并入库</el-button>
      </div>
    </div>

    <div class="split-pane" v-loading="loading">
      <!-- Left: Image Viewer -->
      <div class="pane pane-left glass-card">
        <div class="image-toolbar">
          <span class="toolbar-title">📸 原图查看</span>
          <div class="toolbar-actions">
            <el-button size="small" :icon="ZoomIn" @click="zoom += 0.2" circle />
            <el-button size="small" :icon="ZoomOut" @click="zoom = Math.max(0.2, zoom - 0.2)" circle />
            <el-button size="small" :icon="RefreshRight" @click="rotation += 90" circle />
            <el-button size="small" icon="FullScreen" @click="resetImage" circle />
          </div>
        </div>
        <div class="image-container" ref="imgContainerRef">
          <img
            v-if="task?.image_url"
            :src="task.image_url"
            class="source-image"
            :style="{ transform: `scale(${zoom}) rotate(${rotation}deg)` }"
            @mousedown="startDrag"
          />
        </div>
      </div>

      <!-- Right: Editable Table -->
      <div class="pane pane-right glass-card">
        <div class="table-toolbar">
          <span class="toolbar-title">📝 识别结果 ({{ items.length }}条)</span>
          <div class="toolbar-actions">
            <el-select v-model="batchCategory" placeholder="批量分类" size="small" style="width: 100px" @change="applyBatchCategory">
              <el-option v-for="c in categories" :key="c" :label="c" :value="c" />
            </el-select>
            <el-button size="small" :icon="Plus" @click="addRow">添加行</el-button>
          </div>
        </div>

        <div class="table-container">
          <el-table :data="items" style="width: 100%" height="100%" :row-class-name="tableRowClassName">
            <el-table-column type="index" width="50" />
            
            <el-table-column label="姓名" min-width="100">
              <template #default="{ row }">
                <el-input v-model="row.guest_name" size="small" placeholder="姓名" />
              </template>
            </el-table-column>

            <el-table-column label="金额(元)" min-width="100">
              <template #default="{ row }">
                <el-input-number v-model="row.amount" :min="0" :controls="false" size="small" style="width: 100%" />
              </template>
            </el-table-column>

            <el-table-column label="分类" width="100">
              <template #default="{ row }">
                <el-select v-model="row.category" size="small" placeholder="分类">
                  <el-option v-for="c in categories" :key="c" :label="c" :value="c" />
                </el-select>
              </template>
            </el-table-column>

            <el-table-column label="置信度" width="80" align="center">
              <template #default="{ row }">
                <span :class="getConfidenceClass(row.confidence)" class="confidence-badge" :title="row.confidence?.toString() || '手动添加'">
                  {{ getConfidenceIcon(row.confidence) }}
                </span>
              </template>
            </el-table-column>

            <el-table-column width="50" fixed="right">
              <template #default="{ $index }">
                <el-button text :icon="Delete" style="color:#ef4444; padding: 4px;" @click="removeRow($index)" />
              </template>
            </el-table-column>
          </el-table>
        </div>

        <div class="legend">
          <span>🟢 &gt;0.8 (确信)</span>
          <span>🟡 0.6-0.8 (疑似)</span>
          <span>🔴 &lt;0.6 (需核对)</span>
          <span style="flex:1; text-align:right">自动标红低置信度行</span>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { ArrowLeft, ZoomIn, ZoomOut, RefreshRight, Plus, Delete } from '@element-plus/icons-vue'
import { getTask, confirmTask } from '@/api/ai.js'

const route = useRoute()
const router = useRouter()
const taskId = route.params.taskId

const loading = ref(false)
const saving = ref(false)
const task = ref(null)
const items = ref([])
const categories = ['亲戚', '朋友', '同事', '同学', '邻居', '其他']
const batchCategory = ref('')

// Image controls
const zoom = ref(1)
const rotation = ref(0)
const imgContainerRef = ref()
let isDraggingImg = false
let startX = 0, startY = 0
let translateX = 0, translateY = 0

async function fetchTask() {
  loading.value = true
  try {
    const data = await getTask(taskId)
    task.value = data
    if (data.parsed_result) {
      try {
        const parsed = JSON.parse(data.parsed_result)
        items.value = (parsed.items || []).map(i => ({
          guest_name: i.name || '',
          amount: i.amount || 0,
          confidence: i.confidence !== undefined ? i.confidence : 1.0,
          category: '亲戚' // default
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
  items.value.push({ guest_name: '', amount: 0, confidence: 1.0, category: '亲戚' })
}

function removeRow(idx) {
  items.value.splice(idx, 1)
}

function applyBatchCategory(val) {
  if (!val) return
  items.value.forEach(item => item.category = val)
  batchCategory.value = ''
}

// Visual confidence map
function getConfidenceClass(score) {
  if (score === undefined || score >= 0.8) return 'confidence-high'
  if (score >= 0.6) return 'confidence-mid'
  return 'confidence-low'
}
function getConfidenceIcon(score) {
  if (score === undefined || score >= 0.8) return '🟢'
  if (score >= 0.6) return '🟡'
  return '🔴'
}
function tableRowClassName({ row }) {
  if (row.confidence !== undefined && row.confidence < 0.6) {
    return 'warning-row' // We style this in deeply nested CSS
  }
  return ''
}

// Image dragging
function startDrag(e) {
  e.preventDefault()
  isDraggingImg = true
  startX = e.clientX - translateX
  startY = e.clientY - translateY
  document.addEventListener('mousemove', onDrag)
  document.addEventListener('mouseup', stopDrag)
}
function onDrag(e) {
  if (!isDraggingImg) return
  translateX = e.clientX - startX
  translateY = e.clientY - startY
  const img = imgContainerRef.value.querySelector('img')
  if (img) img.style.transform = `translate(${translateX}px, ${translateY}px) scale(${zoom.value}) rotate(${rotation.value}deg)`
}
function stopDrag() {
  isDraggingImg = false
  document.removeEventListener('mousemove', onDrag)
  document.removeEventListener('mouseup', stopDrag)
}
function resetImage() {
  zoom.value = 1
  rotation.value = 0
  translateX = 0
  translateY = 0
  const img = imgContainerRef.value.querySelector('img')
  if (img) img.style.transform = `scale(1) rotate(0deg)`
}

// Confirm
async function handleConfirm() {
  if (items.value.length === 0) {
    ElMessage.warning('没有可入库的数据')
    return
  }
  
  // validation
  for (let i=0; i<items.value.length; i++) {
    const item = items.value[i]
    if (!item.guest_name || item.amount <= 0) {
      ElMessage.error(`第 ${i+1} 行姓名为空或金额无效`)
      return
    }
  }

  saving.value = true
  try {
    await confirmTask(taskId, items.value)
    ElMessage.success('核对并入库成功！')
    router.replace(`/ledgers/${task.value.ledger_id}`)
  } finally {
    saving.value = false
  }
}

onMounted(fetchTask)
</script>

<style scoped>
.ai-review { height: 100%; display: flex; flex-direction: column; }
.page-header { display: flex; justify-content: space-between; align-items: center; margin-bottom: 16px; flex-shrink: 0; }
.header-left { display: flex; align-items: center; gap: 12px; }
.page-title { font-size: 20px; font-weight: 700; color: var(--text-primary); }
.page-sub { font-size: 13px; color: var(--text-secondary); margin-top: 2px; }

.split-pane {
  flex: 1;
  display: flex;
  gap: 16px;
  min-height: 0; /* Important for flex child scrolling */
  overflow: hidden;
}

.pane {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  border-radius: 12px;
}

.pane-left {
  flex: 1.2; /* Image takes slightly more space */
}

/* Toolbars */
.image-toolbar, .table-toolbar {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 12px 16px;
  background: rgba(0,0,0,0.2);
  border-bottom: 1px solid var(--border-color);
  flex-shrink: 0;
}
.toolbar-title { font-weight: 600; font-size: 14px; }
.toolbar-actions { display: flex; gap: 8px; }

/* Image Viewer */
.image-container {
  flex: 1;
  overflow: hidden;
  position: relative;
  background: #000;
  display: flex;
  align-items: center;
  justify-content: center;
}
.source-image {
  max-width: 100%;
  max-height: 100%;
  object-fit: contain;
  cursor: grab;
  transition: transform 0.1s ease-out; /* smooth zoom/rotate */
}
.source-image:active { cursor: grabbing; transition: none; }

/* Table */
.table-container {
  flex: 1;
  overflow: hidden; /* Let el-table handle internal scroll */
}
.confidence-badge { font-size: 14px; cursor: help; }

/* Deep styling for low confidence row */
:deep(.warning-row) {
  background-color: rgba(239, 68, 68, 0.1) !important;
}
:deep(.warning-row:hover > td) {
  background-color: rgba(239, 68, 68, 0.15) !important;
}

/* Legend */
.legend {
  display: flex;
  gap: 16px;
  padding: 12px 16px;
  background: var(--bg-card2);
  border-top: 1px solid var(--border-color);
  font-size: 12px;
  color: var(--text-secondary);
  flex-shrink: 0;
}
</style>
