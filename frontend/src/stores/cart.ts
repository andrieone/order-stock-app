import { defineStore } from 'pinia'
import { computed, ref } from 'vue'
import { ApiError, ordersApi } from '@/api'
import type { Order, Product, StockShortage } from '@/types/api'
import { useOrdersStore } from './orders'
import { useProductsStore } from './products'

export const MAX_LINE_QUANTITY = 10000 // mirrors the backend's per-line limit

interface CartLine {
  productId: number
  quantity: number
}

export interface CartLineView {
  product: Product
  quantity: number
  subtotal: number
  /** Local warning, e.g. stock dropped below the requested quantity. */
  issue: string | null
  /** Shortage reported by the backend on the last submit attempt. */
  shortage: StockShortage | null
}

/**
 * The order being built. Lines are validated against the current stock as
 * a convenience, but the backend remains the source of truth: its
 * INSUFFICIENT_STOCK response is mapped back onto the affected lines.
 */
export const useCartStore = defineStore('cart', () => {
  const products = useProductsStore()

  const lines = ref<CartLine[]>([])
  const submitting = ref(false)
  const shortages = ref<Record<number, StockShortage>>({})

  const items = computed<CartLineView[]>(() =>
    lines.value.flatMap((line) => {
      const product = products.byId.get(line.productId)
      if (!product) return [] // product vanished; skip silently
      let issue: string | null = null
      if (product.stock === 0) issue = 'Out of stock'
      else if (line.quantity > product.stock) issue = `Only ${product.stock} in stock`
      return [{
        product,
        quantity: line.quantity,
        subtotal: product.price * line.quantity,
        issue,
        shortage: shortages.value[line.productId] ?? null,
      }]
    }),
  )

  const totalItems = computed(() => items.value.reduce((n, i) => n + i.quantity, 0))
  const totalAmount = computed(() => items.value.reduce((n, i) => n + i.subtotal, 0))
  const hasIssues = computed(() => items.value.some((i) => i.issue !== null))
  const isEmpty = computed(() => items.value.length === 0)

  function quantityOf(productId: number): number {
    return lines.value.find((l) => l.productId === productId)?.quantity ?? 0
  }

  function add(productId: number, quantity = 1) {
    const line = lines.value.find((l) => l.productId === productId)
    if (line) setQuantity(productId, line.quantity + quantity)
    else lines.value.push({ productId, quantity: clamp(quantity) })
    clearShortage(productId)
  }

  function setQuantity(productId: number, quantity: number) {
    const line = lines.value.find((l) => l.productId === productId)
    if (!line) return
    line.quantity = clamp(quantity)
    clearShortage(productId)
  }

  function remove(productId: number) {
    lines.value = lines.value.filter((l) => l.productId !== productId)
    clearShortage(productId)
  }

  function clear() {
    lines.value = []
    shortages.value = {}
  }

  function clearShortage(productId: number) {
    if (shortages.value[productId]) {
      const { [productId]: _removed, ...rest } = shortages.value
      shortages.value = rest
    }
  }

  /**
   * Places the order. On success the returned product rows update the
   * catalog's stock immediately; on INSUFFICIENT_STOCK the shortages are
   * attached to the cart lines and stock is refreshed. Errors are rethrown
   * so the view can show a notification.
   */
  async function checkout(userId: number): Promise<Order> {
    if (submitting.value) throw new Error('An order is already being submitted')
    submitting.value = true
    shortages.value = {}
    try {
      const result = await ordersApi.create({
        user_id: userId,
        items: lines.value.map((l) => ({ product_id: l.productId, quantity: l.quantity })),
      })
      products.applyUpdates(result.products)
      useOrdersStore().prepend(result.order)
      clear()
      void products.fetchProducts({ silent: true }) // pick up changes made by others
      return result.order
    } catch (err) {
      if (err instanceof ApiError && err.code === 'INSUFFICIENT_STOCK') {
        shortages.value = Object.fromEntries(err.stockShortages.map((s) => [s.product_id, s]))
        void products.fetchProducts({ silent: true })
      }
      throw err
    } finally {
      submitting.value = false
    }
  }

  return {
    items, totalItems, totalAmount, hasIssues, isEmpty, submitting,
    quantityOf, add, setQuantity, remove, clear, checkout,
  }
})

function clamp(quantity: number): number {
  if (!Number.isFinite(quantity)) return 1
  return Math.min(Math.max(Math.trunc(quantity), 1), MAX_LINE_QUANTITY)
}
