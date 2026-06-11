-- Seed test VAT history records used for local/demo flows without VIES.
INSERT INTO vat_audit_log (full_vat, entity_name, entity_address, is_valid, created_at, last_confirmed_at, raw_response)
VALUES
    ('LT000000001', 'TEST COMPANY LT ALPHA', 'Vilnius, Test g. 1', TRUE, '2025-01-15T09:00:00Z', '2025-01-20T10:00:00Z', '{"seed":true}'::jsonb),
    ('LT000000001', 'TEST COMPANY LT ALPHA GROUP', 'Vilnius, Test g. 1', TRUE, '2025-06-10T08:30:00Z', '2025-06-15T12:00:00Z', '{"seed":true}'::jsonb),
    ('LT000000001', 'TEST COMPANY LT ALPHA GROUP', 'Kaunas, Demo pr. 10', TRUE, '2026-02-01T07:00:00Z', '2026-02-05T11:00:00Z', '{"seed":true}'::jsonb),
    ('PL0000000001', 'TEST COMPANY PL BETA', 'Warsaw, Testowa 5', TRUE, '2025-02-12T09:10:00Z', '2025-02-14T09:10:00Z', '{"seed":true}'::jsonb),
    ('PL0000000001', 'TEST COMPANY PL BETA SP Z O O', 'Warsaw, Testowa 5', TRUE, '2025-09-01T06:40:00Z', '2025-09-10T08:00:00Z', '{"seed":true}'::jsonb),
    ('PL0000000001', 'TEST COMPANY PL BETA SP Z O O', 'Krakow, Przyklad 22', TRUE, '2026-03-18T07:20:00Z', '2026-03-19T10:10:00Z', '{"seed":true}'::jsonb);
