import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'system-status',
      component: () => import('@/features/system-status/components/SystemStatusPage.vue'),
    },
    {
      // Registered even while the flag is off: the page itself says the feature
      // is unavailable, so a bookmarked URL does not fall into a blank page.
      path: '/bug-report',
      name: 'bug-report',
      component: () => import('@/features/bug-report/components/BugReportPage.vue'),
    },
  ],
})

export default router
