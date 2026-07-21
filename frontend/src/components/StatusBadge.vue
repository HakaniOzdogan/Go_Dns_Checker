<script setup>
defineProps({
  match: { type: Boolean, default: false },
  error: { type: String, default: '' },
})
</script>

<template>
  <span v-if="error" class="badge badge-error" :title="error">✗</span>
  <span v-else-if="match" class="badge badge-ok">✓</span>
  <span v-else class="badge badge-warn">✗</span>
</template>

<style scoped>
.badge {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  width: 1.5rem;
  height: 1.5rem;
  border-radius: 50%;
  font-weight: bold;
  font-size: 0.85rem;
}
.badge-ok {
  background: #16a34a;
  color: white;
}
.badge-error,
.badge-warn {
  background: #dc2626;
  color: white;
}
</style>
