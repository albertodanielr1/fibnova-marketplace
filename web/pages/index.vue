<template>
  <div></div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'

const authStore = useAuthStore()
const router = useRouter()

// Redirigir según estado de auth
if (authStore.isAuthenticated) {
  router.push('/dashboard')
} else {
  router.push('/login')
}
</script>