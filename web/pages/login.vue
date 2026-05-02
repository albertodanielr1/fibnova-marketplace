<template>
  <div class="min-h-screen bg-gray-50 flex items-center justify-center p-4">
    <div class="w-full max-w-md">
      <!-- Logo y título -->
      <div class="text-center mb-8">
        <h1 class="text-3xl font-bold text-primary-600">Fibnova</h1>
        <p class="text-gray-500 mt-2">Panel de Administración</p>
      </div>

      <!-- Formulario de login -->
      <div class="bg-white rounded-xl shadow-sm border border-gray-100 p-8">
        <form @submit.prevent="handleLogin">
          <!-- Email -->
          <div class="mb-6">
            <label class="block text-sm font-medium text-gray-700 mb-2">
              Correo electrónico
            </label>
            <input
              v-model="form.email"
              type="email"
              placeholder="admin@tuempresa.com"
              class="w-full px-4 py-3 border border-gray-200 rounded-lg focus:ring-2 focus:ring-primary-500 focus:border-primary-500 transition-colors"
              required
            />
          </div>

          <!-- Password -->
          <div class="mb-6">
            <label class="block text-sm font-medium text-gray-700 mb-2">
              Contraseña
            </label>
            <input
              v-model="form.password"
              type="password"
              placeholder="••••••••"
              class="w-full px-4 py-3 border border-gray-200 rounded-lg focus:ring-2 focus:ring-primary-500 focus:border-primary-500 transition-colors"
              required
            />
          </div>

          <!-- Error message -->
          <div v-if="error" class="mb-4 p-3 bg-red-50 text-red-600 rounded-lg text-sm">
            {{ error }}
          </div>

          <!-- Botón de login -->
          <button
            type="submit"
            :disabled="loading"
            class="w-full bg-primary-600 text-white py-3 rounded-lg font-medium hover:bg-primary-700 transition-colors disabled:opacity-50 disabled:cursor-not-allowed"
          >
            <span v-if="loading">Iniciando sesión...</span>
            <span v-else>Iniciar Sesión</span>
          </button>
        </form>
      </div>

      <!-- Footer -->
      <p class="text-center text-gray-400 text-sm mt-6">
        © 2026 Fibnova Marketplace
      </p>
    </div>
  </div>
</template>

<script setup lang="ts">
// Usar layout sin sidebar para login
definePageMeta({
  middleware: false,
  layout: 'auth',
})

import { useAuthStore } from '~/stores/auth'

// Estado del formulario
const form = reactive({
  email: '',
  password: '',
})

// Estado
const loading = ref(false)
const error = ref('')

// Store de auth
const authStore = useAuthStore()
const router = useRouter()

// Función de login
const handleLogin = async () => {
  loading.value = true
  error.value = ''

  const result = await authStore.login(form.email, form.password)

  if (result.success) {
    router.push('/dashboard')
  } else {
    error.value = result.error
  }

  loading.value = false
}
</script>