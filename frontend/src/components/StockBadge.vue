<script setup lang="ts">
import { computed } from 'vue'

const props = defineProps<{ stock: number }>()

const LOW_STOCK = 5

const badge = computed(() => {
  if (props.stock === 0) return { text: 'Out of stock', cls: 'bg-rose-100 text-rose-700' }
  if (props.stock <= LOW_STOCK) return { text: `${props.stock} left`, cls: 'bg-amber-100 text-amber-800' }
  return { text: `${props.stock} in stock`, cls: 'bg-emerald-100 text-emerald-700' }
})
</script>

<template>
  <span :class="badge.cls" class="inline-flex rounded-full px-2 py-0.5 text-xs font-medium whitespace-nowrap tabular-nums">
    {{ badge.text }}
  </span>
</template>
