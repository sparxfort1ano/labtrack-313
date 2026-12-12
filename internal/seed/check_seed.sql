-- =====================================================================
-- Seed checks. Run on a freshly seeded database (SEED_ON_START=true).
-- Blocks 1-5: counts. Blocks 6-9: consistency (expected: 0 rows).
-- Block 10: lifecycle feed of one device.
-- =====================================================================


-- 1. Reference tables are filled.
-- Expected: locations = 6, ticket_kinds = 3
SELECT (SELECT count(*) FROM locations)    AS locations,
       (SELECT count(*) FROM ticket_kinds) AS ticket_kinds;


-- 2. Equipment by status.
-- Expected: decommissioned = 1, in_repair = 2, needs_service = 2, operational = 52 (total 57)
SELECT status, count(*)
FROM equipment
GROUP BY status
ORDER BY status;


-- 3. Equipment by location.
-- Expected: Класс CAD/CAE/CAM/ERP = 8, Класс Linux = 20, Класс Windows = 20,
--           Класс специальных решений = 4, Лаборатория истории ВТ = 3,
--           Ремонтно-техническая лаборатория = 2
SELECT l.name, count(*)
FROM equipment e
JOIN locations l ON l.id = e.location_id
GROUP BY l.name
ORDER BY l.name;


-- 4. Tickets by status.
-- Expected: closed = 3, in_progress = 2, new = 2 (total 7)
SELECT status, count(*)
FROM tickets
GROUP BY status
ORDER BY status;


-- 5. Journal events by kind.
-- Expected: commissioned = 57, decommissioned = 1, failure_reported = 7,
--           repair_finished = 3, repair_started = 5, software_changed = 1 (total 74)
SELECT kind, count(*)
FROM equipment_events
GROUP BY kind
ORDER BY kind;


-- 6. Equipment status matches its open ticket.
-- Rules: no open ticket -> operational/decommissioned;
--        ticket 'new' -> needs_service; ticket 'in_progress' -> in_repair.
-- Expected: 0 rows (every returned row is a violation)
SELECT e.inventory_number, e.status AS equipment_status, t.status AS ticket_status
FROM equipment e
LEFT JOIN tickets t ON t.equipment_id = e.id AND t.status <> 'closed'
WHERE (
       (t.id IS NULL             AND e.status IN ('operational', 'decommissioned'))
    OR (t.status = 'new'         AND e.status = 'needs_service')
    OR (t.status = 'in_progress' AND e.status = 'in_repair')
) IS NOT TRUE;


-- 7. Every device has exactly one 'commissioned' event.
-- Expected: 0 rows
SELECT e.inventory_number, count(ev.id) AS commissioned_events
FROM equipment e
LEFT JOIN equipment_events ev ON ev.equipment_id = e.id AND ev.kind = 'commissioned'
GROUP BY e.id, e.inventory_number
HAVING count(ev.id) <> 1;


-- 8. Every closed ticket has a 'repair_finished' event,
--    and every ticket has a 'failure_reported' event.
-- Expected: 0 rows
SELECT t.id, t.status
FROM tickets t
WHERE NOT EXISTS (
          SELECT 1 FROM equipment_events ev
          WHERE ev.ticket_id = t.id AND ev.kind = 'failure_reported')
   OR (t.status = 'closed' AND NOT EXISTS (
          SELECT 1 FROM equipment_events ev
          WHERE ev.ticket_id = t.id AND ev.kind = 'repair_finished'));


-- 9. No event is dated earlier than the device's commissioning.
-- Expected: 0 rows
SELECT e.inventory_number, ev.kind, ev.created_at
FROM equipment_events ev
JOIN equipment e ON e.id = ev.equipment_id
JOIN equipment_events c ON c.equipment_id = e.id AND c.kind = 'commissioned'
WHERE ev.created_at < c.created_at;


-- 10. Lifecycle feed of one device (closed ticket).
-- Expected order: commissioned, failure_reported, repair_started, repair_finished
SELECT kind, comment, created_at
FROM equipment_events
WHERE equipment_id = (SELECT id FROM equipment WHERE inventory_number = 'WS-WIN-05')
ORDER BY created_at;