import { createRouter, createWebHistory } from 'vue-router'

import { getToken } from '@/features/auth/session'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'dashboard',
      component: () => import('@/features/dashboard/DashboardHome.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/login',
      name: 'login',
      component: () => import('@/features/auth/components/LoginPage.vue'),
      meta: { requiresAuth: false, hideChrome: true },
    },
    {
      path: '/system-status',
      name: 'system-status',
      component: () => import('@/features/system-status/components/SystemStatusPage.vue'),
    },
    {
      path: '/bug-report',
      name: 'bug-report',
      component: () => import('@/features/bug-report/components/BugReportPage.vue'),
    },
    {
      path: '/parameter-perhitungan',
      name: 'parameter-perhitungan',
      component: () => import('@/features/payroll/SetupParameterPerhitungan.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/payroll/mapping-gaji',
      name: 'payroll-mapping-gaji',
      component: () => import('@/features/payroll/MappingGaji.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/payroll/ekstraksi-data',
      name: 'payroll-ekstraksi-data',
      component: () => import('@/features/payroll/EkstraksiDataBulanan.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/payroll/validasi-approval',
      name: 'payroll-validasi-approval',
      component: () => import('@/features/payroll/ValidasiApproval.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/payroll/parameter-berbasis-ekstraksi',
      name: 'payroll-parameter-berbasis-ekstraksi',
      component: () => import('@/features/payroll/ParameterBasisEkstraksi.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/payroll/payslip-pegawai',
      name: 'payroll-payslip-pegawai',
      component: () => import('@/features/payroll/PayslipPegawai.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/payroll/pembayaran-payroll',
      name: 'payroll-pembayaran-payroll',
      component: () => import('@/features/payroll/PembayaranPayroll.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/payroll/log-trigger-payroll',
      name: 'payroll-log-trigger-payroll',
      component: () => import('@/features/payroll/LogTriggerPayroll.vue'),
      meta: { requiresAuth: true },
    },
    {
      path: '/payroll/penutupan-akhir-tahun',
      name: 'payroll-penutupan-akhir-tahun',
      component: () => import('@/features/payroll/PenutupanAkhirTahun.vue'),
      meta: { requiresAuth: true },
    },
  ],
})

router.beforeEach((to) => {
  const isLoggedIn = Boolean(getToken())

  if (to.meta.requiresAuth && !isLoggedIn) {
    return { name: 'login', query: { redirect: to.fullPath } }
  }
  if (to.name === 'login' && isLoggedIn) {
    return { name: 'dashboard' }
  }
  return true
})

export default router
