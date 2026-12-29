import { createRouter, createWebHistory } from 'vue-router'

import LoginPage from '../views/LoginPage.vue'
import AppPage from '../views/AppPage.vue'

const router = createRouter({
history: createWebHistory(),
routes: [
{
path: '/',
component: LoginPage
},
{
path: '/account',
component: AppPage
}
]
})

export default router