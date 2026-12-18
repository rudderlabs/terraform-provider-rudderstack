# Conventions

> Coding conventions and naming schemes - things a linter can't catch.
> Append-only. Agent-authored sections may optionally carry an HTML-comment tag
> (e.g., `<!-- pr:<id> -->`) identifying the writer/PR/run; human-authored
> sections are conventionally left untouched by automated runs.

## Naming and layout

- Provider resource names are `rudderstack_<kind>_<integration>`; the resource
  registry derives these from `configs.Sources.Entries()` and
  `configs.Destinations.Entries()`.
- Terraform-facing fields use `snake_case`, while API payload fields stay in
  the config metadata layer and are translated through `ConfigProperty`.
- Integration definitions live in `rudderstack/integrations/sources` and
  `.../destinations`; the package-level `init()` pattern is intentional and is
  what makes the blank import in `rudderstack/integrations/integrations.go`
  work.
- Generated documentation lives in `docs/resources/` and the source templates in
  `templates/resources/`; `make docs` is the expected regeneration path.
- Acceptance tests are named `TestAcc*` and are grouped by resource type in
  `rudderstack/integrations/{sources,destinations,connections}`.

## Provider behavior

- The provider keeps `created_at` and `updated_at` as RFC3339 strings in state.
- Provider configuration is environment-aware: `api_url` and `access_token`
  read from `RUDDERSTACK_API_URL` and `RUDDERSTACK_ACCESS_TOKEN` when unset.
- `configureClient` strips a trailing `/v2` from the base URL for backwards
  compatibility with older user configurations.
- Release versioning is synchronized across `Makefile`, `rudderstack/provider.go`,
  `examples/main.tf`, and the generated docs via release-please.

## INT-6565 — Confluent Cloud config shape

- Treat Confluent Cloud as a distinct destination schema, not a thin alias of
  generic Kafka: map only `bootstrapServer`, `topic`, `apiKey`, `apiSecret`,
  `connectionMode.<source>`, and `consentManagement`.
- Do not carry generic Kafka fields into the Confluent Cloud destination shape;
  `hostName`, `port`, SASL, SSL, Avro, SSH, and multi-topic mappings are outside
  the intended `CONFLUENT_CLOUD` Terraform/API contract.
- Terraform fields `api_key` and `api_secret` are credentials for Confluent
  Cloud and should remain marked `Sensitive: true`, matching the integration
  config's `apiKey` and `apiSecret` secret-key semantics.

## INT-6562 — Additive Snowflake Parity for Backward Compatibility

- For Snowflake destination parity changes, prefer additive schema/mapping updates so existing configurations keep working.
- Handle OneTrust/Ketch consent solely through the unified `consent_management` block (via `GetCommonConfigMeta`). Do **not** add standalone `one_trust_cookie_categories` / `ketch_consent_purposes` blocks for Snowflake even when those keys appear in the upstream destination schema — the unified block already covers those providers, and standalone blocks would diverge from how every other destination handles consent.

## INT-6707 — HubSpot legacy API key compatibility

- HubSpot no longer supports new `legacyApiKey` authorization, so Terraform should rely on `access_token` for supported configuration and should not expose `authorization_type` as a normal configurable field; keep only compatibility handling needed for legacy API/state payloads.
- If legacy authorization is still encountered in Terraform/API compatibility paths, reject `authorization_type = "legacyApiKey"` while leaving the `api_key` field Optional+Sensitive and mapped with `c.Simple("apiKey", "api_key", c.SkipZeroValue)`.
- Keeping the `api_key` state/API mapping preserves decode/import behavior for legacy remote HubSpot destinations that still contain `apiKey`, avoiding noisy diffs or state breakage during migration.

## INT-7014 — Customer.io v2 mapping ownership

