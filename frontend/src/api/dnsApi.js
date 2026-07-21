import axios from 'axios'

const api = axios.create({
  baseURL: import.meta.env.VITE_API_BASE_URL,
})

export function getPropagation(domain, type) {
  return api.get('/propagation', { params: { domain, type } })
}

export function getRecords(domain) {
  return api.get('/records', { params: { domain } })
}

export function getResolvers() {
  return api.get('/resolvers')
}
