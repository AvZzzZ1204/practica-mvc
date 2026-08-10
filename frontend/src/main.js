import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import App from './App.vue'
import './styles/main.css'

// Definir rutas (opcional, para SPA)
const routes = [
  { path: '/', component: () => import('./components/BookList.vue') },
  { path: '/members', component: () => import('./components/MemberList.vue') },
  { path: '/loans', component: () => import('./components/LoanManager.vue') },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

const app = createApp(App)
app.use(router)
app.mount('#app')