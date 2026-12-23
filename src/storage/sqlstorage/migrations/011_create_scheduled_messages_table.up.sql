-- Scheduled messages waiting for their reveal
CREATE TABLE gows_scheduled_messages
(
    -- Message ID
    id VARCHAR(100) NOT NULL,
    -- Reveal key ID
    reveal_key_id VARCHAR(100) NOT NULL,
    -- When it was saved, unix seconds
    created_at BIGINT NOT NULL,
    -- Message data (JSON)
    data TEXT NOT NULL,
    PRIMARY KEY (id)
);

-- Index for reveal_key_id (useful for finding the message to reveal)
CREATE INDEX gows_scheduled_messages_reveal_key_id_idx ON gows_scheduled_messages (reveal_key_id);

-- Scheduled messages that can be shown now, can come before the message
CREATE TABLE gows_scheduled_reveals
(
    -- Reveal key ID
    id VARCHAR(100) NOT NULL,
    -- When it was saved, unix seconds
    created_at BIGINT NOT NULL,
    -- Reveal data (JSON)
    data TEXT NOT NULL,
    PRIMARY KEY (id)
);
