DO $$
DECLARE
    start_day DATE := (date_trunc('day', now()) - INTERVAL '7 day')::date;
    end_day DATE := (date_trunc('day', now()) + INTERVAL '30 day')::date;
    day_iter DATE;
    part_name TEXT;
BEGIN
    day_iter := start_day;
    WHILE day_iter <= end_day LOOP
        part_name := format('metrics_timeseries_%s', to_char(day_iter, 'YYYYMMDD'));
        EXECUTE format(
            'CREATE TABLE IF NOT EXISTS %I PARTITION OF metrics_timeseries FOR VALUES FROM (%L) TO (%L);',
            part_name,
            day_iter::timestamptz,
            (day_iter + INTERVAL '1 day')::timestamptz
        );
        day_iter := (day_iter + INTERVAL '1 day')::date;
    END LOOP;
END
$$;

INSERT INTO policies(
    id,
    name,
    min_pqc_coverage_pct,
    max_failure_rate,
    fail_open,
    hybrid_canary_pct,
    priority_order,
    default_mode,
    fallback_mode,
    enforce_mode,
    created_by
)
VALUES(
    'default-policy-v1',
    'Enterprise PQC Baseline',
    70,
    0.05,
    false,
    15,
    ARRAY['Kyber1024', 'Kyber768', 'Kyber512'],
    'PQC-only',
    'Classical',
    '',
    'system'
)
ON CONFLICT (id) DO NOTHING;
