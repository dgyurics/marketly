<template>
  <div class="inbox-container">
    <header class="inbox-heading">
      <div>
        <h1>Notifications</h1>
        <p>Order and offer updates, all in one place.</p>
      </div>
      <BellIcon class="inbox-heading-icon" />
    </header>

    <div class="notification-list">
      <div v-if="loading" class="inbox-state" role="status">Loading notifications...</div>
      <div v-else-if="notifications.length === 0 && !errorMessage" class="inbox-state">
        <BellIcon class="empty-icon" />
        <h2>You're all caught up</h2>
        <p>Your notifications will appear here.</p>
      </div>
      <ul v-else class="notification-rows">
        <li
          v-for="notification in notifications"
          :key="notification.id"
          :class="['notification-item', { 'notification-item--unread': isUnread(notification) }]"
        >
          <router-link :to="`/inbox/${notification.id}`" :tabindex="0" class="notification-link">
            <span class="notification-symbol"><BellIcon /></span>
            <span class="notification-content">
              <span class="subject-text">{{ notification.subject }}</span>
              <span class="notification-meta">
                <span v-if="isUnread(notification)" class="unread-badge">New</span>
                <span class="date">{{ formatDate(notification.updated_at) }}</span>
              </span>
            </span>
            <ChevronRightIcon class="notification-arrow" />
          </router-link>
          <button
            type="button"
            :tabindex="0"
            class="delete-btn"
            title="Delete notification"
            @click="removeNotification(notification.id)"
          >
            <TrashIcon class="delete-icon" />
          </button>
        </li>
      </ul>
    </div>
    <p v-if="errorMessage" class="inbox-error" role="alert">{{ errorMessage }}</p>
  </div>
</template>

<script setup lang="ts">
import { ChevronRightIcon, TrashIcon } from '@heroicons/vue/24/outline'
import { ref, computed, onMounted } from 'vue'

import BellIcon from '@/components/BellIcon.vue'
import { useInboxStore } from '@/store/inbox'
import { formatDate } from '@/utilities'

const inboxStore = useInboxStore()
const loading = ref(false)
const errorMessage = ref<string | null>(null)

const notifications = computed(() => inboxStore.notifications)

const loadNotifications = async () => {
  loading.value = true
  errorMessage.value = null
  try {
    await inboxStore.fetchNotifications()
  } catch (error: unknown) {
    const status = (error as { response?: { status?: number } })?.response?.status
    if (status === 401) {
      errorMessage.value = 'Log in to view your notifications'
    } else if (status === 403) {
      errorMessage.value = 'Access denied'
    } else {
      errorMessage.value = 'Failed to load notifications'
    }
  } finally {
    loading.value = false
  }
}

const removeNotification = async (id: string) => {
  try {
    await inboxStore.removeNotification(id)
  } catch {
    errorMessage.value = 'Failed to delete notification'
  }
}

const isUnread = inboxStore.isUnread

onMounted(loadNotifications)
</script>

<style scoped>
.notification-rows {
  list-style: none;
  margin: 0;
  padding: 0;
}
.notification-item {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 12px 20px 12px 12px;
  border: 1px solid var(--border-color);
  border-radius: var(--panel-radius);
  margin-bottom: 12px;
  transition: background 0.2s;
}
.notification-item:hover {
  background: var(--subtle-background);
}
.notification-item--unread {
  background: var(--subtle-background);
  border-color: var(--highlight-border-color);
}
.notification-link {
  display: flex;
  align-items: center;
  gap: 18px;
  flex: 1;
  min-width: 0;
  padding: 10px;
  border-radius: var(--control-radius);
}
.notification-symbol {
  display: flex;
  align-items: center;
  justify-content: center;
  width: 44px;
  height: 44px;
  flex-shrink: 0;
  border-radius: var(--panel-radius);
  background: var(--subtle-background);
  color: var(--highlight-icon-color);
}
.notification-symbol svg {
  width: 22px;
  height: 22px;
  stroke-width: 1.5;
}
.notification-item--unread .notification-symbol {
  background: var(--accent-background);
  color: var(--accent-color);
}
.notification-content {
  flex: 1;
  min-width: 0;
}
.subject-text {
  display: block;
  font-size: 14px;
  overflow-wrap: anywhere;
}
.notification-item--unread .subject-text {
  font-weight: 600;
}
.notification-meta {
  display: flex;
  align-items: center;
  flex-wrap: wrap;
  gap: 10px;
  margin-top: 7px;
}
.date {
  font-size: 12px;
  color: var(--muted-text-color);
}
.unread-badge {
  color: var(--accent-text-color);
  background: var(--accent-background);
  font-size: 10px;
  font-weight: 600;
  border-radius: var(--control-radius);
  padding: 2px 6px;
}
.notification-arrow {
  width: 16px;
  height: 16px;
  flex-shrink: 0;
  color: var(--subtle-text-color);
}
.delete-btn {
  flex: none;
  display: flex;
  align-items: center;
  justify-content: center;
  background: transparent;
  color: var(--disabled-text-color);
  padding: 10px;
  border-radius: var(--control-radius);
}
.delete-btn:hover {
  background: var(--accent-background);
  color: var(--accent-color);
}
.delete-icon {
  width: 18px;
  height: 18px;
}
.empty-icon {
  width: 40px;
  height: 40px;
  stroke-width: 1.3;
  color: var(--highlight-icon-color);
  margin-bottom: 16px;
}
@media (max-width: 600px) {
  .notification-item {
    gap: 4px;
    padding: 8px;
  }
  .notification-link {
    gap: 12px;
  }
  .notification-symbol {
    width: 36px;
    height: 36px;
  }
  .notification-arrow {
    display: none;
  }
}
</style>
