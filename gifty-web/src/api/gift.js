import request from '@/utils/request.js'

export const uploadGiftImage = (ledgerId, imageUrl) =>
    request.post(`/ledgers/${ledgerId}/gifts/ai/upload`, { image_url: imageUrl })

export const getGiftTask = (taskId) => request.get(`/ai/gift-tasks/${taskId}`)

export const confirmGiftTask = (taskId, items) =>
    request.post(`/ai/gift-tasks/${taskId}/confirm`, { items })

export const listGifts = (ledgerId) => request.get(`/ledgers/${ledgerId}/gifts`)

export const deleteGift = (id) => request.delete(`/gifts/${id}`)

export const getCommonAmounts = (ledgerId) =>
    request.get(`/ledgers/${ledgerId}/entries/common-amounts`)
