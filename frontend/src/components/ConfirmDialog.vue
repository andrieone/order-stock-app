<script setup lang="ts">
import BaseModal from './BaseModal.vue'

withDefaults(defineProps<{ open: boolean; title: string; confirmLabel?: string; cancelLabel?: string; danger?: boolean }>(), {
  confirmLabel: 'Confirm',
  cancelLabel: 'Keep it',
  danger: false,
})
const emit = defineEmits<{ confirm: []; close: [] }>()
</script>

<template>
  <BaseModal :open="open" :title="title" size="sm" @close="emit('close')">
    <div class="text-sm text-slate-600"><slot /></div>
    <template #footer>
      <button class="btn btn-secondary" @click="emit('close')">{{ cancelLabel }}</button>
      <button :class="danger ? 'btn btn-danger' : 'btn btn-primary'" @click="emit('confirm')">{{ confirmLabel }}</button>
    </template>
  </BaseModal>
</template>
