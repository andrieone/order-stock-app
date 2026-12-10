<script setup lang="ts">
import { RouterLink, RouterView } from 'vue-router'
import ToastStack from '@/components/ToastStack.vue'

const links = [
  { to: '/', label: 'Catalog' },
  { to: '/orders', label: 'Orders' },
]
</script>

<template>
  <div class="min-h-screen">
    <header class="border-b border-slate-200 bg-white">
      <div class="mx-auto flex max-w-7xl items-center justify-between gap-4 px-4 py-3 sm:px-6">
        <RouterLink to="/" class="flex items-center gap-2 font-semibold text-slate-900">
          <span class="text-xl">📦</span>
          <span>Order &amp; Stock Manager</span>
        </RouterLink>
        <nav class="flex gap-1">
          <RouterLink
            v-for="link in links"
            :key="link.to"
            :to="link.to"
            class="rounded-lg px-3 py-2 text-sm font-medium text-slate-600 hover:bg-slate-100 hover:text-slate-900"
            exact-active-class="bg-indigo-50 !text-indigo-700"
          >
            {{ link.label }}
          </RouterLink>
        </nav>
      </div>
    </header>

    <main class="mx-auto max-w-7xl px-4 py-6 sm:px-6">
      <RouterView />
    </main>

    <ToastStack />
  </div>
</template>
