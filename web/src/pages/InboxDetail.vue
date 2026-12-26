<template>
  <div class="inbox-container">
    <router-link class="inbox-back" to="/inbox">← Back to notifications</router-link>
    <header class="inbox-heading notification-heading">
      <h1>{{ notification?.subject || 'Notification' }}</h1>
      <EnvelopeIcon class="inbox-heading-icon" />
    </header>

    <div v-if="loading" class="inbox-state" role="status">Loading notification...</div>

    <div v-else-if="notification" class="notification-detail">
      <div class="messages">
        <div v-if="notification.messages.length === 0" class="inbox-state">
          This notification has no messages.
        </div>
        <div v-for="message in notification.messages" :key="message.id" class="message">
          <div class="message-header">
            <div class="message-time">{{ formatDate(message.created_at) }}</div>
          </div>
          <div class="message-body" v-html="message.body"></div>
        </div>
      </div>
    </div>

    <p v-if="errorMessage" class="inbox-error" role="alert">{{ errorMessage }}</p>
  </div>
</template>

<script setup lang="ts">
import { EnvelopeIcon } from '@heroicons/vue/24/outline'
import { ref, watch } from 'vue'
import { useRoute } from 'vue-router'

import { getNotificationById } from '@/services/api'
import type { Notification } from '@/types/notification'
import { formatDate } from '@/utilities'

const route = useRoute()
const notification = ref<Notification | null>(null)
const loading = ref(false)
const errorMessage = ref<string | null>(null)

const loadNotification = async (id: string) => {
  loading.value = true
  errorMessage.value = null

  try {
    notification.value = await getNotificationById(id)
  } catch (error: unknown) {
    notification.value = null
    const status = (error as { response?: { status?: number } })?.response?.status
    if (status === 404) {
      errorMessage.value = 'Notification not found'
    } else if (status === 403) {
      errorMessage.value = 'Access denied to this notification'
    } else {
      errorMessage.value = 'Failed to load notification details'
    }
  } finally {
    loading.value = false
  }
}

watch(
  () => route.params['id'],
  (id) => {
    if (typeof id === 'string' && id.length > 0) {
      loadNotification(id)
    } else {
      notification.value = null
      errorMessage.value = 'Notification not found'
    }
  },
  { immediate: true }
)
</script>

<style scoped>
.notification-heading {
  padding: 16px 20px;
  margin-bottom: 20px;
}
.notification-heading h1 {
  font-size: 18px;
  font-weight: 600;
  letter-spacing: 0;
  line-height: 1.4;
  overflow-wrap: anywhere;
}
.notification-heading .inbox-heading-icon {
  width: 26px;
  height: 26px;
}
.inbox-back {
  display: inline-block;
  margin-bottom: 20px;
  font-size: 13px;
  color: var(--muted-text-color);
}
.messages {
  display: flex;
  flex-direction: column;
  gap: 20px;
}
.message {
  border: 1px solid var(--border-color);
  border-radius: var(--panel-radius);
  padding: 28px;
  background: var(--surface-background);
  min-width: 0;
}
.message-header {
  border-bottom: 1px solid var(--subtle-border-color);
  padding-bottom: 14px;
  margin-bottom: 18px;
}
.message-time {
  font-size: 12px;
  color: var(--muted-text-color);
}
.message-body {
  line-height: 1.8;
  white-space: pre-wrap;
  font-size: 14px;
  color: var(--muted-text-color);
  overflow-wrap: anywhere;
}
.message-body :deep(a) {
  color: var(--accent-color);
  text-decoration: underline;
  text-underline-offset: 3px;
}
.message-body :deep(a:hover) {
  color: var(--accent-text-color);
}
.message-body :deep(img) {
  max-width: 100%;
  height: auto;
  border-radius: var(--control-radius);
}
.message-body :deep(ul),
.message-body :deep(ol) {
  padding-left: 20px;
}
@media (max-width: 600px) {
  .message {
    padding: 20px;
  }
}
</style>
