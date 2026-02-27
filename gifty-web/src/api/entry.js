import request from '@/utils/request.js'

export const getEntries = (ledgerId, params) =>
    request.get(`/ledgers/${ledgerId}/entries`, { params })

export const createEntry = (ledgerId, data) =>
    request.post(`/ledgers/${ledgerId}/entries`, data)

export const updateEntry = (id, data) => request.put(`/entries/${id}`, data)

export const deleteEntry = (id) => request.delete(`/entries/${id}`)

export const exportExcel = (ledgerId) =>
    request({
        url: `/ledgers/${ledgerId}/export/xlsx`,
        method: 'get',
        responseType: 'blob',
        // Override responseType — bypass the JSON interceptor
        transformResponse: [(data) => data],
    })
