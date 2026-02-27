import request from '@/utils/request.js'

export const uploadImage = (ledgerId, imageUrl) =>
    request.post(`/ledgers/${ledgerId}/ai/upload`, { image_url: imageUrl })

export const getTask = (taskId) => request.get(`/ai/tasks/${taskId}`)

export const listTasks = (ledgerId) => request.get(`/ledgers/${ledgerId}/ai/tasks`)

export const confirmTask = (taskId, items) =>
    request.post(`/ai/tasks/${taskId}/confirm`, { items })
