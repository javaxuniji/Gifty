import { createRouter, createWebHistory } from 'vue-router'
import { useUserStore } from '@/stores/user.js'

const routes = [
    {
        path: '/login',
        name: 'Login',
        component: () => import('@/views/Login.vue'),
        meta: { guest: true },
    },
    {
        path: '/',
        component: () => import('@/views/Layout.vue'),
        meta: { requiresAuth: true },
        children: [
            {
                path: '',
                redirect: '/dashboard',
            },
            {
                path: 'dashboard',
                name: 'Dashboard',
                component: () => import('@/views/Dashboard.vue'),
            },
            {
                path: 'ledgers',
                name: 'LedgerList',
                component: () => import('@/views/LedgerList.vue'),
            },
            {
                path: 'ledgers/:id',
                name: 'LedgerDetail',
                component: () => import('@/views/LedgerDetail.vue'),
            },
            {
                path: 'ledgers/:id/ai-upload',
                name: 'AIUpload',
                component: () => import('@/views/AIUpload.vue'),
            },
            {
                path: 'ai/tasks/:taskId/review',
                name: 'AIReview',
                component: () => import('@/views/AIReview.vue'),
            },
            {
                path: 'ledgers/:id/gift-upload',
                name: 'GiftUpload',
                component: () => import('@/views/GiftUpload.vue'),
            },
            {
                path: 'ai/gift-tasks/:taskId/review',
                name: 'GiftReview',
                component: () => import('@/views/GiftReview.vue'),
            },
        ],
    },
    {
        path: '/:pathMatch(.*)*',
        redirect: '/dashboard',
    },
]

const router = createRouter({
    history: createWebHistory(),
    routes,
})

// Navigation guard
router.beforeEach((to) => {
    const token = localStorage.getItem('gifty_token')
    if (to.meta.requiresAuth && !token) {
        return { name: 'Login' }
    }
    if (to.meta.guest && token) {
        return { name: 'Dashboard' }
    }
})

export default router
