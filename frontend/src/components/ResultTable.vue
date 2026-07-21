<script setup>
import StatusBadge from './StatusBadge.vue'

defineProps({
  results: { type: Array, default: () => [] },
})
</script>

<template>
  <table class="result-table">
    <thead>
      <tr>
        <th>Durum</th>
        <th>Ülke</th>
        <th>Şehir</th>
        <th>Resolver</th>
        <th>Değer</th>
        <th>Süre</th>
      </tr>
    </thead>
    <tbody>
      <tr v-for="(r, i) in results" :key="i">
        <td><StatusBadge :match="r.match" :error="r.error" /></td>
        <td>{{ r.countryName }} ({{ r.countryCode }})</td>
        <td>{{ r.city }}</td>
        <td>{{ r.resolverName }}</td>
        <td>
          <span v-if="r.error" class="value-error">{{ r.error }}</span>
          <span v-else>{{ r.values.join(', ') || '—' }}</span>
        </td>
        <td>{{ r.durationMs }} ms</td>
      </tr>
    </tbody>
  </table>
</template>

<style scoped>
.result-table {
  width: 100%;
  border-collapse: collapse;
  margin-top: 1rem;
}
.result-table th,
.result-table td {
  padding: 0.5rem 0.75rem;
  border-bottom: 1px solid #e5e5e5;
  text-align: left;
  font-size: 0.9rem;
}
.value-error {
  color: #dc2626;
  font-size: 0.8rem;
}
</style>
