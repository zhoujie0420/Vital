import { get, post, put, del } from '../utils/request'

export const createWeight = (data) => post('/weights/', data)
export const getWeights = (params) => get('/weights/', params)
export const updateWeight = (id, data) => put(`/weights/${id}`, data)
export const deleteWeight = (id) => del(`/weights/${id}`)
