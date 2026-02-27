import axios from 'axios'
import { ElMessage } from 'element-plus'
import { useUserStore } from '@/stores/user.js'

const request = axios.create({
    baseURL: '/api/v1',
    timeout: 30000,
})

// Request interceptor — inject JWT token
request.interceptors.request.use(
    (config) => {
        // Get token from localStorage directly to avoid circular dependency
        const token = localStorage.getItem('gifty_token')
        if (token) {
            config.headers['Authorization'] = `Bearer ${token}`
        }
        return config
    },
    (error) => Promise.reject(error)
)

// Response interceptor — handle errors globally
request.interceptors.response.use(
    (response) => {
        // Blob responses (e.g. Excel download) are passed through directly
        if (response.config.responseType === 'blob') {
            return response.data
        }
        const data = response.data
        if (data.code !== 0) {
            ElMessage.error(data.message || '操作失败')
            return Promise.reject(new Error(data.message))
        }
        return data.data
    },
    (error) => {
        if (error.response) {
            const status = error.response.status
            if (status === 401) {
                ElMessage.error('登录已过期，请重新登录')
                localStorage.removeItem('gifty_token')
                window.location.href = '/login'
            } else if (status === 403) {
                ElMessage.error('权限不足')
            } else if (status === 404) {
                ElMessage.error('资源不存在')
            } else {
                ElMessage.error(error.response.data?.message || '服务器错误')
            }
        } else {
            ElMessage.error('网络连接异常')
        }
        return Promise.reject(error)
    }
)

export default request
