-- Group names can exceed 100 chars (#2387)
CREATE TABLE gows_groups_v2
(
    id VARCHAR(100) NOT NULL,
    name TEXT NOT NULL,
    data TEXT NOT NULL,
    PRIMARY KEY (id)
);

INSERT INTO gows_groups_v2 (id, name, data)
SELECT
    id,
    name,
    data
FROM gows_groups;

DROP TABLE gows_groups;

ALTER TABLE gows_groups_v2 RENAME TO gows_groups;

-- Index for jid (useful if filtering by jid)
CREATE INDEX gows_groups_id_idx ON gows_groups (id);

-- Index for name (useful if filtering by name)
CREATE INDEX gows_groups_name_idx ON gows_groups (name);
