import { get, post, put, del } from '../utils/request'

export const getFoods = (params) => get('/foods/', params)
export const createFood = (data) => post('/foods/', data)
export const deleteCustomFood = (id) => del(`/foods/${id}`)
export const createDietRecord = (data) => post('/diets/', data)
export const updateDietRecord = (id, data) => put(`/diets/${id}`, data)
export const getDietRecords = (params) => get('/diets/', params)
export const deleteDietRecord = (id) => del(`/diets/${id}`)
export const getMealCombos = () => get('/meal-combos/')
export const createMealCombo = (data) => post('/meal-combos/', data)
export const deleteMealCombo = (id) => del(`/meal-combos/${id}`)
export const recognizeFood = (imageBase64) => post('/foods/recognize', { image: imageBase64 })
