import api from './index'

export const login = (data) => api.post('/auth/login', data)
export const register = (data) => api.post('/auth/register', data)

export const getCases = (page = 1, pageSize = 20, search = '') => api.get('/cases', { params: { page, page_size: pageSize, search } })
export const getCase = (id) => api.get(`/cases/${id}`)
export const createCase = (data) => api.post('/cases', data)
export const importCases = (data) => api.post('/cases/import', data)
export const updateCase = (id, data) => api.put(`/cases/${id}`, data)
export const deleteCase = (id) => api.delete(`/cases/${id}`)

export const getSuites = () => api.get('/suites')
export const getSuite = (id) => api.get(`/suites/${id}`)
export const createSuite = (data) => api.post('/suites', data)
export const updateSuite = (id, data) => api.put(`/suites/${id}`, data)
export const deleteSuite = (id) => api.delete(`/suites/${id}`)
export const addCaseToSuite = (suiteId, caseId, sortOrder = 0) => api.post(`/suites/${suiteId}/cases`, { case_id: caseId, sort_order: sortOrder })
export const removeCaseFromSuite = (suiteId, caseId) => api.delete(`/suites/${suiteId}/cases/${caseId}`)

export const runJob = (params) => api.post('/jobs/run', params)
export const getJob = (id) => api.get(`/jobs/${id}`)
export const getJobs = (page = 1, pageSize = 20) => api.get('/jobs', { params: { page, page_size: pageSize } })

export const getSchedules = () => api.get('/schedules')
export const createSchedule = (data) => api.post('/schedules', data)
export const updateSchedule = (id, data) => api.put(`/schedules/${id}`, data)
export const deleteSchedule = (id) => api.delete(`/schedules/${id}`)

export const getDashboardStats = () => api.get('/dashboard/stats')
