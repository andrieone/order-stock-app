<script setup lang="ts">
import { computed, onMounted, ref, watch } from 'vue'
import { RouterLink } from 'vue-router'
import { ApiError, errorMessage } from '@/api'
import BaseSpinner from '@/components/BaseSpinner.vue'
import ConfirmDialog from '@/components/ConfirmDialog.vue'
import OrderDetailModal from '@/components/OrderDetailModal.vue'
import OrderStatusBadge from '@/components/OrderStatusBadge.vue'
import { useOrdersStore } from '@/stores/orders'
import { useToastStore } from '@/stores/toast'
import { useUsersStore } from '@/stores/users'
import type { Order } from '@/types/api'
import { formatDateTime, formatIDR } from '@/utils/format'

const orders = useOrdersStore()
const users = useUsersStore()
const toast = useToastStore()

const detailId = ref<number | null>(null)
const confirmTarget = ref<Order | null>(null)

const hasFilters = computed(() => orders.filters.userId !== null || orders.filters.status !== null)

onMounted(() => {
  void orders.fetchOrders({ silent: orders.loaded })
  if (users.users.length === 0) void users.fetchUsers()
})

watch(() => ({ ...orders.filters }), () => orders.fetchOrders())

function clearFilters() {
  orders.filters.userId = null
  orders.filters.status = null
}

async function confirmCancel() {
  const order = confirmTarget.value
  confirmTarget.value = null
  if (!order) return
  try {
    const cancelled = await orders.cancel(order.id)
    toast.success(`Order #${cancelled.id} cancelled`, `${cancelled.total_items} item(s) returned to stock.`)
  } catch (err) {
    if (err instanceof ApiError && err.code === 'ORDER_ALREADY_CANCELLED') {
      toast.info(`Order #${order.id} was already cancelled`, 'Its status has been refreshed. Stock was not returned twice.')
    } else {
      toast.error(`Could not cancel order #${order.id}`, errorMessage(err))
    }
  }
}
</script>

<template>
  <section class="card">
    <div class="flex flex-wrap items-end justify-between gap-4 border-b border-slate-200 px-4 py-3">
      <div>
        <h1 class="font-semibold text-slate-900">Order history</h1>
        <p class="text-xs text-slate-500">Newest first</p>
      </div>

      <div class="flex flex-wrap items-end gap-2">
        <div>
          <label for="filter-user" class="label text-xs">Customer</label>
          <select id="filter-user" v-model="orders.filters.userId" class="input py-1.5">
            <option :value="null">All customers</option>
            <option v-for="u in users.users" :key="u.id" :value="u.id">{{ u.name }}</option>
          </select>
        </div>
        <div>
          <label for="filter-status" class="label text-xs">Status</label>
          <select id="filter-status" v-model="orders.filters.status" class="input py-1.5">
            <option :value="null">All statuses</option>
            <option value="COMPLETED">Completed</option>
            <option value="CANCELLED">Cancelled</option>
          </select>
        </div>
        <button class="btn btn-secondary btn-sm mb-0.5" :disabled="orders.loading" @click="orders.fetchOrders()">
          <BaseSpinner v-if="orders.loading" />
          Refresh
        </button>
      </div>
    </div>

    <!-- loading (first load only) -->
    <div v-if="orders.loading && !orders.loaded" class="space-y-3 p-4" aria-busy="true">
      <div v-for="n in 4" :key="n" class="h-12 animate-pulse rounded-lg bg-slate-100" />
    </div>

    <!-- error -->
    <div v-else-if="orders.error" class="p-8 text-center" role="alert">
      <p class="font-medium text-rose-600">Could not load orders</p>
      <p class="mt-1 text-sm text-slate-500">{{ orders.error }}</p>
      <button class="btn btn-secondary btn-sm mt-4" @click="orders.fetchOrders()">Try again</button>
    </div>

    <!-- empty -->
    <div v-else-if="orders.orders.length === 0" class="p-10 text-center text-sm text-slate-500">
      <template v-if="hasFilters">
        No orders match these filters.
        <button class="font-medium text-indigo-600 hover:underline" @click="clearFilters">Clear filters</button>
      </template>
      <template v-else>
        No orders yet. <RouterLink to="/" class="font-medium text-indigo-600 hover:underline">Place one from the catalog</RouterLink>.
      </template>
    </div>

    <div v-else class="overflow-x-auto" :class="{ 'opacity-60 transition-opacity': orders.loading }">
      <table class="min-w-full divide-y divide-slate-200 text-sm">
        <thead class="bg-slate-50 text-left text-xs font-semibold tracking-wide text-slate-500 uppercase">
          <tr>
            <th class="px-4 py-3">Order</th>
            <th class="px-4 py-3">Customer</th>
            <th class="px-4 py-3 text-right">Items</th>
            <th class="px-4 py-3 text-right">Total</th>
            <th class="px-4 py-3">Status</th>
            <th class="px-4 py-3">Placed</th>
            <th class="px-4 py-3 text-right"><span class="sr-only">Actions</span></th>
          </tr>
        </thead>
        <tbody class="divide-y divide-slate-100">
          <tr v-for="o in orders.orders" :key="o.id" class="hover:bg-slate-50/60">
            <td class="px-4 py-3 font-medium text-slate-900">#{{ o.id }}</td>
            <td class="px-4 py-3">{{ o.user_name }}</td>
            <td class="px-4 py-3 text-right tabular-nums">{{ o.total_items }}</td>
            <td class="px-4 py-3 text-right whitespace-nowrap tabular-nums">{{ formatIDR(o.total_amount) }}</td>
            <td class="px-4 py-3"><OrderStatusBadge :status="o.status" /></td>
            <td class="px-4 py-3 whitespace-nowrap text-slate-500">{{ formatDateTime(o.created_at) }}</td>
            <td class="px-4 py-3">
              <div class="flex justify-end gap-2">
                <button class="btn btn-secondary btn-sm" @click="detailId = o.id">View</button>
                <button
                  v-if="o.status === 'COMPLETED'"
                  class="btn btn-danger btn-sm min-w-[6.5rem]"
                  :disabled="orders.cancelling.has(o.id)"
                  :aria-busy="orders.cancelling.has(o.id)"
                  @click="confirmTarget = o"
                >
                  <BaseSpinner v-if="orders.cancelling.has(o.id)" />
                  {{ orders.cancelling.has(o.id) ? 'Cancelling…' : 'Cancel' }}
                </button>
              </div>
            </td>
          </tr>
        </tbody>
      </table>
    </div>

    <OrderDetailModal :order-id="detailId" @close="detailId = null" @cancel="(o) => (confirmTarget = o)" />

    <ConfirmDialog
      :open="confirmTarget !== null"
      :title="`Cancel order #${confirmTarget?.id ?? ''}?`"
      confirm-label="Cancel order"
      danger
      @confirm="confirmCancel"
      @close="confirmTarget = null"
    >
      <p>
        The order for <strong>{{ confirmTarget?.user_name }}</strong> will be marked as cancelled and its
        {{ confirmTarget?.total_items }} item(s) will be returned to stock. This cannot be undone.
      </p>
    </ConfirmDialog>
  </section>
</template>
