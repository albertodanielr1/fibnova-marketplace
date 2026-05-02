<template>
  <div>
    <h1 class="text-2xl font-bold mb-6">Productos</h1>
    <p class="text-gray-500">Lista de productos de tu tienda</p>
  </div>
</template>

<script setup>
definePageMeta({ middleware: 'auth' })
</script>