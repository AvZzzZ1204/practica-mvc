import { createRouter, createWebHistory } from 'vue-router'
import BookList from '../components/BookList.vue'
import MemberList from '../components/MemberList.vue'
import LoanManager from '../components/LoanManager.vue'

const router = createRouter({
  history: createWebHistory(import.meta.env.BASE_URL),
  routes: [
    { path: '/', name: 'books', component: BookList },
    { path: '/members', name: 'members', component: MemberList },
    { path: '/loans', name: 'loans', component: LoanManager },
  ],
})

export default router