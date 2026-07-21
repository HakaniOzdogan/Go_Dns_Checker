<script setup>
import { ref } from 'vue'
import { getRecords } from '../api/dnsApi'
import DomainInput from '../components/DomainInput.vue'

const domain = ref('')
const loading = ref(false)
const errorMessage = ref('')
const records = ref(null)

async function search() {
  if (!domain.value.trim()) {
    errorMessage.value = 'Lütfen bir domain girin'
    return
  }
  errorMessage.value = ''
  loading.value = true
  records.value = null
  try {
    const res = await getRecords(domain.value.trim())
    records.value = res.data.records
  } catch (err) {
    errorMessage.value = err.response?.data?.error || 'Sorgu başarısız oldu'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <section>
    <h1>DNS Records Lookup</h1>
    <p class="subtitle">Bir domain'in tüm yaygın DNS kayıtlarını tek seferde görüntüleyin.</p>

    <div class="search-bar">
      <DomainInput v-model="domain" @keyup.enter="search" />
      <button class="search-btn" :disabled="loading" @click="search">
        {{ loading ? 'Sorgulanıyor...' : 'Sorgula' }}
      </button>
    </div>

    <p v-if="errorMessage" class="error-msg">{{ errorMessage }}</p>

    <table v-if="records" class="records-table">
      <tbody>
        <tr v-for="(values, type) in records" :key="type">
          <td class="type-cell">{{ type }}</td>
          <td>{{ values.length ? values.join(', ') : '—' }}</td>
        </tr>
      </tbody>
    </table>
  </section>
</template>

<style scoped>
.subtitle {
  color: #666;
  margin-bottom: 1.5rem;
}
.search-bar {
  display: flex;
  gap: 0.75rem;
  flex-wrap: wrap;
  align-items: center;
}
.search-btn {
  padding: 0.6rem 1.2rem;
  font-size: 1rem;
  border: none;
  border-radius: 6px;
  background: #2563eb;
  color: white;
  cursor: pointer;
}
.search-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}
.error-msg {
  color: #dc2626;
  margin-top: 1rem;
}
.records-table {
  margin-top: 1.5rem;
  border-collapse: collapse;
  width: 100%;
}
.records-table td {
  padding: 0.5rem 0.75rem;
  border-bottom: 1px solid #e5e5e5;
  font-size: 0.9rem;
}
.type-cell {
  font-weight: bold;
  width: 100px;
}
</style>
