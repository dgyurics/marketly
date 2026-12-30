<template>
  <DataGrid
    title="Orders"
    :columns="columns"
    :rows="formattedOrders"
    base-path="/admin/orders"
    :loading="isLoading"
    :error="error"
  />
</template>

<script setup lang="ts">
import { ref, computed, onMounted } from 'vue'

import DataGrid from '@/components/DataGrid.vue'
import { getOrders } from '@/services/api'
import type { Order } from '@/types'
import { formatPrice } from '@/utilities/currency'
import { formatShortDate } from '@/utilities/date'

const orders = ref<Order[]>([])
const isLoading = ref(true)
const error = ref('')
const columns = [
  { key: 'id', label: 'Order ID', primary: true },
  { key: 'status', label: 'Status', status: true },
  { key: 'location', label: 'Location', mobile: false },
  { key: 'amount', label: 'Amount', numeric: true, mobile: false },
  { key: 'tax', label: 'Tax', numeric: true, mobile: false },
  { key: 'shipping', label: 'Shipping', numeric: true, mobile: false },
  { key: 'total', label: 'Total', numeric: true, emphasis: true },
  { key: 'updated', label: 'Updated', mobile: false },
  { key: 'created', label: 'Created' },
]
const formattedOrders = computed(() =>
  orders.value.map((order) => ({
    id: order.id,
    status: order.status ?? 'draft',
    location: order.address
      ? [order.address.city, order.address.state].filter(Boolean).join(', ') || '—'
      : '—',
    amount: formatPrice(order.amount ?? 0),
    tax: formatPrice(order.tax_amount ?? 0),
    shipping: formatPrice(order.shipping_amount ?? 0),
    total: formatPrice(order.total_amount ?? 0),
    updated: formatShortDate(new Date(order.updated_at)),
    created: formatShortDate(new Date(order.created_at)),
  }))
)
onMounted(async () => {
  try {
    orders.value = await getOrders()
  } catch {
    error.value = 'Unable to load orders.'
  } finally {
    isLoading.value = false
  }
})
</script>
