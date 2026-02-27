<template>
  <div class="gift-upload">
    <div class="page-header">
      <div class="header-left">
        <el-button :icon="ArrowLeft" @click="router.back()" circle text />
        <div>
          <h1 class="page-title">🎁 AI 礼品识别录入</h1>
          <p class="page-sub">上传礼品照片，AI 自动识别物品、估价并给出还礼建议</p>
        </div>
      </div>
    </div>

    <!-- Upload Zone -->
    <div class="upload-section glass-card">
      <div
        class="drop-zone"
        :class="{ dragging: isDragging }"
        @dragover.prevent="isDragging = true"
        @dragleave="isDragging = false"
        @drop.prevent="handleDrop"
        @click="fileInputRef.click()"
      >
        <div class="drop-icon">🎀</div>
        <p class="drop-title">拖拽礼品照片到此处，或点击选择</p>
        <p class="drop-hint">支持 JPG / PNG · 自动压缩至 2048px · 尽量包含礼品全貌</p>
        <input ref="fileInputRef" type="file" accept="image/jpeg,image/png" multiple hidden @change="handleFileSelect" />
      </div>

      <div v-if="selectedFiles.length" class="preview-list">
        <div v-for="(item, idx) in selectedFiles" :key="idx" class="preview-item">
          <img :src="item.preview" class="preview-img" />
          <div class="preview-info">
            <span class="preview-name">{{ item.file.name }}</span>
            <span class="preview-size">{{ formatSize(item.file.size) }}</span>
          </div>
          <el-button :icon="Close" text circle @click="removeFile(idx)" />
        </div>
      </div>

      <div class="upload-actions" v-if="selectedFiles.length">
        <el-button type="primary" size="large" :loading="uploading" @click="startUpload" :icon="Upload">
          开始识别 ({{ selectedFiles.length }} 张)
        </el-button>
      </div>
    </div>

    <!-- Task List -->
    <div v-if="tasks.length" class="task-section">
      <h2 class="section-title">任务列表</h2>
      <div class="task-list glass-card">
        <div v-for="task in tasks" :key="task.id" class="task-item">
          <div class="task-thumb">
            <div class="thumb-placeholder">🎁</div>
          </div>
          <div class="task-info">
            <span class="task-time">{{ new Date(task.created_at).toLocaleString('zh-CN') }}</span>
            <div class="task-meta">
              <span :class="statusClass(task.status)" class="task-status">{{ statusLabel(task.status) }}</span>
            </div>
          </div>
          <div class="task-action">
            <el-button v-if="task.status === 'completed'" type="primary" size="small" @click="router.push(`/ai/gift-tasks/${task.id}/review`)">去校对 →</el-button>
            <el-button v-if="task.status === 'failed'" size="small" @click="retryTask(task)">重试</el-button>
            <el-tag v-if="task.status === 'pending' || task.status === 'processing'" type="warning" size="small">识别中…</el-tag>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, computed, onMounted, onUnmounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { ArrowLeft, Close, Upload } from '@element-plus/icons-vue'
import { uploadGiftImage, listGifts } from '@/api/gift.js'
import { compressImage, fileToBase64 } from '@/utils/imageCompress.js'

const route = useRoute()
const router = useRouter()
const ledgerId = computed(() => Number(route.params.id))

const fileInputRef = ref()
const isDragging = ref(false)
const uploading = ref(false)
const selectedFiles = ref([])
const tasks = ref([])
let pollTimer = null

const formatSize = (b) => b < 1024*1024 ? (b/1024).toFixed(0)+'KB' : (b/1024/1024).toFixed(1)+'MB'
const statusLabel = (s) => ({ pending:'⏳ 等待中', processing:'🔄 识别中', completed:'✅ 识别完成', failed:'❌ 识别失败' }[s] || s)
const statusClass = (s) => ({ pending:'status-pending', processing:'status-processing', completed:'status-completed', failed:'status-failed' }[s])

function handleFileSelect(e) { addFiles(Array.from(e.target.files)) }
function handleDrop(e) {
  isDragging.value = false
  addFiles(Array.from(e.dataTransfer.files).filter(f => f.type.startsWith('image/')))
}
function addFiles(files) {
  for (const file of files) {
    if (file.size > 10 * 1024 * 1024) { ElMessage.warning(`${file.name} 超过10MB，已跳过`); continue }
    selectedFiles.value.push({ file, preview: URL.createObjectURL(file) })
  }
}
function removeFile(idx) {
  URL.revokeObjectURL(selectedFiles.value[idx].preview)
  selectedFiles.value.splice(idx, 1)
}

