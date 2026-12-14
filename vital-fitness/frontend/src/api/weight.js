import { get, post, del } from '../utils/request'

export const createWeight = (data) => post('/weights/', data)
export const getWeights = (params) => get('/weights/', params)
export const deleteWeight = (id) => del(`/weights/${id}`)
