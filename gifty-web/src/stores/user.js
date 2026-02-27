import { defineStore } from 'pinia'
import { ref, computed } from 'vue'
import request from '@/utils/request.js'

export const useUserStore = defineStore('user', () => {
    const token = ref(localStorage.getItem('gifty_token') || '')
    const userInfo = ref(JSON.parse(localStorage.getItem('gifty_user') || 'null'))

    const isLoggedIn = computed(() => !!token.value)

    async function login(username, password) {
        const data = await request.post('/auth/login', { username, password })
        token.value = data.token
        userInfo.value = data.user
        localStorage.setItem('gifty_token', data.token)
        localStorage.setItem('gifty_user', JSON.stringify(data.user))
    }

    async function register(form) {
        const data = await request.post('/auth/register', form)
        token.value = data.token
        userInfo.value = data.user
        localStorage.setItem('gifty_token', data.token)
        localStorage.setItem('gifty_user', JSON.stringify(data.user))
    }

    function logout() {
        token.value = ''
        userInfo.value = null
        localStorage.removeItem('gifty_token')
        localStorage.removeItem('gifty_user')
    }

    return { token, userInfo, isLoggedIn, login, register, logout }
})
