<script setup lang="ts">
import { computed, reactive, ref, watch } from 'vue'
import { ApiError, errorMessage, productsApi } from '@/api'
import { useProductsStore } from '@/stores/products'
import { useToastStore } from '@/stores/toast'
import type { Product, UpdateProductPayload } from '@/types/api'
import { formatIDR } from '@/utils/format'
import BaseModal from './BaseModal.vue'
import BaseSpinner from './BaseSpinner.vue'
import StockBadge from './StockBadge.vue'

/**
 * Create a product (product = null) or edit an existing one. Editing has two
 * independent actions so a failure in one never half-applies the other:
 *  - "Save details": PATCH only the changed name/price
 *  - "Add stock":    POST /restock, which adds atomically on the server
 *                    (safe even while orders are being placed)
 */
const props = defineProps<{ open: boolean; product: Product | null }>()
const emit = defineEmits<{ close: [] }>()

const products = useProductsStore()
const toast = useToastStore()

const MAX_PRICE = 1_000_000_000_000
const MAX_STOCK = 1_000_000

const isEdit = computed(() => props.product !== null)
// Show the live row (stock may change while the modal is open).
const current = computed(() => (props.product ? products.byId.get(props.product.id) ?? props.product : null))

const form = reactive({ sku: '', name: '', price: null as number | null, stock: null as number | null })
const restockQty = ref<number | null>(null)
const errors = ref<Record<string, string>>({})
const formError = ref<string | null>(null)
const saving = ref(false)
const restocking = ref(false)
const busy = computed(() => saving.value || restocking.value)
// v-model.number yields '' for an empty field; only empty disables the button,
// so invalid values like 0 get an explanatory message instead.
const hasRestockInput = computed(() => restockQty.value !== null && String(restockQty.value) !== '')

watch(
  () => [props.open, props.product] as const,
  ([open, product]) => {
    if (!open) return
    form.sku = product?.sku ?? ''
    form.name = product?.name ?? ''
    form.price = product?.price ?? null
    form.stock = product ? product.stock : null
    restockQty.value = null
    errors.value = {}
    formError.value = null
  },
  { immediate: true },
)

const detailsChanged = computed(
  () => !!current.value && (form.name.trim() !== current.value.name || form.price !== current.value.price),
)

function isWholeNumber(v: number | null, min: number, max: number): v is number {
  return typeof v === 'number' && Number.isInteger(v) && v >= min && v <= max
}

function validate(): boolean {
  const e: Record<string, string> = {}
  if (!isEdit.value) {
    if (!form.sku.trim()) e.sku = 'SKU is required'
    else if (form.sku.trim().length > 50) e.sku = 'SKU must be at most 50 characters'
    if (!isWholeNumber(form.stock, 0, MAX_STOCK)) e.stock = `Enter a whole number from 0 to ${MAX_STOCK.toLocaleString()}`
  }
  if (!form.name.trim()) e.name = 'Name is required'
  else if (form.name.trim().length > 200) e.name = 'Name must be at most 200 characters'
  if (!isWholeNumber(form.price, 0, MAX_PRICE)) e.price = 'Enter a whole amount in Rupiah (0 or more)'
  errors.value = e
  return Object.keys(e).length === 0
}

/** Maps backend errors onto form fields where possible. */
function applyApiError(err: unknown) {
  if (err instanceof ApiError) {
    if (err.code === 'SKU_ALREADY_EXISTS') {
      errors.value = { sku: 'This SKU is already used by another product' }
      return
    }
    if (err.fieldErrors.length > 0) {
      errors.value = Object.fromEntries(err.fieldErrors.map((f) => [f.field, `${f.field} ${f.message}`]))
      return
    }
  }
  formError.value = errorMessage(err)
}

async function submitDetails() {
  if (busy.value) return
  formError.value = null
  if (!validate()) return

  saving.value = true
  try {
    if (!current.value) {
      const created = await productsApi.create({
        sku: form.sku.trim(),
        name: form.name.trim(),
        price: form.price!,
        stock: form.stock!,
      })
      products.upsert(created)
      toast.success('Product created', `${created.name} (${created.sku}) with ${created.stock} in stock`)
      emit('close')
    } else {
      const payload: UpdateProductPayload = {}
      if (form.name.trim() !== current.value.name) payload.name = form.name.trim()
      if (form.price !== current.value.price) payload.price = form.price!
      const updated = await productsApi.update(current.value.id, payload)
      products.upsert(updated)
      toast.success('Product updated', updated.name)
    }
  } catch (err) {
    applyApiError(err)
  } finally {
    saving.value = false
  }
}

