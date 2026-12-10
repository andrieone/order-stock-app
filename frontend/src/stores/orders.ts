import { defineStore } from 'pinia'
import { reactive, ref } from 'vue'
import { ApiError, errorMessage, ordersApi } from '@/api'
import type { Order, OrderStatus } from '@/types/api'
import { useProductsStore } from './products'

export interface OrderFilters {
  userId: number | null
  status: OrderStatus | null
}

export const useOrdersStore = defineStore('orders', () => {
  const products = useProductsStore()

  const orders = ref<Order[]>([])
  const loading = ref(false)
  const loaded = ref(false)
  const error = ref<string | null>(null)
  const filters = reactive<OrderFilters>({ userId: null, status: null })

  /** Ids of orders with a cancel request in flight (drives disabled buttons). */
  const cancelling = ref(new Set<number>())

  // Responses can arrive out of order when filters change quickly; only the
  // latest request may write to the list.
  let latestRequest = 0

  async function fetchOrders({ silent = false } = {}) {
    const requestId = ++latestRequest
    if (!silent) loading.value = true
    error.value = null
    try {
      const result = await ordersApi.list({
        user_id: filters.userId ?? undefined,
        status: filters.status ?? undefined,
      })
      if (requestId !== latestRequest) return
      orders.value = result
      loaded.value = true
    } catch (err) {
      if (requestId === latestRequest && !silent) error.value = errorMessage(err)
    } finally {
      if (requestId === latestRequest) loading.value = false
    }
  }

  /** Replaces an order in the list (keeps list position). */
  function replace(order: Order) {
    orders.value = orders.value.map((o) => (o.id === order.id ? order : o))
  }

  /**
   * Cancels an order. The per-order in-flight flag makes repeated clicks a
   * no-op on the client; the backend is idempotent as well. On success the
   * status flips in place and the returned products update catalog stock.
   * If the order was already cancelled elsewhere (409), the order is
   * re-synced from the server before the error is rethrown.
   */
  async function cancel(orderId: number): Promise<Order> {
    if (cancelling.value.has(orderId)) throw new Error('Cancellation already in progress')
    cancelling.value.add(orderId)
    try {
      const result = await ordersApi.cancel(orderId)
      replace(result.order)
      products.applyUpdates(result.products)
      return result.order
    } catch (err) {
      if (err instanceof ApiError && err.code === 'ORDER_ALREADY_CANCELLED') {
        await ordersApi.get(orderId).then(replace).catch(() => {})
      }
      throw err
    } finally {
      cancelling.value.delete(orderId)
    }
  }

  /** Called after a new order is placed so the history is current without a refetch. */
  function prepend(order: Order) {
    if (!loaded.value) return
    const matchesFilters =
      (filters.userId === null || filters.userId === order.user_id) &&
      (filters.status === null || filters.status === order.status)
    if (matchesFilters) orders.value = [order, ...orders.value.filter((o) => o.id !== order.id)]
  }

  return { orders, loading, loaded, error, filters, cancelling, fetchOrders, cancel, replace, prepend }
})
