import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    {
      path: '/',
      name: 'system-status',
      component: () => import('@/features/system-status/components/SystemStatusPage.vue'),
    },
  ],
})

export default router
