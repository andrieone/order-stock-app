<script setup lang="ts">
import { computed } from 'vue'
import { ApiError, errorMessage } from '@/api'
import { useCartStore } from '@/stores/cart'
import { useToastStore } from '@/stores/toast'
import { useUsersStore } from '@/stores/users'
import { formatIDR } from '@/utils/format'
import BaseSpinner from './BaseSpinner.vue'
import UserSelect from './UserSelect.vue'

const cart = useCartStore()
const users = useUsersStore()
const toast = useToastStore()

const blockedReason = computed(() => {
  if (cart.isEmpty) return 'Add at least one product'
  if (!users.activeUserId) return 'Select a customer'
  if (cart.hasIssues) return 'Fix the highlighted quantities'
  return null
})

function onQuantityInput(productId: number, event: Event) {
  const value = (event.target as HTMLInputElement).valueAsNumber
  if (!Number.isNaN(value)) cart.setQuantity(productId, value)
}

async function submit() {
  // Button is disabled in these states; the guard also stops double submits
  // from e.g. pressing Enter twice.
  if (blockedReason.value || cart.submitting || !users.activeUserId) return
  try {
    const order = await cart.checkout(users.activeUserId)
    toast.success(`Order #${order.id} placed`, `${order.total_items} item(s) · ${formatIDR(order.total_amount)}`)
  } catch (err) {
    if (err instanceof ApiError && err.code === 'INSUFFICIENT_STOCK') {
      toast.error('Not enough stock', 'Some quantities are no longer available. Adjust the highlighted items.')
    } else {
      toast.error('Order failed', errorMessage(err))
    }
  }
}
</script>

<template>
  <aside class="card flex flex-col">
    <div class="border-b border-slate-200 px-4 py-3">
      <h2 class="font-semibold text-slate-900">New order</h2>
    </div>

    <div class="space-y-4 p-4">
      <UserSelect :disabled="cart.submitting" />

      <p v-if="cart.isEmpty" class="rounded-lg border border-dashed border-slate-300 px-4 py-8 text-center text-sm text-slate-500">
        No products yet. Use <strong>Add</strong> in the catalog.
      </p>

      <ul v-else class="divide-y divide-slate-100">
        <li v-for="item in cart.items" :key="item.product.id" class="py-3">
          <div class="flex items-start justify-between gap-3">
            <div class="min-w-0">
              <p class="truncate text-sm font-medium text-slate-900">{{ item.product.name }}</p>
              <p class="text-xs text-slate-500 tabular-nums">{{ formatIDR(item.product.price) }} each</p>
            </div>
            <p class="text-sm font-medium whitespace-nowrap text-slate-900 tabular-nums">{{ formatIDR(item.subtotal) }}</p>
          </div>

          <div class="mt-2 flex items-center gap-2">
            <label :for="`qty-${item.product.id}`" class="sr-only">Quantity for {{ item.product.name }}</label>
            <input
              :id="`qty-${item.product.id}`"
              type="number"
              min="1"
              :max="Math.max(item.product.stock, 1)"
              :value="item.quantity"
              class="input w-24 tabular-nums"
              :aria-invalid="item.issue || item.shortage ? 'true' : undefined"
              :disabled="cart.submitting"
              @input="onQuantityInput(item.product.id, $event)"
            />
            <button
              v-if="item.issue && item.product.stock > 0"
              class="text-xs font-medium text-indigo-600 hover:underline"
              :disabled="cart.submitting"
              @click="cart.setQuantity(item.product.id, item.product.stock)"
            >
              Set to {{ item.product.stock }}
            </button>
            <button
              class="ml-auto text-xs text-slate-500 hover:text-rose-600"
              :disabled="cart.submitting"
              @click="cart.remove(item.product.id)"
            >
              Remove
            </button>
          </div>

          <!-- Backend shortage (authoritative) takes precedence over the local check -->
          <p v-if="item.shortage" class="mt-1 text-xs text-rose-600" role="alert">
            Requested {{ item.shortage.requested }}, only {{ item.shortage.available }} available.
          </p>
          <p v-else-if="item.issue" class="mt-1 text-xs text-amber-700">{{ item.issue }}</p>
        </li>
      </ul>
    </div>

    <div class="mt-auto space-y-3 border-t border-slate-200 p-4">
      <div class="flex items-baseline justify-between text-sm">
        <span class="text-slate-500">{{ cart.totalItems }} item(s)</span>
        <span class="text-lg font-semibold text-slate-900 tabular-nums">{{ formatIDR(cart.totalAmount) }}</span>
      </div>
      <button
        class="btn btn-primary w-full"
        :disabled="!!blockedReason || cart.submitting"
        :aria-busy="cart.submitting"
        @click="submit"
      >
        <BaseSpinner v-if="cart.submitting" />
        {{ cart.submitting ? 'Placing order…' : 'Place order' }}
      </button>
      <p v-if="blockedReason && !cart.submitting" class="text-center text-xs text-slate-500">{{ blockedReason }}</p>
    </div>
  </aside>
</template>
