<script setup>
import { ref, computed } from 'vue'
import { getPropagation } from '../api/dnsApi'
import DomainInput from '../components/DomainInput.vue'
import RecordTypeSelect from '../components/RecordTypeSelect.vue'
import ResultTable from '../components/ResultTable.vue'

const domain = ref('')
const recordType = ref('A')
const loading = ref(false)
const errorMessage = ref('')
const response = ref(null)

const matchCount = computed(() => {
  if (!response.value) return 0
  return response.value.results.filter((r) => r.match).length
})
const totalCount = computed(() => response.value?.results.length ?? 0)

async function search() {
  if (!domain.value.trim()) {
    errorMessage.value = 'Lütfen bir domain girin'
    return
  }
  errorMessage.value = ''
  loading.value = true
  response.value = null
  try {
    const res = await getPropagation(domain.value.trim(), recordType.value)
    response.value = res.data
  } catch (err) {
    errorMessage.value = err.response?.data?.error || 'Sorgu başarısız oldu'
  } finally {
    loading.value = false
  }
}
</script>

<template>
  <section>
    <h1>DNS Propagation Checker</h1>
    <p class="subtitle">
      Bir domain'in DNS kaydının dünya genelinde farklı resolver'larda ne kadar yayıldığını kontrol edin.
    </p>

    <div class="search-bar">
      <DomainInput v-model="domain" @keyup.enter="search" />
      <RecordTypeSelect v-model="recordType" />
      <button class="search-btn" :disabled="loading" @click="search">
        {{ loading ? 'Sorgulanıyor...' : 'Sorgula' }}
      </button>
    </div>

    <p v-if="errorMessage" class="error-msg">{{ errorMessage }}</p>

    <div v-if="response">
      <p class="summary">
        {{ matchCount }} / {{ totalCount }} lokasyonda eşleşiyor
        — Referans değer: <strong>{{ response.referenceValue.join(', ') || '—' }}</strong>
      </p>
      <ResultTable :results="response.results" />
    </div>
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
.summary {
  margin-top: 1.5rem;
  font-size: 0.95rem;
}
</style>
