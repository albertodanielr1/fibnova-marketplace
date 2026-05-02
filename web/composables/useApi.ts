// Composable para llamadas a la API
// Maneja automáticamente el JWT y errores

import { useAuthStore } from '~/stores/auth'

export const useApi = () => {
  const config = useRuntimeConfig()
  const authStore = useAuthStore()

  // Función genérica para llamadas API
  const fetchApi = async <T>(
    endpoint: string,
    options: {
      method?: 'GET' | 'POST' | 'PUT' | 'DELETE'
      body?: any
    } = {}
  ): Promise<T> => {
    const headers: Record<string, string> = {
      'Content-Type': 'application/json',
    }

    // Agregar token si existe
    if (authStore.token) {
      headers['Authorization'] = `Bearer ${authStore.token}`
    }

    const response = await $fetch<T>(`${config.public.apiBase}${endpoint}`, {
      method: options.method || 'GET',
      body: options.body,
      headers,
    })

    return response
  }

  // Métodos específicos
  const get = <T>(endpoint: string) => fetchApi<T>(endpoint)
  const post = <T>(endpoint: string, body: any) => fetchApi<T>(endpoint, { method: 'POST', body })
  const put = <T>(endpoint: string, body: any) => fetchApi<T>(endpoint, { method: 'PUT', body })
  const del = <T>(endpoint: string) => fetchApi<T>(endpoint, { method: 'DELETE' })

  return {
    get,
    post,
    put,
    del,
  }
}