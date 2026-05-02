<template>
  <div class="flex h-screen bg-gray-50">
    <!-- Sidebar -->
    <aside class="w-64 bg-white border-r border-gray-100 flex flex-col">
      <!-- Logo -->
      <div class="p-6 border-b border-gray-100">
        <h1 class="text-xl font-bold text-primary-600">Fibnova</h1>
        <p class="text-xs text-gray-400">Panel Admin</p>
      </div>

      <!-- Navegación -->
      <nav class="flex-1 p-4 space-y-1">
        <NuxtLink
          v-for="item in menuItems"
          :key="item.path"
          :to="item.path"
          class="flex items-center gap-3 px-4 py-3 rounded-lg text-gray-600 hover:bg-gray-50 hover:text-primary-600 transition-colors"
          active-class="bg-primary-50 text-primary-600 font-medium"
        >
          <component :is="item.icon" class="w-5 h-5" />
          <span>{{ item.label }}</span>
        </NuxtLink>
      </nav>

      <!-- Usuario en footer -->
      <div class="p-4 border-t border-gray-100">
        <div class="flex items-center gap-3">
          <div class="w-10 h-10 bg-primary-100 rounded-full flex items-center justify-center">
            <span class="text-primary-600 font-medium">
              {{ authStore.user?.full_name?.charAt(0) || 'U' }}
            </span>
          </div>
          <div class="flex-1 min-w-0">
            <p class="text-sm font-medium text-gray-900 truncate">
              {{ authStore.user?.full_name || 'Usuario' }}
            </p>
            <p class="text-xs text-gray-500 truncate">
              {{ authStore.user?.role || 'Staff' }}
            </p>
          </div>
          <button
            @click="handleLogout"
            class="text-gray-400 hover:text-red-500 transition-colors"
          >
            <LogOut class="w-5 h-5" />
          </button>
        </div>
      </div>
    </aside>

    <!-- Contenido principal -->
    <main class="flex-1 overflow-auto">
      <!-- Header -->
      <header class="bg-white border-b border-gray-100 px-8 py-4">
        <div class="flex items-center justify-between">
          <h2 class="text-lg font-semibold text-gray-900">
            {{ route.meta.title || 'Dashboard' }}
          </h2>
          <div class="flex items-center gap-4">
            <button class="p-2 text-gray-400 hover:text-gray-600 transition-colors">
              <Bell class="w-5 h-5" />
            </button>
          </div>
        </div>
      </header>

      <!-- Contenido de la página -->
      <div class="p-8">
        <slot />
      </div>
    </main>
  </div>
</template>

<script setup lang="ts">
import { useAuthStore } from '~/stores/auth'
import {
  LayoutDashboard,
  Package,
  FolderTree,
  ShoppingCart,
  Users,
  BarChart3,
  Settings,
  LogOut,
  Bell,
} from 'lucide-vue-next'

// Ejecutar middleware de auth
definePageMeta({
  middleware: 'auth',
})

// Store de auth
const authStore = useAuthStore()
const router = useRouter()
const route = useRoute()

// Menú de navegación
const menuItems = [
  { path: '/dashboard', label: 'Dashboard', icon: LayoutDashboard },
  { path: '/products', label: 'Productos', icon: Package },
  { path: '/categories', label: 'Categorías', icon: FolderTree },
  { path: '/inventory', label: 'Inventario', icon: ShoppingCart },
  { path: '/pos', label: 'Punto de Venta', icon: ShoppingCart },
  { path: '/orders', label: 'Pedidos', icon: Package },
  { path: '/customers', label: 'Clientes', icon: Users },
  { path: '/reports', label: 'Reportes', icon: BarChart3 },
  { path: '/settings', label: 'Configuración', icon: Settings },
]

// Logout
const handleLogout = () => {
  authStore.logout()
  router.push('/login')
}
</script>