<template>
  <div>
    <!-- Bienvenida -->
    <div class="mb-8">
      <h1 class="text-2xl font-bold text-gray-900">
        ¡Bienvenido, {{ authStore.user?.full_name }}!
      </h1>
      <p class="text-gray-500">Aquí está el resumen de tu tienda hoy</p>
    </div>

    <!-- Tarjetas de stats (Bento Grid) -->
    <div class="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-4 gap-6 mb-8">
      <!-- Ventas de hoy -->
      <div class="bg-white rounded-xl p-6 border border-gray-100 shadow-sm">
        <div class="flex items-center justify-between mb-4">
          <div class="w-12 h-12 bg-green-100 rounded-lg flex items-center justify-center">
            <DollarSign class="w-6 h-6 text-green-600" />
          </div>
          <span class="text-xs text-green-600 font-medium">+12%</span>
        </div>
        <p class="text-2xl font-bold text-gray-900">$2,450</p>
        <p class="text-sm text-gray-500">Ventas de hoy</p>
      </div>

      <!-- Pedidos -->
      <div class="bg-white rounded-xl p-6 border border-gray-100 shadow-sm">
        <div class="flex items-center justify-between mb-4">
          <div class="w-12 h-12 bg-blue-100 rounded-lg flex items-center justify-center">
            <ShoppingBag class="w-6 h-6 text-blue-600" />
          </div>
          <span class="text-xs text-blue-600 font-medium">+5%</span>
        </div>
        <p class="text-2xl font-bold text-gray-900">24</p>
        <p class="text-sm text-gray-500">Pedidos pendientes</p>
      </div>

      <!-- Productos -->
      <div class="bg-white rounded-xl p-6 border border-gray-100 shadow-sm">
        <div class="flex items-center justify-between mb-4">
          <div class="w-12 h-12 bg-purple-100 rounded-lg flex items-center justify-center">
            <Package class="w-6 h-6 text-purple-600" />
          </div>
        </div>
        <p class="text-2xl font-bold text-gray-900">156</p>
        <p class="text-sm text-gray-500">Productos activos</p>
      </div>

      <!-- Clientes -->
      <div class="bg-white rounded-xl p-6 border border-gray-100 shadow-sm">
        <div class="flex items-center justify-between mb-4">
          <div class="w-12 h-12 bg-orange-100 rounded-lg flex items-center justify-center">
            <Users class="w-6 h-6 text-orange-600" />
          </div>
        </div>
        <p class="text-2xl font-bold text-gray-900">89</p>
        <p class="text-sm text-gray-500">Clientes registrados</p>
      </div>
    </div>

    <!-- Segunda fila: Productos recientes y alertas -->
    <div class="grid grid-cols-1 lg:grid-cols-2 gap-6">
      <!-- Productos recientes -->
      <div class="bg-white rounded-xl border border-gray-100 shadow-sm">
        <div class="p-6 border-b border-gray-100">
          <h3 class="font-semibold text-gray-900">Productos Recientes</h3>
        </div>
        <div class="p-6">
          <div v-if="loadingProducts" class="space-y-4">
            <div v-for="i in 3" :key="i" class="skeleton h-12 rounded-lg" />
          </div>
          <div v-else-if="products.length === 0" class="text-center py-8 text-gray-500">
            No hay productos aún
          </div>
          <div v-else class="space-y-4">
            <div
              v-for="product in products.slice(0, 5)"
              :key="product.id"
              class="flex items-center gap-4 p-3 rounded-lg hover:bg-gray-50 transition-colors"
            >
              <div class="w-10 h-10 bg-gray-100 rounded-lg flex items-center justify-center">
                <Package class="w-5 h-5 text-gray-400" />
              </div>
              <div class="flex-1 min-w-0">
                <p class="font-medium text-gray-900 truncate">{{ product.name }}</p>
                <p class="text-sm text-gray-500">Stock: {{ product.stock }}</p>
              </div>
              <p class="font-medium text-gray-900">${{ product.price }}</p>
            </div>
          </div>
        </div>
        <div class="p-4 border-t border-gray-100">
          <NuxtLink to="/products" class="text-sm text-primary-600 hover:text-primary-700 font-medium">
            Ver todos los productos →
          </NuxtLink>
        </div>
      </div>

      <!-- Alertas de stock bajo -->
      <div class="bg-white rounded-xl border border-gray-100 shadow-sm">
        <div class="p-6 border-b border-gray-100">
          <h3 class="font-semibold text-gray-900">Alertas de Inventario</h3>
        </div>
        <div class="p-6">
          <div class="space-y-3">
            <div class="flex items-center gap-3 p-3 bg-red-50 rounded-lg">
              <AlertTriangle class="w-5 h-5 text-red-500" />
              <span class="text-sm text-red-700">5 productos con stock bajo</span>
            </div>
            <div class="flex items-center gap-3 p-3 bg-yellow-50 rounded-lg">
              <AlertCircle class="w-5 h-5 text-yellow-600" />
              <span class="text-sm text-yellow-700">2 productos sin stock</span>
            </div>
          </div>
        </div>
        <div class="p-4 border-t border-gray-100">
          <NuxtLink to="/inventory" class="text-sm text-primary-600 hover:text-primary-700 font-medium">
            Revisar inventario →
          </NuxtLink>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import { useApi } from '~/composables/useApi'
import { DollarSign, ShoppingBag, Package, Users, AlertTriangle, AlertCircle } from 'lucide-vue-next'

// Meta de la página
useHead({
  title: 'Dashboard - Fibnova',
})

// Stores y composables
const authStore = useAuthStore()
const api = useApi()

// Estado
const products = ref<any[]>([])
const loadingProducts = ref(false)

// Cargar productos al montar
onMounted(async () => {
  if (!authStore.isAuthenticated) {
    return
  }

  loadingProducts.value = true
  try {
    const response = await api.get<{ products: any[] }>('/api/products')
    products.value = response.products || []
  } catch (error) {
    console.error('Error al cargar productos:', error)
  } finally {
    loadingProducts.value = false
  }
})
</script>