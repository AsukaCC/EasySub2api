# Standalone Codex fingerprint settings

OpenAI OAuth accounts use `extra.codex_fingerprint_mode` on the regular account
create and update endpoints. The independent selector supports `off` (default),
`device`, `session`, and `full`. The server owns the per-account seed.

The account protection panel, diagnostic presets and `/anti-degrade` routes
have been retired. Migration 293 keeps the current fingerprint selection, seed,
proxy and concurrency. It restores TLS settings from the saved pre-preset
snapshot where available and preserves effective request integrity checks.
The model attribution testing schedule is independent of these settings.

## Outbound Identity

The default Codex UA/originator is `codex_exec` with the Windows exec fingerprint. Valid explicit client identities
remain supported. Stable and prerelease versions share format and minimum-version
validation. The compiled fallback remains 0.157.1.

`codex_allow_prerelease_version` and
`disable_codex_originator_normalization` are deprecated compatibility keys and
have no runtime effect. `disable_codex_identity_enforcement` remains independent.

OAuth session/device metadata is scoped to the upstream credential namespace,
not the downstream API key. Identical client identifiers on the same upstream
account therefore produce identical projected identifiers across API keys.
Local authorization and scheduler cache scoping are unchanged. Credential shadows
resolve their identity source from the parent account.

Installation headers are no longer independently filled from raw device_id.
Identity projection and enabled convergence modes own their final values.
HTTP identity completion may add `responses=experimental`; compatibility
bridges omit originator, while WebSocket negotiation retains its own Beta token.

Deployment changes upstream identifiers. Existing upstream conversations and
connections may require a new session; do not clear persistent caches or volumes
as a deployment shortcut.
