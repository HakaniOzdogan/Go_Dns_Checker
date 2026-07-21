<script setup>
defineProps({
  modelValue: { type: String, default: 'A' },
})
defineEmits(['update:modelValue'])

const types = ['A', 'AAAA', 'CNAME', 'MX', 'TXT', 'NS', 'SOA', 'CAA']
</script>

<template>
  <select
    class="record-select"
    :value="modelValue"
    @change="$emit('update:modelValue', $event.target.value)"
  >
    <option v-for="t in types" :key="t" :value="t">{{ t }}</option>
  </select>
</template>

<style scoped>
.record-select {
  padding: 0.6rem 0.9rem;
  font-size: 1rem;
  border: 1px solid #ccc;
  border-radius: 6px;
}
</style>
