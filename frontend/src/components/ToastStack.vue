<script setup lang="ts">
import { useToastStore } from '@/stores/toast'

const toast = useToastStore()

const styles = {
  success: 'border-emerald-200 bg-emerald-50 text-emerald-900',
  error: 'border-rose-200 bg-rose-50 text-rose-900',
  info: 'border-sky-200 bg-sky-50 text-sky-900',
} as const

const icons = { success: '✓', error: '!', info: 'i' } as const
</script>

<template>
  <!-- aria-live so screen readers announce notifications -->
  <div
    class="pointer-events-none fixed inset-x-0 bottom-4 z-50 flex flex-col items-center gap-2 px-4 sm:items-end sm:pr-6"
    aria-live="polite"
  >
    <TransitionGroup
      enter-from-class="opacity-0 translate-y-2"
      enter-active-class="transition duration-200"
      leave-active-class="transition duration-150"
      leave-to-class="opacity-0"
    >
      <div
        v-for="t in toast.toasts"
        :key="t.id"
        :class="styles[t.kind]"
        class="pointer-events-auto flex w-full max-w-sm items-start gap-3 rounded-lg border p-3 shadow-md"
        :role="t.kind === 'error' ? 'alert' : 'status'"
      >
        <span class="mt-0.5 flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-current/10 text-xs font-bold">
          {{ icons[t.kind] }}
        </span>
        <div class="min-w-0 flex-1">
          <p class="text-sm font-semibold">{{ t.title }}</p>
          <p v-if="t.message" class="mt-0.5 text-sm opacity-90">{{ t.message }}</p>
        </div>
        <button class="text-lg leading-none opacity-60 hover:opacity-100" aria-label="Dismiss" @click="toast.dismiss(t.id)">
          ×
        </button>
      </div>
    </TransitionGroup>
  </div>
</template>
