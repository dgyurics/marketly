ALTER TYPE conversation_type_enum RENAME TO notification_type_enum;
ALTER TABLE conversations RENAME TO notifications;
ALTER INDEX idx_conversations_recipient_id RENAME TO idx_notifications_recipient_id;
ALTER TABLE messages RENAME COLUMN conversation_id TO notification_id;
ALTER INDEX idx_messages_conversation_id RENAME TO idx_messages_notification_id;

ALTER TABLE notifications ADD COLUMN body TEXT NOT NULL DEFAULT '';
UPDATE notifications n
SET body = COALESCE((
    SELECT string_agg(m.body, '<hr>' ORDER BY m.created_at, m.id)
    FROM messages m
    WHERE m.notification_id = n.id
), '');
ALTER TABLE notifications ALTER COLUMN body DROP DEFAULT;
ALTER TABLE messages RENAME TO legacy_notification_messages;