async function startUpload() {
  uploading.value = true
  try {
    for (const item of selectedFiles.value) {
      const compressed = await compressImage(item.file, 2048)
      const base64 = await fileToBase64(compressed)
      const imageUrl = `data:image/jpeg;base64,${base64}`
      const task = await uploadGiftImage(ledgerId.value, imageUrl)
      tasks.value.unshift(task)
    }
    ElMessage.success('已提交礼品识别任务，正在处理中…')
    selectedFiles.value = []
    startPolling()
  } finally {
    uploading.value = false
  }
}

function startPolling() {
  if (pollTimer) return
  pollTimer = setInterval(async () => {
    // Re-fetch tasks - using gift task endpoint
    const allDone = tasks.value.every(t => t.status === 'completed' || t.status === 'failed')
    if (allDone) { stopPolling(); return }
    // Poll each incomplete task for status update
    for (let i = 0; i < tasks.value.length; i++) {
      const t = tasks.value[i]
      if (t.status === 'pending' || t.status === 'processing') {
        try {
          const { default: request } = await import('@/utils/request.js')
          const updated = await request.get(`/ai/gift-tasks/${t.id}`)
          tasks.value[i] = updated
        } catch (_) {}
      }
    }
  }, 3000)
}
function stopPolling() { clearInterval(pollTimer); pollTimer = null }

async function retryTask(task) {
  const newTask = await uploadGiftImage(ledgerId.value, task.image_url)
  const idx = tasks.value.findIndex(t => t.id === task.id)
  if (idx !== -1) tasks.value.splice(idx, 1, newTask)
  startPolling()
}

onMounted(() => { if (tasks.value.some(t => t.status === 'pending' || t.status === 'processing')) startPolling() })
onUnmounted(stopPolling)
</script>

<style scoped>
.gift-upload { max-width: 800px; }
.page-header { display: flex; align-items: center; margin-bottom: 20px; }
.header-left { display: flex; align-items: center; gap: 12px; }
.page-title { font-size: 22px; font-weight: 700; color: var(--text-primary); }
.page-sub { font-size: 13px; color: var(--text-secondary); margin-top: 2px; }
.upload-section { padding: 24px; margin-bottom: 24px; }
.drop-zone {
  border: 2px dashed var(--border-color); border-radius: 12px; padding: 48px 24px;
  text-align: center; cursor: pointer; transition: all 0.2s; background: rgba(99,102,241,0.03);
}
.drop-zone:hover, .drop-zone.dragging { border-color: var(--primary); background: rgba(99,102,241,0.08); }
.drop-icon { font-size: 48px; margin-bottom: 12px; }
.drop-title { font-size: 16px; color: var(--text-primary); font-weight: 500; }
.drop-hint { font-size: 13px; color: var(--text-secondary); margin-top: 4px; }
.preview-list { display: flex; flex-direction: column; gap: 8px; margin-top: 16px; }
.preview-item {
  display: flex; align-items: center; gap: 12px; padding: 10px 12px;
  background: rgba(255,255,255,0.03); border-radius: 10px; border: 1px solid var(--border-color);
}
.preview-img { width: 52px; height: 52px; object-fit: cover; border-radius: 8px; }
.preview-info { flex: 1; }
.preview-name { font-size: 13px; color: var(--text-primary); display: block; }
.preview-size { font-size: 12px; color: var(--text-secondary); }
.upload-actions { margin-top: 16px; display: flex; justify-content: center; }
.section-title { font-size: 16px; font-weight: 600; margin-bottom: 12px; color: var(--text-primary); }
.task-list { padding: 0; overflow: hidden; }
.task-item { display: flex; align-items: center; gap: 14px; padding: 14px 16px; border-bottom: 1px solid var(--border-color); }
.task-item:last-child { border-bottom: none; }
.thumb-placeholder { width: 48px; height: 48px; background: rgba(99,102,241,0.1); border-radius: 8px; display: flex; align-items: center; justify-content: center; font-size: 22px; }
.task-info { flex: 1; }
.task-time { font-size: 13px; color: var(--text-primary); display: block; }
.task-meta { margin-top: 4px; }
.task-status { font-size: 12px; }
.status-completed { color: var(--success); }
.status-failed { color: var(--danger); }
.status-pending, .status-processing { color: var(--warning); }
</style>
