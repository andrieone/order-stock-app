import { http } from './client'
import type {
  CreateOrderPayload,
  CreateProductPayload,
  Order,
  OrderListFilters,
  OrderResult,
  Product,
  UpdateProductPayload,
  User,
} from '@/types/api'

export { ApiError, errorMessage } from './client'

export const usersApi = {
  list: () => http.get<User[]>('/users'),
}

export const productsApi = {
  list: () => http.get<Product[]>('/products'),
  get: (id: number) => http.get<Product>(`/products/${id}`),
  create: (payload: CreateProductPayload) => http.post<Product>('/products', payload),
  update: (id: number, payload: UpdateProductPayload) => http.patch<Product>(`/products/${id}`, payload),
  restock: (id: number, quantity: number) => http.post<Product>(`/products/${id}/restock`, { quantity }),
}

export const ordersApi = {
  list: (filters: OrderListFilters = {}) => {
    const params = new URLSearchParams()
    if (filters.user_id) params.set('user_id', String(filters.user_id))
    if (filters.status) params.set('status', filters.status)
    const qs = params.toString()
    return http.get<Order[]>(`/orders${qs ? `?${qs}` : ''}`)
  },
  get: (id: number) => http.get<Order>(`/orders/${id}`),
  create: (payload: CreateOrderPayload) => http.post<OrderResult>('/orders', payload),
  cancel: (id: number) => http.post<OrderResult>(`/orders/${id}/cancel`),
}
