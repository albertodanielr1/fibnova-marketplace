<template>
  <div class="h-[calc(100vh-8rem)] flex gap-6">
    <!-- Panel izquierdo: Productos -->
    <div class="flex-1 flex flex-col overflow-hidden">
      <!-- Buscador -->
      <div class="mb-4">
        <input
          v-model="searchQuery"
          type="text"
          placeholder="Buscar producto..."
          class="w-full px-4 py-3 border border-gray-200 rounded-lg"
        />
      </div>

      <!-- Productos -->
      <div class="flex-1 overflow-y-auto">
        <div v-if="filteredProducts.length === 0" class="text-center py-12 text-gray-500">
          No hay productos
        </div>
        <div v-else class="grid grid-cols-2 md:grid-cols-3 lg:grid-cols-4 gap-4">
          <button
            v-for="product in filteredProducts"
            :key="product.id"
            @click="addToCart(product)"
            :disabled="product.stock <= 0"
            class="p-4 border rounded-lg text-left"
          >
            <div class="h-20 bg-gray-100 rounded mb-3 flex items-center justify-center">
              <span class="text-gray-400">📦</span>
            </div>
            <h3 class="font-medium text-sm truncate">{{ product.name }}</h3>
            <p class="text-primary-600 font-bold">${{ product.price.toFixed(2) }}</p>
            <p class="text-xs text-gray-500">Stock: {{ product.stock }}</p>
          </button>
        </div>
      </div>
    </div>

    <!-- Panel derecho: Carrito -->
    <div class="w-96 bg-white rounded-xl border shadow-sm flex flex-col">
      <div class="p-4 border-b">
        <h2 class="font-semibold">Carrito ({{ cart.length }})</h2>
      </div>

      <div class="flex-1 overflow-y-auto p-4">
        <div v-if="cart.length === 0" class="text-center py-8 text-gray-500">
          Carrito vacío
        </div>
        <div v-else class="space-y-3">
          <div
            v-for="(item, index) in cart"
            :key="index"
            class="flex items-center gap-3 p-3 bg-gray-50 rounded-lg"
          >
            <div class="flex-1">
              <p class="font-medium text-sm">{{ item.product.name }}</p>
              <p class="text-primary-600 text-sm">${{ item.product.price.toFixed(2) }}</p>
            </div>
            <div class="flex items-center gap-2">
              <button @click="decreaseQuantity(index)" class="w-7 h-7 rounded-full bg-gray-200">-</button>
              <span>{{ item.quantity }}</span>
              <button @click="increaseQuantity(index)" class="w-7 h-7 rounded-full bg-primary-100">+</button>
            </div>
            <button @click="removeFromCart(index)" class="text-red-500">✕</button>
          </div>
        </div>
      </div>

      <div class="p-4 border-t bg-gray-50">
        <div class="flex justify-between mb-2">
          <span>Subtotal</span>
          <span>${{ subtotal.toFixed(2) }}</span>
        </div>
        <div class="flex justify-between text-xl font-bold mb-4">
          <span>Total</span>
          <span class="text-primary-600">${{ total.toFixed(2) }}</span>
        </div>
        <button
          @click="processSale"
          :disabled="cart.length === 0 || processing"
          class="w-full py-3 bg-primary-600 text-white rounded-lg font-medium disabled:opacity-50"
        >
          {{ processing ? 'Procesando...' : 'Cobrar $' + total.toFixed(2) }}
        </button>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useApi } from '~/composables/useApi'

definePageMeta({
  title: 'Punto de Venta',
  middleware: 'auth',
})

const api = useApi()

const products = ref<any[]>([])
const cart = ref<any[]>([])
const searchQuery = ref('')
const processing = ref(false)

const filteredProducts = computed(() => {
  if (!searchQuery.value) return products.value
  const q = searchQuery.value.toLowerCase()
  return products.value.filter(p => p.name.toLowerCase().includes(q))
})

const subtotal = computed(() => cart.value.reduce((sum, item) => sum + (item.product.price * item.quantity), 0))
const total = computed(() => subtotal.value)

onMounted(async () => {
  try {
    const res = await api.get<{ products: any[] }>('/api/products')
    products.value = res.products || []
  } catch (e) {
    console.error('Error:', e)
  }
})

function addToCart(product: any) {
  if (product.stock <= 0) return
  const existing = cart.value.find(item => item.product.id === product.id)
  if (existing) {
    if (existing.quantity < product.stock) existing.quantity++
  } else {
    cart.value.push({ product, quantity: 1 })
  }
}

function increaseQuantity(index: number) {
  const item = cart.value[index]
  const product = products.value.find(p => p.id === item.product.id)
  if (product && item.quantity < product.stock) item.quantity++
}

function decreaseQuantity(index: number) {
  if (cart.value[index].quantity > 1) {
    cart.value[index].quantity--
  } else {
    cart.value.splice(index, 1)
  }
}

function removeFromCart(index: number) {
  cart.value.splice(index, 1)
}

async function processSale() {
  if (cart.value.length === 0 || processing.value) return
  processing.value = true

  try {
    const saleData = {
      total_amount: total.value,
      status: 'completed',
      items: cart.value.map(item => ({
        product_id: item.product.id,
        quantity: item.quantity,
        unit_price: item.product.price,
        subtotal: item.product.price * item.quantity,
      })),
    }

    await api.post('/api/sales', saleData)
    cart.value = []
    await loadProducts()
    alert('Venta procesada!')
  } catch (e: any) {
    console.error('Error:', e)
    alert('Error al procesar venta')
  } finally {
    processing.value = false
  }
}

async function loadProducts() {
  const res = await api.get<{ products: any[] }>('/api/products')
  products.value = res.products || []
}
</script>