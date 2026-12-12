# Account Model Fingerprinting

The account list's **Model Fingerprint Test** action works for OpenAI and Anthropic
accounts. It selects a local API key, a live upstream text model, a protocol, and a
supported reasoning effort. API-key and upstream accounts send buffered Chat
Completions / Messages JSON probes; OAuth, setup-token, Bedrock and Vertex
credentials use the `native` protocol, which samples through the account's own
connectivity-test transport (Codex Responses, Claude Messages) and therefore keeps
that account's real upstream identity. New tests collect three independent
responses without previous assistant turns. Credentials remain on the server.
Different accounts can run concurrently (up to four jobs per server process).
There is never more than one active fingerprint job for the same account,
including across server replicas. Closing the dialog does not stop the job.

## Attribution

The bundled scorer and candidate bank come from
[xqy2006/ModelTrace](https://github.com/xqy2006/ModelTrace), pinned at
`09a0ae5009d943aa6cb5dd3c914b83b7e70826ac` (MIT). The original license is in
`backend/internal/pkg/modeltrace/LICENSE`.

The server runs the upstream v6 JavaScript scorer in an embedded Go runtime and
uses the default operating point. Attribution requires the highest candidate
probability to reach 46% and to be at least 1.65 times the runner-up and 1.40
times the unknown probability. The result includes the candidate and family
probabilities, the unknown probability, and the decision. A golden test compares
these fields with upstream scores for GPT, Claude, mixed and synthetic samples.

The bank contains 22 GPT and Claude candidates, including GPT-6.2 Astra and Sol.
The list displays an explicit unidentified result when the evidence falls below
the attribution threshold. Details retain the candidate distribution and show
the reason. Legacy records keep their original scores. Do not automatically
change account model mappings, billing multipliers, or scheduling based on these
shares.

## Resource Limits

- Three valid samples with at most six attempts, using 308-342 integers per
  challenge. Each sample must meet upstream's
  `max(80, ceil(expected_count * 0.55))` threshold; all three must pass.
- API tests use OpenAI Chat Completions or Anthropic Messages JSON responses.
  Automatic detection starts with Chat Completions and switches on
  400/404/405/422 before the first valid sample. Authentication and rate-limit
  failures stop the job. Every actual attempt is logged.
- Output budgets are 4,096 tokens for default/low effort and 16,384 for higher
  effort. Each attempt has a 90-second timeout; jobs end before their ten-minute
  lease expires. A timed-out attempt cancels the request and ends the entire job
  with a timeout error, without retrying. Provider-side billing remains controlled
  by the upstream.
- No tools are offered. ModelTrace scoring runs locally with a 30-second limit,
  without another model call or a Node.js dependency at runtime.
- Uses the existing account-test credentials, proxy and transport. This consumes
  upstream account quota like a connectivity test and is not a user API-key usage
  request. No business prompts or user conversations are sampled.

## Storage And API

Admin-authenticated routes:

- `POST /api/v1/admin/accounts/:id/model-fingerprint`, body
  `{"api_key_id":"...","model_id":"...","protocol":"auto","reasoning_effort":"low"}`.
- `GET /api/v1/admin/accounts/:id/model-fingerprint` returns the latest snapshot,
  or `null` before the first test.

- `GET /api/v1/admin/accounts/:id/model-fingerprint/api-keys`: active keys owned by
  the administrator, with a platform-compatible group containing this account.
  Only key IDs and names are returned, never credential values.
- `GET /api/v1/admin/accounts/:id/model-fingerprint/models?api_key_id=...`: account
  models and efforts, after validating the selected key.
- `GET /api/v1/admin/accounts/:id/model-fingerprint/history?page=1&page_size=10`.
- `GET /api/v1/admin/accounts/:id/model-fingerprint/schedule`.
- `PUT /api/v1/admin/accounts/:id/model-fingerprint/schedule`, body with `enabled`
  and `options` containing the same fields as a manual test.

The selected local key controls access and identifies administrator usage records;
the upstream request still uses the tested account's credentials. Each sample
revalidates the key. Existing schedules without a valid key require selecting and
saving one before they can run again.

Successful account model sync stores the complete available model list and any
capabilities in `extra.upstream_model_catalog`, independently of capability
completeness. Ordinary discovery and fingerprint validation reuse this persisted
catalog across restarts. A first query without a catalog discovers and saves it;
concurrent first queries are coalesced within a service instance. Explicit model
sync refreshes it. Failed sync preserves the last catalog. Platform, account type
or credential changes invalidate it; model allowlist edits do not invalidate a
live catalog. A configured-model fallback is invalidated by mapping changes.
No database migration is required.

Migration `283_model_fingerprint_history.sql` adds history and schedule tables.
The account `extra.model_fingerprint` field still holds the latest result.
Raw prompts, generated sequences, and credentials are not stored in the result.
Claims are atomic and expire after ten minutes. A stopped server's expired job
is displayed as interrupted; tests are not automatically restarted or charged
again. Writes compare the job ID so an expired worker cannot replace a newer job.
Progress updates refresh the account cache without rebuilding scheduler buckets.

Schedules are enabled explicitly with `tests_per_day` (1-144) and a `time_window`
containing `start_hour`, `end_hour` (exclusive) and an IANA `timezone`. Daily tests
are evenly spaced within that window, beginning at its opening time. Slots are
rounded down to the minute; the window must allow at least one minute per test.
The existing minute scheduler dispatches them. Old schedules retain their hourly
cadence until saved. Missed slots are coalesced after restart.
Disabled/deleted/expired accounts and disabled/deleted/non-admin schedule owners
are not dispatched. Claiming the account lease, advancing the schedule and
inserting history share one database statement. Busy slots retry at the next tick.

New snapshots and history are visible for 24 hours from test start. Legacy snapshots
use their completion/lease timestamp. Expired history and fingerprint usage logs
are deleted in bounded batches every minute; list queries hide expired records
before cleanup. Ordinary usage records are not deleted.

Each probe writes the regular `usage_logs` table with `request_type=test`, the
administrator, account, model, effort, actual endpoint, duration, upstream tokens,
and `fingerprint:<job>:<attempt>` request ID. The dialog links to the normal
administrator usage page `/admin/usage/admin`, filtered by account and test type.
These calls consume upstream quota but do not debit a user's wallet or platform key.
Buffered JSON calls do not report a fabricated time-to-first-token.

Reproduce the bank import and golden fixtures from a checkout of the pinned commit:

```powershell
node frontend/scripts/sync-modeltrace.mjs <ModelTrace-checkout>
```
