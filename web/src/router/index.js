import { createRouter, createWebHistory } from 'vue-router'
import { useAuthStore } from '../stores/auth'

const routes = [
  { path: '/login', name: 'Login', component: () => import('../views/Login.vue') },
  {
    path: '/', component: () => import('../views/Layout.vue'), meta: { requiresAuth: true },
    children: [
      { path: '', name: 'Dashboard', component: () => import('../views/Dashboard.vue') },
      { path: 'profile', name: 'Profile', component: () => import('../views/Profile.vue') },
      { path: 'cases', name: 'CaseList', component: () => import('../views/cases/CaseList.vue') },
      { path: 'cases/:id', name: 'CaseDetail', component: () => import('../views/cases/CaseDetail.vue') },
      { path: 'suites', name: 'SuiteList', component: () => import('../views/suites/SuiteList.vue') },
      { path: 'suites/:id', name: 'SuiteDetail', component: () => import('../views/suites/SuiteDetail.vue') },
      { path: 'jobs', name: 'JobList', component: () => import('../views/jobs/JobList.vue') },
      { path: 'jobs/:id', name: 'JobDetail', component: () => import('../views/jobs/JobDetail.vue') },
      { path: 'schedules', name: 'ScheduleList', component: () => import('../views/schedules/ScheduleList.vue') },
    ],
  },
]

const router = createRouter({ history: createWebHistory(), routes })

router.beforeEach((to, from, next) => {
  const auth = useAuthStore()
  if (to.meta.requiresAuth && !auth.isLoggedIn) next('/login')
  else if (to.path === '/login' && auth.isLoggedIn) next('/')
  else next()
})

export default router