- Keep Customer.io `user_id_identifier_type` optional in the Terraform provider even when `api_version = "v2"`; the conditional requirement belongs to the `rudder-integrations-config` schema, while transformer retains an unset-value fallback for safety.
- Avoid adding destination-specific Terraform `CustomizeDiff` validation for the Customer.io v2/userIdIdentifierType dependency unless provider-level enforcement is explicitly requested.
- Document Customer.io `api_version` and `user_id_identifier_type` as cloud-mode delivery settings only; do not imply they affect Customer.io SDK/device-mode behavior.

## INT-7071 — Customer.io api_version default migration

- Customer.io `api_version` is an Optional Terraform field with a schema default; flipping that default changes omitted HCL to plan/apply `apiVersion = "v2"`, while remote `apiVersion` is still read back into state through the normal `resourceDestinationRead` → `storeDestinationToState` → `ConfigMeta.APIToState` mapping.
- Keep the Customer.io `apiVersion` mapping on the normal `c.Simple("apiVersion", "api_version")` path; do not add Customer.io-specific `ConfigProperty` helpers or state-aware default injection unless a future task explicitly requests a broader lifecycle migration.
- Existing Customer.io destinations that should remain on legacy behavior need `api_version = "v1"` pinned in HCL if their configuration omits the field; do not switch to `Optional+Computed` or a custom read-time default just to suppress this planned default change unless a broader lifecycle migration is explicitly requested.

## RUD-3119 — Spotify Pixel web-only surface

- Spotify Pixel exposes a Terraform `connection_mode` block for web, validated to the sole supported value `device`; omitting the block leaves `connectionMode` absent from the API payload, while setting it explicitly sends device mode.
- Use `GetCommonConfigMeta([]string{"web"})` for Spotify Pixel so the generated consent surface is limited to `consent_management.web`.

## INT-7142 — Singular credential sensitivity

- Singular destination `api_key` and `api_secret` intentionally remain non-Sensitive in Terraform because upstream `src/configurations/destinations/singular/db-config.json` has `secretKeys: []`; this follows the RUD-3119 convention that provider sensitivity comes from db-config secretKeys, not credential-like field names alone.

## RUD-3127 — Reddit destination reconciliation

- Reddit intentionally exposes `events_mapping` even though upstream currently lists `eventsMapping` only in db-config/ui-config and omits it from `schema.json`; the approved provider contract treats that mismatch as an explicit exception because the transformer consumes the field.
- Reddit omits the plain `useNativeSDK` field because it is schema-only and absent from every upstream `destConfig` list. Its `version` and `hash_data` fields remain Optional-with-Default despite appearing in the upstream required list, so Terraform supplies valid API values without combining incompatible Required and Default schema flags.
- Reddit Pixel keeps `use_native_sdk.web` mapped with plain `c.Simple`, preserving an explicit `false`, because upstream schema and destination config both define that source-scoped field. Its `advertiser_id` is length-validated only, while event-mapping `from` values retain the `{{ ... || ... }}` dynamic form without discontinued `env.` support.
- Reddit Pixel event-filter list elements intentionally follow the Spotify Pixel discriminator/`ExactlyOneOf` pattern without additional per-element validators.

## INT-7189 — Google Ads connection mode semantics

- Google Ads keeps `use_native_sdk` unchanged and adds `connection_mode.web` as an independent Optional field constrained to `device`; map it with `c.Simple("connectionMode.web", "connection_mode.0.web", c.SkipZeroValue)`.
- Do not infer the upstream UI's device-mode default in Terraform with `Default`, `Computed`, or `SimpleWithDefault`. Omitting `connection_mode` must leave `connectionMode` absent from the API payload, matching Spotify Pixel and the provider-wide connection-mode convention.

## SDK-7364 — Script integrity and Google Ads URL validation

