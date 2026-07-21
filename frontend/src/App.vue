<script setup>
import { RouterLink, RouterView } from 'vue-router'
</script>

<template>
  <div class="app-shell">
    <nav class="app-nav">
      <span class="brand">DNS Checker</span>
      <RouterLink to="/propagation">Propagation</RouterLink>
      <RouterLink to="/records">Records</RouterLink>
    </nav>
    <main class="app-main">
      <RouterView />
    </main>
  </div>
</template>

<style scoped>
.app-shell {
  max-width: 960px;
  margin: 0 auto;
  padding: 1.5rem;
}
.app-nav {
  display: flex;
  align-items: center;
  gap: 1.25rem;
  padding-bottom: 1rem;
  margin-bottom: 1.5rem;
  border-bottom: 1px solid #e5e5e5;
}
.brand {
  font-weight: bold;
  margin-right: 1rem;
}
.app-nav a {
  color: #2563eb;
  text-decoration: none;
}
.app-nav a.router-link-active {
  font-weight: bold;
  text-decoration: underline;
}
</style>
