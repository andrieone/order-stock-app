<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { errorMessage, ordersApi } from '@/api'
import { useOrdersStore } from '@/stores/orders'
import type { Order } from '@/types/api'
import { formatDateTime, formatIDR } from '@/utils/format'
import BaseModal from './BaseModal.vue'
import BaseSpinner from './BaseSpinner.vue'
import OrderStatusBadge from './OrderStatusBadge.vue'

const props = defineProps<{ orderId: number | null }>()
const emit = defineEmits<{ close: []; cancel: [order: Order] }>()

const orders = useOrdersStore()
const detail = ref<Order | null>(null)
const loading = ref(false)
const error = ref<string | null>(null)

async function load(id: number) {
  loading.value = true
  error.value = null
  detail.value = null
  try {
    const order = await ordersApi.get(id)
    if (props.orderId === id) detail.value = order // ignore if another order was opened meanwhile
  } catch (err) {
    error.value = errorMessage(err)
  } finally {
    loading.value = false
  }
}

watch(() => props.orderId, (id) => id !== null && load(id), { immediate: true })

// Keep status in sync when the order is cancelled while the modal is open.
const listEntry = computed(() => orders.orders.find((o) => o.id === props.orderId))
watch(listEntry, (entry) => {
  if (entry && detail.value && entry.status !== detail.value.status) {
    detail.value = { ...detail.value, status: entry.status, cancelled_at: entry.cancelled_at }
  }
})

const isCancelling = computed(() => props.orderId !== null && orders.cancelling.has(props.orderId))
</script>

<template>
  <BaseModal :open="orderId !== null" :title="`Order #${orderId ?? ''}`" size="lg" @close="emit('close')">
    <div v-if="loading" class="flex items-center justify-center gap-2 py-10 text-sm text-slate-500">
      <BaseSpinner /> Loading order…
    </div>

    <div v-else-if="error" class="py-8 text-center" role="alert">
      <p class="font-medium text-rose-600">Could not load this order</p>
      <p class="mt-1 text-sm text-slate-500">{{ error }}</p>
      <button class="btn btn-secondary btn-sm mt-4" @click="orderId !== null && load(orderId)">Try again</button>
    </div>

    <div v-else-if="detail" class="space-y-5">
      <dl class="grid grid-cols-2 gap-4 text-sm sm:grid-cols-4">
        <div>
          <dt class="text-xs text-slate-500">Customer</dt>
          <dd class="font-medium text-slate-900">{{ detail.user_name }}</dd>
        </div>
        <div>
          <dt class="text-xs text-slate-500">Status</dt>
          <dd><OrderStatusBadge :status="detail.status" /></dd>
        </div>
        <div>
          <dt class="text-xs text-slate-500">Placed</dt>
          <dd class="text-slate-900">{{ formatDateTime(detail.created_at) }}</dd>
        </div>
        <div v-if="detail.cancelled_at">
          <dt class="text-xs text-slate-500">Cancelled</dt>
          <dd class="text-slate-900">{{ formatDateTime(detail.cancelled_at) }}</dd>
        </div>
      </dl>

      <div class="overflow-x-auto rounded-lg border border-slate-200">
        <table class="min-w-full divide-y divide-slate-200 text-sm">
          <thead class="bg-slate-50 text-left text-xs font-semibold tracking-wide text-slate-500 uppercase">
            <tr>
              <th class="px-4 py-2">Product</th>
              <th class="px-4 py-2 text-right">Unit price</th>
              <th class="px-4 py-2 text-right">Qty</th>
              <th class="px-4 py-2 text-right">Subtotal</th>
            </tr>
          </thead>
          <tbody class="divide-y divide-slate-100">
            <tr v-for="item in detail.items" :key="item.id">
              <td class="px-4 py-2 text-slate-900">{{ item.product_name }}</td>
              <td class="px-4 py-2 text-right tabular-nums">{{ formatIDR(item.unit_price) }}</td>
              <td class="px-4 py-2 text-right tabular-nums">{{ item.quantity }}</td>
              <td class="px-4 py-2 text-right font-medium tabular-nums">{{ formatIDR(item.subtotal) }}</td>
            </tr>
          </tbody>
          <tfoot class="bg-slate-50 font-semibold">
            <tr>
              <td class="px-4 py-2" colspan="2">Total</td>
              <td class="px-4 py-2 text-right tabular-nums">{{ detail.total_items }}</td>
              <td class="px-4 py-2 text-right tabular-nums">{{ formatIDR(detail.total_amount) }}</td>
            </tr>
          </tfoot>
        </table>
      </div>
      <p class="text-xs text-slate-500">Prices are as charged when the order was placed.</p>
    </div>

    <template #footer>
      <button class="btn btn-secondary" @click="emit('close')">Close</button>
      <button
        v-if="detail?.status === 'COMPLETED'"
        class="btn btn-danger"
        :disabled="isCancelling"
        @click="emit('cancel', detail)"
      >
        <BaseSpinner v-if="isCancelling" />
        {{ isCancelling ? 'Cancelling…' : 'Cancel order' }}
      </button>
    </template>
  </BaseModal>
</template>
