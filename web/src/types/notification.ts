export interface Notification {
  id: string
  type: 'support' | 'notification'
  subject: string
  recipient_id: string
  recipient_last_read_at: string
  body: string
  updated_at: string
  created_at: string
}
