<template>
  <div class="layout">
    <!-- Sidebar -->
    <aside class="sidebar" :class="{ collapsed: sidebarCollapsed }">
      <div class="sidebar-logo">
        <span class="logo-icon">🎁</span>
        <span class="logo-text" v-show="!sidebarCollapsed">礼数 Gifty</span>
      </div>

      <nav class="sidebar-nav">
        <router-link to="/dashboard" class="nav-item" active-class="active">
          <el-icon><DataAnalysis /></el-icon>
          <span v-show="!sidebarCollapsed">仪表盘</span>
        </router-link>
        <router-link to="/ledgers" class="nav-item" active-class="active">
          <el-icon><Notebook /></el-icon>
          <span v-show="!sidebarCollapsed">账本管理</span>
        </router-link>
      </nav>

      <div class="sidebar-footer">
        <button class="nav-item logout-btn" @click="handleLogout">
          <el-icon><SwitchButton /></el-icon>
          <span v-show="!sidebarCollapsed">退出登录</span>
        </button>
        <button class="collapse-btn" @click="sidebarCollapsed = !sidebarCollapsed">
          <el-icon><component :is="sidebarCollapsed ? 'ArrowRight' : 'ArrowLeft'" /></el-icon>
        </button>
      </div>
    </aside>

    <!-- Main content -->
    <main class="main-content">
      <header class="topbar">
        <div class="topbar-breadcrumb">
          <el-breadcrumb separator="/">
            <el-breadcrumb-item :to="{ path: '/dashboard' }">首页</el-breadcrumb-item>
            <el-breadcrumb-item v-if="route.name !== 'Dashboard'">{{ pageTitle }}</el-breadcrumb-item>
          </el-breadcrumb>
        </div>
        <div class="topbar-user">
          <el-avatar :size="32" style="background: var(--primary)">
            {{ userStore.userInfo?.nickname?.charAt(0) || 'U' }}
          </el-avatar>
          <span class="username">{{ userStore.userInfo?.nickname || userStore.userInfo?.username }}</span>
        </div>
      </header>

      <div class="page-content">
        <router-view v-slot="{ Component }">
          <transition name="fade" mode="out-in">
            <component :is="Component" />
          </transition>
        </router-view>
      </div>
    </main>
  </div>
</template>

<script setup>
import { ref, computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessageBox } from 'element-plus'
import { useUserStore } from '@/stores/user.js'

const route = useRoute()
const router = useRouter()
const userStore = useUserStore()

const sidebarCollapsed = ref(false)

const pageTitle = computed(() => {
  const map = {
    Dashboard: '仪表盘',
    LedgerList: '账本管理',
    LedgerDetail: '账本详情',
    AIUpload: 'AI 智能录入',
    AIReview: 'AI 校对',
  }
  return map[route.name] || ''
})

async function handleLogout() {
  await ElMessageBox.confirm('确定要退出登录吗？', '提示', {
    type: 'warning',
    confirmButtonText: '退出',
    cancelButtonText: '取消',
  })
  userStore.logout()
  router.push('/login')
}
</script>

<style scoped>
.layout {
  display: flex;
  height: 100vh;
  overflow: hidden;
}

.sidebar {
  width: 220px;
  background: var(--bg-card);
  border-right: 1px solid var(--border-color);
  display: flex;
  flex-direction: column;
  transition: width 0.25s ease;
  flex-shrink: 0;
}

.sidebar.collapsed {
  width: 60px;
}

.sidebar-logo {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 20px 16px;
  border-bottom: 1px solid var(--border-color);
  font-weight: 700;
  font-size: 18px;
  color: var(--primary-light);
  overflow: hidden;
  white-space: nowrap;
}

.logo-icon { font-size: 24px; flex-shrink: 0; }

.sidebar-nav {
  flex: 1;
  padding: 12px 0;
  overflow: hidden;
}

.nav-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 11px 18px;
  color: var(--text-secondary);
  text-decoration: none;
  font-size: 14px;
  border-radius: 0;
  transition: all 0.2s;
  cursor: pointer;
  border: none;
  background: none;
  width: 100%;
  white-space: nowrap;
  overflow: hidden;
}

.nav-item:hover {
  color: var(--text-primary);
  background: rgba(99, 102, 241, 0.08);
}

.nav-item.active {
  color: var(--primary-light);
  background: rgba(99, 102, 241, 0.15);
  border-right: 3px solid var(--primary);
}

.sidebar-footer {
  padding: 12px 0;
  border-top: 1px solid var(--border-color);
}

.logout-btn {
  color: #ef4444 !important;
}
.logout-btn:hover {
  background: rgba(239, 68, 68, 0.08) !important;
}

.collapse-btn {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 100%;
  padding: 8px;
  color: var(--text-secondary);
  background: none;
  border: none;
  cursor: pointer;
}
.collapse-btn:hover { color: var(--text-primary); }

.main-content {
  flex: 1;
  display: flex;
  flex-direction: column;
  overflow: hidden;
  background: var(--bg-dark);
}

.topbar {
  height: 56px;
  border-bottom: 1px solid var(--border-color);
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 24px;
  flex-shrink: 0;
  background: var(--bg-card);
}

.topbar-user {
  display: flex;
  align-items: center;
  gap: 10px;
  color: var(--text-secondary);
  font-size: 14px;
}

:deep(.el-breadcrumb__inner) {
  color: var(--text-secondary) !important;
  font-size: 14px;
}
:deep(.el-breadcrumb__inner a) {
  color: var(--text-secondary) !important;
}

.page-content {
  flex: 1;
  overflow-y: auto;
  padding: 24px;
}
</style>
