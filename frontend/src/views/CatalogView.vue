<script setup lang="ts">
import { onMounted, ref } from 'vue'
import BaseSpinner from '@/components/BaseSpinner.vue'
import CartPanel from '@/components/CartPanel.vue'
import ProductFormModal from '@/components/ProductFormModal.vue'
import ProductTable from '@/components/ProductTable.vue'
import { useCartStore } from '@/stores/cart'
import { useProductsStore } from '@/stores/products'
import { useUsersStore } from '@/stores/users'
import type { Product } from '@/types/api'

const products = useProductsStore()
const users = useUsersStore()
const cart = useCartStore()

// Product form: closed, creating (product = null) or editing a product.
const formOpen = ref(false)
const editing = ref<Product | null>(null)

function openCreate() {
  editing.value = null
  formOpen.value = true
}

function openEdit(product: Product) {
  editing.value = product
  formOpen.value = true
}

onMounted(() => {
  // Always refetch on entering the page so stock is current; the store keeps
  // showing the previous list meanwhile (no flicker on navigation).
  void products.fetchProducts({ silent: products.loaded })
  if (users.users.length === 0) void users.fetchUsers()
})
</script>

<template>
  <div class="grid gap-6 lg:grid-cols-[1fr_22rem]">
    <section class="card min-w-0">
      <div class="flex items-center justify-between gap-4 border-b border-slate-200 px-4 py-3">
        <div>
          <h1 class="font-semibold text-slate-900">Catalog</h1>
          <p class="text-xs text-slate-500">Live stock and prices</p>
        </div>
        <div class="flex gap-2">
          <button
            class="btn btn-secondary btn-sm"
            :disabled="products.loading"
            @click="products.fetchProducts()"
          >
            <BaseSpinner v-if="products.loading" />
            Refresh
          </button>
          <button class="btn btn-primary btn-sm" @click="openCreate">+ New product</button>
        </div>
      </div>

      <!-- loading (first load only) -->
      <div v-if="products.loading && !products.loaded" class="space-y-3 p-4" aria-busy="true">
        <div v-for="n in 5" :key="n" class="h-12 animate-pulse rounded-lg bg-slate-100" />
      </div>

      <!-- error -->
      <div v-else-if="products.error" class="p-8 text-center" role="alert">
        <p class="font-medium text-rose-600">Could not load products</p>
        <p class="mt-1 text-sm text-slate-500">{{ products.error }}</p>
        <button class="btn btn-secondary btn-sm mt-4" @click="products.fetchProducts()">Try again</button>
      </div>

      <!-- empty -->
      <div v-else-if="products.products.length === 0" class="p-8 text-center text-sm text-slate-500">
        No products yet.
        <button class="font-medium text-indigo-600 hover:underline" @click="openCreate">Add the first one</button>
      </div>

      <ProductTable v-else :products="products.products" :locked="cart.submitting">
        <template #actions="{ product }">
          <button class="btn btn-secondary btn-sm" :aria-label="`Edit or restock ${product.name}`" @click="openEdit(product)">
            Edit
          </button>
        </template>
      </ProductTable>
    </section>

    <CartPanel class="lg:sticky lg:top-6 lg:self-start" />

    <ProductFormModal :open="formOpen" :product="editing" @close="formOpen = false" />
  </div>
</template>
