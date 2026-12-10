<script setup lang="ts">
import { useUsersStore } from '@/stores/users'

defineProps<{ disabled?: boolean }>()

const users = useUsersStore()
</script>

<template>
  <div>
    <label for="active-user" class="label">Customer</label>
    <div v-if="users.error" class="flex items-center gap-2 text-sm text-rose-600">
      <span>Could not load users.</span>
      <button class="font-medium underline" @click="users.fetchUsers()">Retry</button>
    </div>
    <select
      v-else
      id="active-user"
      v-model="users.activeUserId"
      class="input"
      :disabled="disabled || users.loading"
    >
      <option :value="null" disabled>{{ users.loading ? 'Loading users…' : 'Select a customer' }}</option>
      <option v-for="u in users.users" :key="u.id" :value="u.id">{{ u.name }} ({{ u.email }})</option>
    </select>
  </div>
</template>
