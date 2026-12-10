import { defineStore } from 'pinia'
import { computed, ref, watch } from 'vue'
import { errorMessage, usersApi } from '@/api'
import type { User } from '@/types/api'

const STORAGE_KEY = 'activeUserId'

export const useUsersStore = defineStore('users', () => {
  const users = ref<User[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  // The "logged in" user is remembered across reloads (there is no auth).
  const stored = Number(localStorage.getItem(STORAGE_KEY))
  const activeUserId = ref<number | null>(stored > 0 ? stored : null)

  const activeUser = computed(() => users.value.find((u) => u.id === activeUserId.value) ?? null)

  watch(activeUserId, (id) => {
    if (id) localStorage.setItem(STORAGE_KEY, String(id))
    else localStorage.removeItem(STORAGE_KEY)
  })

  async function fetchUsers() {
    loading.value = true
    error.value = null
    try {
      users.value = await usersApi.list()
      // Drop a remembered user that no longer exists (e.g. after a DB reset).
      if (activeUserId.value && !users.value.some((u) => u.id === activeUserId.value)) {
        activeUserId.value = null
      }
    } catch (err) {
      error.value = errorMessage(err)
    } finally {
      loading.value = false
    }
  }

  return { users, loading, error, activeUserId, activeUser, fetchUsers }
})
