ALTER TABLE conversations RENAME TO notifications;
ALTER INDEX idx_conversations_recipient_id RENAME TO idx_notifications_recipient_id;

ALTER TABLE notifications ADD COLUMN body TEXT;
UPDATE notifications n
SET body = COALESCE((
    SELECT string_agg(m.body, '<hr>' ORDER BY m.created_at, m.id)
    FROM messages m
    WHERE m.conversation_id = n.id
), '');
ALTER TABLE notifications ALTER COLUMN body SET NOT NULL;

DROP TABLE messages;
ALTER TABLE notifications DROP COLUMN type;
DROP TYPE conversation_type_enum;
