-- Inserts num_events events in chronological order (ids grow with created_at), spread evenly over
-- the num_days before end_ts. Every target_every-th event has target_type, the others cycle through
-- other types. Org and space guids stay empty, so only admins see these events.
CREATE PROCEDURE create_events_chronological(target_type VARCHAR(255), target_every INT, num_events INT, num_days INT, end_ts DATETIME(6))
BEGIN
    DECLARE step_us BIGINT DEFAULT FLOOR(num_days * 86400000000 / num_events);
    SET SESSION cte_max_recursion_depth = num_events;
    INSERT INTO events (guid, created_at, updated_at, timestamp, type, actor, actor_type, actee, actee_type, organization_guid, space_guid)
    WITH RECURSIVE seq (g) AS (SELECT 0 UNION ALL SELECT g + 1 FROM seq WHERE g + 1 < num_events)
    SELECT CONCAT('{{.Prefix}}-events-', s.g), s.ts, s.ts, s.ts,
           IF(MOD(s.g, target_every) = 0, target_type,
              ELT(MOD(s.g, 6) + 1, 'audit.app.start', 'audit.app.stop', 'audit.app.restage', 'audit.space.update',
                  'audit.service_instance.update', 'audit.route.update')),
           CONCAT('{{.Prefix}}-events-actor-', s.g), 'user', CONCAT('{{.Prefix}}-events-actee-', s.g), 'app', '', ''
    FROM (SELECT g, end_ts - INTERVAL num_days DAY + INTERVAL (g * step_us) MICROSECOND AS ts FROM seq) s
    ORDER BY s.g;
END;
