ALTER TYPE conversation_type_enum RENAME TO notification_type_enum;
ALTER TABLE conversations RENAME TO notifications;
ALTER INDEX idx_conversations_recipient_id RENAME TO idx_notifications_recipient_id;
ALTER TABLE messages RENAME COLUMN conversation_id TO notification_id;
ALTER INDEX idx_messages_conversation_id RENAME TO idx_messages_notification_id;
