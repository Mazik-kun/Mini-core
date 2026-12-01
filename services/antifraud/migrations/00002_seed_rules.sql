-- +goose Up
INSERT INTO rules (id, name, enabled, params) VALUES
    ('11111111-1111-1111-1111-111111111111', 'single_limit',  true, '{"max_amount": 10000000}'),
    ('22222222-2222-2222-2222-222222222222', 'velocity',      true, '{"max_count": 5, "window_sec": 60}'),
    ('33333333-3333-3333-3333-333333333333', 'daily_limit', true, '{"max_amount": 1500000}'),
    ('44444444-4444-4444-4444-444444444444', 'self_transfer', true, '{}')
ON CONFLICT (name) DO NOTHING;

-- +goose Down
DELETE FROM rules WHERE name IN ('single_limit','velocity','daily_limit','self_transfer');