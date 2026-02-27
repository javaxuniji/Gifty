import request from '@/utils/request.js'

export const getLedgers = () => request.get('/ledgers')
export const getLedger = (id) => request.get(`/ledgers/${id}`)
export const createLedger = (data) => request.post('/ledgers', data)
export const updateLedger = (id, data) => request.put(`/ledgers/${id}`, data)
export const deleteLedger = (id) => request.delete(`/ledgers/${id}`)
export const getLedgerStats = (id) => request.get(`/ledgers/${id}/stats`)
