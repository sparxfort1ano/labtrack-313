INSERT INTO locations (name, description) VALUES
    ('Класс Windows',                    '20 рабочих мест под Windows'),
    ('Класс Linux',                      '20 рабочих мест под Linux'),
    ('Класс CAD/CAE/CAM/ERP',            'Системы автоматизированного проектирования и ERP'),
    ('Класс специальных решений',        'Специализированные программно-аппаратные решения'),
    ('Лаборатория истории ВТ',           'Экспонаты и стенды по истории вычислительной техники'),
    ('Ремонтно-техническая лаборатория', 'Диагностика и ремонт оборудования');

INSERT INTO ticket_kinds (name) VALUES ('Аппаратная'), ('Программная'), ('Сетевая');

INSERT INTO equipment (inventory_number, name, location_id, os, software, created_at)
SELECT format('WS-WIN-%s', lpad(n::text, 2, '0')),
       format('Рабочее место Windows №%s', n),
       l.id, 'Windows 11',
       ARRAY['Компас-3D', 'Visual Studio Code', 'Docker Desktop'],
       now() - interval '180 days'
FROM generate_series(1, 20) AS n, locations l WHERE l.name = 'Класс Windows';

INSERT INTO equipment (inventory_number, name, location_id, os, software, created_at)
SELECT format('WS-LIN-%s', lpad(n::text, 2, '0')),
       format('Рабочее место Linux №%s', n),
       l.id, 'Astra Linux 1.7',
       ARRAY['Docker', 'GCC', 'Python 3', 'PostgreSQL'],
       now() - interval '180 days'
FROM generate_series(1, 20) AS n, locations l WHERE l.name = 'Класс Linux';

INSERT INTO equipment (inventory_number, name, location_id, os, software, created_at)
SELECT format('WS-CAD-%s', lpad(n::text, 2, '0')),
       format('Рабочая станция CAD/ERP №%s', n),
       l.id, 'Windows 10',
       ARRAY['SAP GUI', 'Компас-3D', 'ANSYS'],
       now() - interval '180 days'
FROM generate_series(1, 8) AS n, locations l WHERE l.name = 'Класс CAD/CAE/CAM/ERP';

INSERT INTO equipment (inventory_number, name, location_id, os, software, created_at)
SELECT format('WS-SPEC-%s', lpad(n::text, 2, '0')),
       format('Стенд специальных решений №%s', n),
       l.id, 'Astra Linux 1.7',
       ARRAY['Docker', 'Kubernetes', 'Grafana'],
       now() - interval '180 days'
FROM generate_series(1, 4) AS n, locations l WHERE l.name = 'Класс специальных решений';

INSERT INTO equipment (inventory_number, name, location_id, os, created_at)
SELECT v.inv, v.name, l.id, v.os, now() - interval '180 days'
FROM (VALUES
    ('ST-HIST-01', 'Экспонат: ЭВМ «Минск-32»',               'Лаборатория истории ВТ',           ''),
    ('ST-HIST-02', 'Экспонат: ПК «Электроника БК-0010»',     'Лаборатория истории ВТ',           ''),
    ('ST-HIST-03', 'Экспонат: рабочая станция 1990-х',       'Лаборатория истории ВТ',           'MS-DOS 6.22'),
    ('ST-REP-01',  'Диагностический стенд',                  'Ремонтно-техническая лаборатория', 'Astra Linux 1.7'),
    ('ST-REP-02',  'Паяльная станция и осциллограф',         'Ремонтно-техническая лаборатория', '')
) AS v(inv, name, loc, os)
JOIN locations l ON l.name = v.loc;

INSERT INTO tickets (equipment_id, kind_id, description, priority, status, resolution, created_at, closed_at)
SELECT e.id, k.id, v.description, v.priority, v.status, v.resolution,
       now() - v.age,
       CASE WHEN v.status = 'closed' THEN now() - v.age + interval '2 days' END
FROM (VALUES
    ('WS-WIN-03',  'Аппаратная',  'Не включается монитор',               'medium', 'new',         NULL, interval '1 day'),
    ('WS-CAD-02',  'Сетевая',     'Нет доступа к серверу SAP',           'high',   'new',         NULL, interval '3 hours'),
    ('WS-LIN-07',  'Программная', 'Не загружается ОС после обновления',  'high',   'in_progress', NULL, interval '2 days'),
    ('WS-WIN-12',  'Аппаратная',  'Перегрев и самопроизвольное выключение', 'medium', 'in_progress', NULL, interval '4 days'),
    ('WS-WIN-05',  'Аппаратная',  'Не работает блок питания',            'high',   'closed', 'Заменён блок питания',          interval '45 days'),
    ('WS-LIN-02',  'Программная', 'Не запускается Docker',               'medium', 'closed', 'Переустановлен Docker, исправлены права', interval '30 days'),
    ('WS-CAD-01',  'Сетевая',     'Не подключается к сети',              'low',    'closed', 'Заменён сетевой кабель',        interval '20 days')
) AS v(inv, kind, description, priority, status, resolution, age)
JOIN equipment e    ON e.inventory_number = v.inv
JOIN ticket_kinds k ON k.name = v.kind;

UPDATE equipment e
SET status = CASE t.status WHEN 'new' THEN 'needs_service' ELSE 'in_repair' END
FROM tickets t
WHERE t.equipment_id = e.id AND t.status <> 'closed';

UPDATE equipment SET status = 'decommissioned' WHERE inventory_number = 'WS-WIN-20';

INSERT INTO equipment_events (equipment_id, kind, comment, created_at)
SELECT id, 'commissioned', 'Ввод в эксплуатацию', created_at FROM equipment;

INSERT INTO equipment_events (equipment_id, ticket_id, kind, comment, created_at)
SELECT equipment_id, id, 'failure_reported', description, created_at FROM tickets;

INSERT INTO equipment_events (equipment_id, ticket_id, kind, comment, created_at)
SELECT equipment_id, id, 'repair_started', '', created_at + interval '2 hours'
FROM tickets WHERE status IN ('in_progress', 'closed');

INSERT INTO equipment_events (equipment_id, ticket_id, kind, comment, created_at)
SELECT equipment_id, id, 'repair_finished', resolution, closed_at
FROM tickets WHERE status = 'closed';

INSERT INTO equipment_events (equipment_id, kind, comment, created_at)
SELECT id, 'software_changed', 'Установлен Docker Desktop', now() - interval '60 days'
FROM equipment WHERE inventory_number = 'WS-WIN-01';

INSERT INTO equipment_events (equipment_id, kind, comment, created_at)
SELECT id, 'decommissioned', 'Списан: выработан ресурс', now() - interval '10 days'
FROM equipment WHERE inventory_number = 'WS-WIN-20';