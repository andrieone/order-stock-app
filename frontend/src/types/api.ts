// Mirrors the Go API's JSON. Money is an integer amount in IDR.

export interface User {
  id: number
  name: string
  email: string
  created_at: string
}

export interface Product {
  id: number
  sku: string
  name: string
  price: number
  stock: number
  created_at: string
  updated_at: string
}

export type OrderStatus = 'COMPLETED' | 'CANCELLED'

export interface OrderItem {
  id: number
  product_id: number
  product_name: string
  unit_price: number
  quantity: number
  subtotal: number
}

export interface Order {
  id: number
  user_id: number
  user_name: string
  status: OrderStatus
  total_items: number
  total_amount: number
  created_at: string
  cancelled_at: string | null
  items?: OrderItem[] // present on order detail / create / cancel responses
}

/** Returned by create and cancel: the order plus every product whose stock changed. */
export interface OrderResult {
  order: Order
  products: Product[]
}

export interface CreateOrderPayload {
  user_id: number
  items: { product_id: number; quantity: number }[]
}

export interface CreateProductPayload {
  sku: string
  name: string
  price: number
  stock: number
}

export interface UpdateProductPayload {
  name?: string
  price?: number
  stock?: number
}

export interface OrderListFilters {
  user_id?: number
  status?: OrderStatus
}

// --- error details -----------------------------------------------------------

export interface FieldError {
  field: string
  message: string
}

export interface StockShortage {
  product_id: number
  product_name: string
  requested: number
  available: number
}

export interface ApiErrorBody {
  code: string
  message: string
  details?: unknown
}
