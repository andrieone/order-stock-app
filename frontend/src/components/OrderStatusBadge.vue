<script setup lang="ts">
import type { OrderStatus } from '@/types/api'

defineProps<{ status: OrderStatus }>()

const styles: Record<OrderStatus, string> = {
  COMPLETED: 'bg-emerald-100 text-emerald-700',
  CANCELLED: 'bg-slate-200 text-slate-600',
}
</script>

<template>
  <span :class="styles[status]" class="inline-flex rounded-full px-2 py-0.5 text-xs font-semibold tracking-wide">
    {{ status }}
  </span>
</template>
