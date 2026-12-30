<template>
  <DataGrid
    title="Offers"
    :columns="columns"
    :rows="formattedOffers"
    base-path="/admin/offers"
    :loading="isLoading"
    :error="error"
  />
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'

import DataGrid from '@/components/DataGrid.vue'
import { getOffers } from '@/services/api'
import type { Offer } from '@/types'
import { displayPrice } from '@/utilities/currency'
import { formatShortDate } from '@/utilities/date'

const offers = ref<Offer[]>([])
const isLoading = ref(true)
const error = ref('')
const columns = [
  { key: 'id', label: 'Offer ID', primary: true },
  { key: 'product_id', label: 'Product ID', mobile: false },
  { key: 'user_id', label: 'User ID', mobile: false },
  { key: 'amount', label: 'Amount', numeric: true, emphasis: true },
  { key: 'status', label: 'Status', status: true },
  { key: 'created_at', label: 'Created' },
]
const formattedOffers = computed(() =>
  offers.value.map((offer) => ({
    id: offer.id,
    product_id: offer.product.id,
    user_id: offer.user_id,
    amount: displayPrice(offer.amount),
    status: offer.status,
    created_at: formatShortDate(new Date(offer.created_at)),
  }))
)
onMounted(async () => {
  try {
    offers.value = await getOffers()
  } catch {
    error.value = 'Unable to load offers.'
  } finally {
    isLoading.value = false
  }
})
</script>
