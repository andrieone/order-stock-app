<script lang="ts">
// Open modals, innermost last. Only the top one reacts to Escape, so a
// confirm dialog opened over another modal closes on its own.
const openStack: symbol[] = []
</script>

<script setup lang="ts">
import { nextTick, onBeforeUnmount, ref, useId, watch } from 'vue'

const props = withDefaults(defineProps<{ open: boolean; title: string; size?: 'sm' | 'md' | 'lg'; persistent?: boolean }>(), {
  size: 'md',
  persistent: false, // when true, Esc / backdrop do not close (e.g. while saving)
})
const emit = defineEmits<{ close: [] }>()

const titleId = useId()
const panel = ref<HTMLElement | null>(null)
const widths = { sm: 'max-w-sm', md: 'max-w-lg', lg: 'max-w-3xl' } as const

function requestClose() {
  if (!props.persistent) emit('close')
}

const self = Symbol('modal')

function onKeydown(e: KeyboardEvent) {
  if (e.key === 'Escape' && openStack.at(-1) === self) requestClose()
}

let previouslyFocused: HTMLElement | null = null

function deactivate() {
  const i = openStack.indexOf(self)
  if (i === -1) return
  openStack.splice(i, 1)
  document.removeEventListener('keydown', onKeydown)
  previouslyFocused?.focus()
}

watch(
  () => props.open,
  async (open) => {
    if (open) {
      previouslyFocused = document.activeElement as HTMLElement | null
      openStack.push(self)
      document.addEventListener('keydown', onKeydown)
      await nextTick()
      // Focus the first focusable element so keyboard users land inside.
      const focusable = panel.value?.querySelector<HTMLElement>('input, select, textarea, button:not([data-close])')
      ;(focusable ?? panel.value)?.focus()
    } else {
      deactivate()
    }
  },
  { immediate: true },
)

onBeforeUnmount(deactivate)
</script>

<template>
  <Teleport to="body">
    <Transition enter-from-class="opacity-0" enter-active-class="transition duration-150" leave-active-class="transition duration-100" leave-to-class="opacity-0">
      <div v-if="open" class="fixed inset-0 z-40 flex items-end justify-center bg-slate-900/40 p-4 sm:items-center" @mousedown.self="requestClose">
        <div
          ref="panel"
          role="dialog"
          aria-modal="true"
          :aria-labelledby="titleId"
          tabindex="-1"
          :class="widths[size]"
          class="card max-h-[90vh] w-full overflow-y-auto focus:outline-none"
        >
          <div class="flex items-center justify-between gap-4 border-b border-slate-200 px-5 py-4">
            <h2 :id="titleId" class="font-semibold text-slate-900">{{ title }}</h2>
            <button
              data-close
              class="text-xl leading-none text-slate-400 hover:text-slate-700 disabled:opacity-40"
              aria-label="Close"
              :disabled="persistent"
              @click="requestClose"
            >
              ×
            </button>
          </div>
          <div class="px-5 py-4">
            <slot />
          </div>
          <div v-if="$slots.footer" class="flex justify-end gap-2 border-t border-slate-200 bg-slate-50 px-5 py-3">
            <slot name="footer" />
          </div>
        </div>
      </div>
    </Transition>
  </Teleport>
</template>