async function submitRestock() {
  if (busy.value || !current.value) return
  formError.value = null
  if (!isWholeNumber(restockQty.value, 1, MAX_STOCK)) {
    errors.value = { ...errors.value, quantity: `Enter a whole number from 1 to ${MAX_STOCK.toLocaleString()}` }
    return
  }
  const { quantity: _cleared, ...rest } = errors.value
  errors.value = rest

  restocking.value = true
  try {
    const updated = await productsApi.restock(current.value.id, restockQty.value)
    products.upsert(updated)
    toast.success('Stock added', `${updated.name}: +${restockQty.value} → ${updated.stock} in stock`)
    restockQty.value = null
  } catch (err) {
    applyApiError(err)
  } finally {
    restocking.value = false
  }
}
</script>

<template>
  <BaseModal
    :open="open"
    :title="isEdit ? `Edit ${current?.name ?? 'product'}` : 'New product'"
    :persistent="busy"
    @close="emit('close')"
  >
    <form id="product-form" class="space-y-4" novalidate @submit.prevent="submitDetails">
      <div class="grid gap-4 sm:grid-cols-2">
        <div>
          <label for="pf-sku" class="label">SKU</label>
          <input
            id="pf-sku"
            v-model="form.sku"
            class="input uppercase"
            maxlength="50"
            placeholder="e.g. KB-002"
            :disabled="isEdit || busy"
            :aria-invalid="!!errors.sku"
            aria-describedby="pf-sku-hint"
          />
          <p v-if="errors.sku" class="mt-1 text-xs text-rose-600">{{ errors.sku }}</p>
          <p v-else id="pf-sku-hint" class="mt-1 text-xs text-slate-500">{{ isEdit ? 'SKU cannot be changed' : 'Unique code' }}</p>
        </div>
        <div>
          <label for="pf-name" class="label">Name</label>
          <input id="pf-name" v-model="form.name" class="input" maxlength="200" :disabled="busy" :aria-invalid="!!errors.name" />
          <p v-if="errors.name" class="mt-1 text-xs text-rose-600">{{ errors.name }}</p>
        </div>
        <div>
          <label for="pf-price" class="label">Price (Rp)</label>
          <input
            id="pf-price"
            v-model.number="form.price"
            type="number"
            min="0"
            step="1"
            inputmode="numeric"
            class="input tabular-nums"
            :disabled="busy"
            :aria-invalid="!!errors.price"
          />
          <p v-if="errors.price" class="mt-1 text-xs text-rose-600">{{ errors.price }}</p>
          <p v-else-if="typeof form.price === 'number'" class="mt-1 text-xs text-slate-500">{{ formatIDR(form.price) }}</p>
        </div>
        <div v-if="!isEdit">
          <label for="pf-stock" class="label">Initial stock</label>
          <input
            id="pf-stock"
            v-model.number="form.stock"
            type="number"
            min="0"
            step="1"
            inputmode="numeric"
            class="input tabular-nums"
            :disabled="busy"
            :aria-invalid="!!errors.stock"
          />
          <p v-if="errors.stock" class="mt-1 text-xs text-rose-600">{{ errors.stock }}</p>
        </div>
      </div>
    </form>

    <!-- Restock: only for existing products -->
    <section v-if="isEdit && current" class="mt-6 rounded-lg border border-slate-200 bg-slate-50 p-4">
      <div class="flex items-center justify-between gap-2">
        <h3 class="text-sm font-semibold text-slate-900">Restock</h3>
        <StockBadge :stock="current.stock" />
      </div>
      <p class="mt-1 text-xs text-slate-500">Adds to the current stock on the server, so it is safe while orders are coming in.</p>
      <form class="mt-3 flex items-start gap-2" novalidate @submit.prevent="submitRestock">
        <div class="flex-1">
          <label for="pf-restock" class="sr-only">Quantity to add</label>
          <input
            id="pf-restock"
            v-model.number="restockQty"
            type="number"
            min="1"
            step="1"
            inputmode="numeric"
            placeholder="Quantity to add"
            class="input tabular-nums"
            :disabled="busy"
            :aria-invalid="!!errors.quantity"
          />
          <p v-if="errors.quantity" class="mt-1 text-xs text-rose-600">{{ errors.quantity }}</p>
        </div>
        <button type="submit" class="btn btn-primary" :disabled="busy || !hasRestockInput">
          <BaseSpinner v-if="restocking" />
          {{ restocking ? 'Adding…' : 'Add stock' }}
        </button>
      </form>
    </section>

    <p v-if="formError" class="mt-4 rounded-lg bg-rose-50 px-3 py-2 text-sm text-rose-700" role="alert">{{ formError }}</p>

    <template #footer>
      <button type="button" class="btn btn-secondary" :disabled="busy" @click="emit('close')">{{ isEdit ? 'Close' : 'Cancel' }}</button>
      <button type="submit" form="product-form" class="btn btn-primary" :disabled="busy || (isEdit && !detailsChanged)">
        <BaseSpinner v-if="saving" />
        {{ saving ? 'Saving…' : isEdit ? 'Save details' : 'Create product' }}
      </button>
    </template>
  </BaseModal>
</template>
