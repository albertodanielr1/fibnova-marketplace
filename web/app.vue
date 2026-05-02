<template>
  <NuxtLayout>
    <NuxtPage />
  </NuxtLayout>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'

// Inicializar auth al cargar la app (solo en navegador)
if (process.client) {
  const authStore = useAuthStore()
  authStore.initAuth()
}
</script>