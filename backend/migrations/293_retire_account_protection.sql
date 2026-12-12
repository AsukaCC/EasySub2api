-- Keep the current Codex selection, seed, proxy and concurrency. Only restore
-- TLS keys captured by the old preset. JSON null means the key was absent.
WITH retired AS (
    UPDATE accounts a
    SET extra = (a.extra - ARRAY['anti_degrade', 'anti_degradation', 'protection_scope'])
        - CASE WHEN a.extra #>> '{anti_degrade,enabled}' = 'true' THEN
              ARRAY(SELECT k FROM unnest(ARRAY['enable_tls_fingerprint','tls_fingerprint_profile_id','tls_fingerprint_builtin']) k
                    WHERE (a.extra #> '{anti_degrade,prev}') ? k)
          ELSE ARRAY[]::text[] END
        || CASE WHEN a.extra #>> '{anti_degrade,enabled}' = 'true' THEN
              jsonb_strip_nulls(jsonb_build_object(
                  'enable_tls_fingerprint', a.extra #> '{anti_degrade,prev,enable_tls_fingerprint}',
                  'tls_fingerprint_profile_id', a.extra #> '{anti_degrade,prev,tls_fingerprint_profile_id}',
                  'tls_fingerprint_builtin', a.extra #> '{anti_degrade,prev,tls_fingerprint_builtin}'))
           ELSE '{}'::jsonb END
        -- Keep previously effective integrity checks independent of the removed presets.
        || CASE
           WHEN a.platform <> 'openai' OR a.extra->>'request_integrity_mode' IS NOT NULL THEN '{}'::jsonb
           WHEN a.extra #>> '{anti_degrade,enabled}' = 'true' AND a.extra #>> '{anti_degrade,mode}' = 'mode1'
                AND a.extra #>> '{anti_degrade,policy_version}' IN ('2','3') THEN '{"request_integrity_mode":"enforce"}'::jsonb
           WHEN a.type IN ('oauth','setup-token') AND coalesce(a.extra->>'anti_degradation', a.extra #>> '{anti_degrade,enabled}') = 'true'
                THEN '{"request_integrity_mode":"observe"}'::jsonb
           ELSE '{}'::jsonb END,
        updated_at = NOW()
    WHERE a.deleted_at IS NULL AND a.extra ?| ARRAY['anti_degrade','anti_degradation','protection_scope']
    RETURNING a.id
)
INSERT INTO scheduler_outbox (event_type, account_id)
SELECT 'account_changed', id FROM retired;
