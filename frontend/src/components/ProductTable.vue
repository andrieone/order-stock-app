<script setup lang="ts">
import type { Product } from '@/types/api'
import { useCartStore } from '@/stores/cart'
import { formatIDR } from '@/utils/format'
import StockBadge from './StockBadge.vue'

defineProps<{ products: Product[]; locked?: boolean }>()

const cart = useCartStore()
</script>

<template>
  <div class="overflow-x-auto">
    <table class="min-w-full divide-y divide-slate-200 text-sm">
      <thead class="bg-slate-50 text-left text-xs font-semibold tracking-wide text-slate-500 uppercase">
        <tr>
          <th class="px-4 py-3">Product</th>
          <th class="px-4 py-3 text-right">Price</th>
          <th class="px-4 py-3">Stock</th>
          <th class="px-4 py-3 text-right"><span class="sr-only">Actions</span></th>
        </tr>
      </thead>
      <tbody class="divide-y divide-slate-100">
        <tr v-for="p in products" :key="p.id" class="hover:bg-slate-50/60">
          <td class="px-4 py-3">
            <p class="font-medium text-slate-900">{{ p.name }}</p>
            <p class="text-xs text-slate-500">{{ p.sku }}</p>
          </td>
          <td class="px-4 py-3 text-right whitespace-nowrap tabular-nums">{{ formatIDR(p.price) }}</td>
          <td class="px-4 py-3"><StockBadge :stock="p.stock" /></td>
          <td class="px-4 py-3">
            <div class="flex items-center justify-end gap-2">
              <span v-if="cart.quantityOf(p.id)" class="text-xs text-indigo-600 tabular-nums">
                {{ cart.quantityOf(p.id) }} in order
              </span>
              <slot name="actions" :product="p" />
              <button
                class="btn btn-primary btn-sm"
                :disabled="locked || p.stock === 0 || cart.quantityOf(p.id) >= p.stock"
                :title="p.stock === 0 ? 'Out of stock' : cart.quantityOf(p.id) >= p.stock ? 'All available stock is in the order' : ''"
                @click="cart.add(p.id)"
              >
                Add
              </button>
            </div>
          </td>
        </tr>
      </tbody>
    </table>
  </div>
</template>
