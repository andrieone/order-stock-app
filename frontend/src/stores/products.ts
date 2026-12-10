import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { errorMessage, productsApi } from '@/api'
import type { Product } from '@/types/api'

/**
 * Single source of truth for product data (and therefore stock) in the UI.
 * Order/cancel responses include the updated products, which are merged in
 * with applyUpdates() so stock changes show instantly without a reload.
 */
export const useProductsStore = defineStore('products', () => {
  const products = ref<Product[]>([])
  const loading = ref(false)
  const loaded = ref(false)
  const error = ref<string | null>(null)

  const byId = computed(() => new Map(products.value.map((p) => [p.id, p])))

  /**
   * Loads all products. `silent` refreshes in the background without
   * showing the loading state (used after orders to pick up other changes).
   */
  async function fetchProducts({ silent = false } = {}) {
    if (!silent) loading.value = true
    error.value = null
    try {
      products.value = await productsApi.list()
      loaded.value = true
    } catch (err) {
      // A failed background refresh keeps the current data visible.
      if (!silent) error.value = errorMessage(err)
    } finally {
      loading.value = false
    }
  }

  /** Merges fresh product rows (e.g. from an order response) into the list. */
  function applyUpdates(updated: Product[]) {
    if (updated.length === 0) return
    const fresh = new Map(updated.map((p) => [p.id, p]))
    products.value = products.value.map((p) => fresh.get(p.id) ?? p)
  }

  /** Inserts a newly created product or replaces an existing one. */
  function upsert(product: Product) {
    const exists = products.value.some((p) => p.id === product.id)
    products.value = exists
      ? products.value.map((p) => (p.id === product.id ? product : p))
      : [...products.value, product]
  }

  return { products, loading, loaded, error, byId, fetchProducts, applyUpdates, upsert }
})
