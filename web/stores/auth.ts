// Store de Autenticación
// Maneja el estado del usuario, JWT y login/logout

import { defineStore } from 'pinia'

interface User {
  id: string
  email: string
  full_name: string
  role: string
  tenant_id: string
}

interface AuthState {
  user: User | null
  token: string | null
  isAuthenticated: boolean
  loading: boolean
}

export const useAuthStore = defineStore('auth', {
  state: (): AuthState => ({
    user: null,
    token: null,
    isAuthenticated: false,
    loading: false,
  }),

  actions: {
    // Inicializar desde localStorage al cargar la app
    // Solo ejecutar en el navegador
    initAuth() {
      if (process.client) {
        const storedToken = localStorage.getItem('fibnova_token')
        const storedUser = localStorage.getItem('fibnova_user')

        if (storedToken && storedUser) {
          this.token = storedToken
          this.user = JSON.parse(storedUser)
          this.isAuthenticated = true
        }
      }
    },

    // Login - llamada a la API
    async login(email: string, password: string) {
      this.loading = true
      try {
        const config = useRuntimeConfig()
        
        const response = await $fetch<{ token: string; user: User }>(
          `${config.public.apiBase}/api/auth/login`,
          {
            method: 'POST',
            body: { email, password },
          }
        )

        // Guardar token y usuario
        this.token = response.token
        this.user = response.user
        this.isAuthenticated = true

        // Persistir en localStorage solo en el navegador
        if (process.client) {
          localStorage.setItem('fibnova_token', response.token)
          localStorage.setItem('fibnova_user', JSON.stringify(response.user))
        }

        return { success: true }
      } catch (error: any) {
        return {
          success: false,
          error: error.data?.message || 'Error al iniciar sesión',
        }
      } finally {
        this.loading = false
      }
    },

    // Logout - limpiar estado
    logout() {
      this.user = null
      this.token = null
      this.isAuthenticated = false

      // Limpiar localStorage solo en el navegador
      if (process.client) {
        localStorage.removeItem('fibnova_token')
        localStorage.removeItem('fibnova_user')
      }
    },

    // Obtener headers para llamadas API
    getAuthHeaders() {
      return {
        Authorization: `Bearer ${this.token}`,
      }
    },
  },

  getters: {
    // Verificar si es admin
    isAdmin: (state) => state.user?.role === 'admin',
    // Verificar si es staff
    isStaff: (state) => state.user?.role === 'staff' || state.user?.role === 'admin',
    // Obtener tenant actual
    currentTenantId: (state) => state.user?.tenant_id || '',
  },
})