<template>
  <div class="admin-container">
    <div class="page-heading">
      <h2>{{ title }}</h2>
      <span v-if="!loading && !error" class="record-count">{{ rows.length }} records</span>
    </div>
    <slot />
    <div class="admin-table">
      <p v-if="loading" class="table-message" role="status">Loading {{ title.toLowerCase() }}...</p>
      <p v-else-if="error" class="table-message error" role="alert">{{ error }}</p>
      <p v-else-if="rows.length === 0" class="table-message">No {{ title.toLowerCase() }} found.</p>
      <div v-else class="table-wrap">
        <table>
          <thead>
            <tr>
              <th v-for="column in columns" :key="column.key" :class="{ numeric: column.numeric }">
                {{ column.label }}
              </th>
            </tr>
          </thead>
          <tbody>
            <tr v-for="row in rows" :key="row.id" @click="router.push(`${basePath}/${row.id}`)">
              <td
                v-for="column in columns"
                :key="column.key"
                :data-label="column.label"
                :class="{
                  primary: column.primary,
                  secondary: column.mobile === false,
                  numeric: column.numeric,
                  total: column.emphasis,
                }"
              >
                <router-link v-if="column.primary" :to="`${basePath}/${row.id}`" @click.stop
                  >{{ row[column.key] }} <span aria-hidden="true">↗</span></router-link
                >
                <span
                  v-else-if="column.status"
                  class="status"
                  :class="`status-${row[column.key]}`"
                  >{{ row[column.key] }}</span
                >
                <template v-else>{{ row[column.key] }}</template>
              </td>
            </tr>
          </tbody>
        </table>
      </div>
    </div>
  </div>
</template>

<script setup lang="ts">
import { useRouter } from 'vue-router'

interface Column {
  key: string
  label: string
  primary?: boolean
  mobile?: boolean
  numeric?: boolean
  emphasis?: boolean
  status?: boolean
}
defineProps<{
  title: string
  columns: Column[]
  rows: { id: string; [key: string]: string }[]
  basePath: string
  loading: boolean
  error: string
}>()
const router = useRouter()
</script>

<style scoped>
.admin-container {
  max-width: 1400px;
  margin: auto;
  padding: 32px 20px 64px;
}
.page-heading {
  display: flex;
  align-items: flex-end;
  justify-content: space-between;
  gap: 16px;
  margin-bottom: 24px;
}
.page-heading h2 {
  font-size: 28px;
  font-weight: 600;
  line-height: 1.2;
  letter-spacing: -0.03em;
}
.record-count,
th,
.table-message {
  font-family: 'Roboto Mono', monospace;
  font-size: 11px;
  letter-spacing: 0.04em;
}
.record-count {
  color: var(--muted-text-color);
  white-space: nowrap;
}
.admin-table {
  border: 1px solid var(--border-color);
  background: var(--surface-background);
}
.table-wrap {
  overflow-x: auto;
}
table {
  width: 100%;
  border-collapse: collapse;
  font-family: 'Roboto Mono', monospace;
  font-size: 12px;
  font-variant-numeric: tabular-nums;
}
th,
td {
  padding: 13px 12px;
  text-align: left;
  white-space: nowrap;
}
th {
  background: var(--subtle-background);
  color: var(--muted-text-color);
  font-weight: 500;
  text-transform: uppercase;
}
td {
  color: var(--muted-text-color);
  border-top: 1px solid var(--subtle-border-color);
}
tbody tr {
  cursor: pointer;
}
tbody tr:hover,
tbody tr:focus-within {
  background: var(--subtle-background);
}
.primary a,
.total {
  color: var(--text-color);
  font-weight: 600;
}
.primary a {
  text-decoration: underline;
  text-decoration-color: var(--border-color);
  text-underline-offset: 3px;
}
.primary a:focus-visible {
  outline: 2px solid var(--accent-color);
  outline-offset: 3px;
}
.primary a span {
  color: var(--subtle-text-color);
}
.numeric {
  text-align: right;
}
.status {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  color: var(--text-color);
  text-transform: uppercase;
  font-size: 10px;
  font-weight: 600;
}
.status::before {
  content: '';
  width: 6px;
  height: 6px;
  background: var(--subtle-text-color);
  border-radius: 50%;
}
.status-paid::before,
.status-shipped::before,
.status-delivered::before {
  background: var(--success-color);
}
.status-pending::before,
.status-requested::before {
  background: var(--highlight-text-color);
}
.status-canceled::before,
.status-refunded::before {
  background: var(--error-color);
}
.table-message {
  padding: 24px 16px;
  color: var(--muted-text-color);
}
.table-message.error {
  color: var(--error-color);
}
@media (max-width: 768px) {
  .admin-container {
    padding: 24px 16px 48px;
  }
  .page-heading {
    margin-bottom: 20px;
  }
  thead {
    display: none;
  }
  table,
  tbody {
    display: block;
  }
  tr {
    display: grid;
    grid-template-columns: repeat(3, minmax(0, 1fr));
    gap: 8px 12px;
    padding: 16px;
    border-top: 1px solid var(--border-color);
  }
  tbody tr:first-child {
    border-top: 0;
  }
  td {
    display: flex;
    flex-direction: column;
    gap: 4px;
    min-width: 0;
    padding: 0;
    border: 0;
    text-align: left;
    white-space: normal;
    overflow-wrap: anywhere;
  }
  td::before {
    content: attr(data-label);
    color: var(--subtle-text-color);
    font-size: 10px;
    letter-spacing: 0.04em;
    text-transform: uppercase;
  }
  .primary {
    grid-column: 1 / -1;
  }
  .secondary {
    display: none;
  }
}
</style>
