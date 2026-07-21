import { createRouter, createWebHistory } from 'vue-router'
import PropagationView from '../views/PropagationView.vue'
import RecordsView from '../views/RecordsView.vue'

const routes = [
  { path: '/', redirect: '/propagation' },
  { path: '/propagation', name: 'propagation', component: PropagationView },
  { path: '/records', name: 'records', component: RecordsView },
]

export default createRouter({
  history: createWebHistory(),
  routes,
})
