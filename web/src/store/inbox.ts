import { defineStore } from 'pinia'

import {
  getNotifications as apiGetNotifications,
  getNotificationById as apiGetNotificationById,
  removeNotification as apiRemoveNotification,
} from '@/services/api'
import type { Notification } from '@/types/notification'

export const useInboxStore = defineStore('inbox', {
  state: () => ({
    notifications: [] as Notification[],
  }),

  getters: {
    unreadCount: (state) =>
      state.notifications.filter((c) => {
        const lastRead = new Date(c.recipient_last_read_at).getTime()
        const updatedAt = new Date(c.updated_at).getTime()
        return updatedAt + 50 > lastRead
      }).length,

    isUnread: () => (notification: Notification) => {
      const lastRead = new Date(notification.recipient_last_read_at).getTime()
      const updatedAt = new Date(notification.updated_at).getTime()
      return updatedAt + 50 > lastRead
    },
  },

  actions: {
    async fetchNotifications() {
      try {
        this.notifications = await apiGetNotifications()
        return this.notifications
      } catch {
        this.notifications = []
        return []
      }
    },

    async fetchNotificationById(id: string) {
      try {
        return await apiGetNotificationById(id)
      } catch (err) {
        console.error('Error fetching notification:', err)
        throw err
      }
    },

    async removeNotification(id: string) {
      try {
        await apiRemoveNotification(id)
        await this.fetchNotifications()
      } catch (err) {
        console.error('Error removing notification:', err)
        throw err
      }
    },

    clearInbox() {
      this.notifications = []
    },
  },
})
