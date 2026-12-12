-- +goose Up
CREATE TABLE locations (
    id          INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name        TEXT    NOT NULL UNIQUE,
    description TEXT    NOT NULL DEFAULT ''
);

CREATE TABLE ticket_kinds (
    id   INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name TEXT NOT NULL UNIQUE
);

CREATE UNIQUE INDEX uq_ticket_kinds_no_duplicates
    ON ticket_kinds (lower(name));

CREATE TABLE equipment (
    id               INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    inventory_number TEXT    NOT NULL UNIQUE,
    name             TEXT    NOT NULL,
    location_id      INTEGER NOT NULL REFERENCES locations(id) ON DELETE RESTRICT,
    os               TEXT    NOT NULL DEFAULT '',
    software         TEXT[]  NOT NULL DEFAULT '{}',
    status           TEXT    NOT NULL DEFAULT 'operational',
    created_at       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (status IN ('operational', 'needs_service', 'in_repair', 'decommissioned'))
);

CREATE TABLE tickets (
    id           INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    equipment_id INTEGER NOT NULL REFERENCES equipment(id) ON DELETE RESTRICT,
    kind_id      INTEGER NOT NULL REFERENCES ticket_kinds(id) ON DELETE RESTRICT,
    description  TEXT    NOT NULL,
    priority     TEXT    NOT NULL DEFAULT 'medium',
    status       TEXT    NOT NULL DEFAULT 'new',
    resolution   TEXT,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    closed_at    TIMESTAMPTZ,
    CHECK (priority IN ('low', 'medium', 'high')),
    CHECK (status IN ('new', 'in_progress', 'closed')),
    CHECK (
        (status = 'closed'  AND closed_at IS NOT NULL AND resolution IS NOT NULL)
        OR
        (status <> 'closed' AND closed_at IS NULL     AND resolution IS NULL)
    )
);

CREATE UNIQUE INDEX uq_tickets_one_open_per_equipment
    ON tickets (equipment_id) WHERE status <> 'closed';

CREATE TABLE equipment_events (
    id           INTEGER GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    equipment_id INTEGER NOT NULL REFERENCES equipment(id) ON DELETE CASCADE,
    ticket_id    INTEGER REFERENCES tickets(id) ON DELETE SET NULL,
    kind         TEXT    NOT NULL,
    comment      TEXT    NOT NULL DEFAULT '',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK (kind IN (
        'commissioned', 'software_changed', 'failure_reported',
        'repair_started', 'repair_finished', 'decommissioned'
    ))
);

-- +goose Down
DROP TABLE equipment_events;
DROP TABLE tickets;
DROP TABLE ticket_kinds;
DROP TABLE equipment;
DROP TABLE locations;