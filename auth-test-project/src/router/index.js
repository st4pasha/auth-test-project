import { createRouter, createWebHistory } from 'vue-router'

const router = createRouter({
history: createWebHistory(),
routes: [
{
path: '/account',
component: () => import('../views/AppPage.vue')
},
],
})

export default router