- Google Ads `sdk_base_url` follows the upstream `googleads` `sdkBaseUrl` URL/dynamic/empty alternatives with an anchored RE2-compatible pattern and a separate 500-character limit. Do not copy GA4's loose unanchored URL pattern or ngrok exclusion; the upstream lookahead for length cannot compile in Go's RE2.
- The six integrity keys and Google Ads `sdk_base_url` use `clearableStringProperty` rather than `c.Simple(..., c.SkipZeroValue)`: merge-update API calls require explicit `""` for unset/removed values (GTM `serverUrlIntegrity` and PostHog `yourInstanceIntegrity` use `{ "web": "" }`). Ignore empty API values on read so Terraform treats them as unset; nonempty values still round-trip. GTM/PostHog suppress the absent-versus-empty web block diff only when neither side contains a hash, preserving actual changes.
- Share the dashboard's SRI rule across destination schemas via `rudderstack/integrations/destinations/script_integrity.go::validateScriptIntegrity`, passing each leaf's full Terraform field name (including `.web`) for plan-time, field-qualified diagnostics: allow empty or one to five distinct `sha384-` hashes of 64 base64 characters separated by exactly one space. Duplicates cause drift because the dashboard drops them on save.
- Google Ads `sdk_base_url`'s 500-character limit follows the API's Unicode code-point count (Go runes), not UTF-16 code units. GA4's `sdk_base_url` example should be a base domain because GA4 appends `/gtag/js`.

## INT-7840 — HTTP v2 resource contract

- Keep `http_v2` separate from the existing v1 `http` registry entry: HTTP v2 uses the current upstream v2 config schema, not a composition of the v1 metadata. Its API type is still `HTTP` but its definition version is 2; exclude legacy credential fields and use `rudder_account_id` when `authentication_enabled` is true. Reuse only v1's `api_url` validator.
- Require explicit `method`, `format`, `request_body_template`, `supported_message_types`, and `authentication_enabled`; do not copy UI-only defaults into Terraform. Value-dependent rules (`rudder_account_id` when authentication is enabled, `max_batch_size` for JSON/XML only, at least one setting per override) are enforced by the backend's schema validation, not a provider-side CustomizeDiff.
- HTTP v2 has no consent special case: OneTrust/Ketch go through `consent_management` like every other destination. The backend rewrites standalone `oneTrustCookieCategories`/`ketchConsentPurposes` into `consentManagement` on save, so exposing them causes perpetual plan drift.
- HTTP v2 `headers` are not `Sensitive`: upstream `secretKeys` omits them and the API returns them, so restoring them from state would hide remote edits. `from` and `path` are Required because the backend rejects items without them, and `rudder_account_id` accepts `""` like upstream `^.{0,100}$` (the UI stores it when authentication is off).
- Represent `event_overrides` as repeated blocks with optional nested fields; preserve JSONata templates as strings without provider-side validation. Upstream treats an explicitly empty override `queryParams`/`pathParams` as "clear inherited" and an omitted one as "inherit". Only raw config tells them apart, and `resource_destination.go` must not branch on a destination (spec §13), so omitted override lists are sent as `[]`. Empty override strings are dropped by the HTTP v2 `eventOverrides` property (`withoutEmptyOverrideStrings`) because the API rejects `""` for `requestBodyTemplate`/`maxBatchSize`.

## INT-7840 — Destination definition versions

- Keep `rudderstack/resource_destination.go` free of `cm.APIType` or `cm.Version` branches (HTTP v2's raw-config override read is the one documented exception), and don't add per-destination hooks to it. A versioned destination's schema quirks stay in its own `ConfigMeta`: `Properties` for payload mapping, schema `ConflictsWith`/`RequiredWith`/`ExactlyOneOf`/`AtLeastOneOf` for cross-field rules, and backend validation for value-dependent rules. See `.specs/terraform-provider-destination-version-support.md` §13.
- `resourceDestinationRead` rejects a remote `type`/`version` that differs from `ConfigMeta.APIType`/`Version` (empty/0 are skipped), for every destination; import inherits it, so no per-destination import check is needed. The shared mock in `internal/testutil/cm/destinations.go` echoes `cm.Version` so every destination unit test exercises the guard with a real version; hand-written fakes must return the matching values or leave them empty.
