# Concerns

> Technical debt, TODOs, FIXMEs, security concerns, architectural issues.
> Append-only. Agent-authored sections may optionally carry an HTML-comment tag
> (e.g., `<!-- pr:<id> -->`) identifying the writer/PR/run; human-authored
> sections are conventionally left untouched by automated runs.
> Top-5-8 highest-signal items per category, not exhaustive.

## TODO and fixme density

- `cmd/generatetf/main.go::getAPIRetlSources` has a TODO noting the RETL SDK
  list call is not paginated yet, which can silently truncate large workspaces.
- No other strong TODO/FIXME cluster surfaced in the sampled provider code; the
  outstanding work is concentrated in the generator path.

## Security

- `rudderstack/provider.go::NewWithConfigureClientFunc` exposes
  `access_token` as a plain optional provider field without `Sensitive: true`,
  so users who set it in HCL risk persisting the secret in Terraform state.
- README and generated docs show the token in example provider blocks, which
  reinforces the HCL-as-secret-storage risk if copied verbatim.
- `cmd/generatetf/main.go::setupClient` reads the access token from
  `RUDDERSTACK_ACCESS_TOKEN`, which is the safer path; keep that preference
  visible in future docs and examples.
- Acceptance and bootstrap scripts consume API credentials from the environment;
  that is better than inline HCL, but it still warrants careful secret handling
  in CI logs and local shell history.

## Architectural smells

- `rudderstack/configs/registries.go::Registry.Register` panics on duplicate
  names, so a bad integration registration fails at init time instead of as a
  typed configuration error.
- `rudderstack/configs/validators.go::StringMatchesRegexp` and
  `::StringNotMatchesRegexp` also panic on invalid regex input, which makes
  bad validation constants a process-level failure.
- `resourceConnection.go::resourceConnectionUpdate` returns
  `could not create source` on update failure, which is a copy/paste error that
  weakens diagnostics.
- `resourceSource.go::resourceSourceImportState`,
  `resourceDestination.go::resourceDestinationImportState`, and
  `resourceConnection.go::resourceConnectionImportState` all report
  `could not import connection` even when importing a source or destination.
- `cmd/generatetf/generator/generator.go::GenerateTerraform` carries a large
  amount of integration-specific filtering logic, so the generator is tightly
  coupled to current resource semantics.

## RUD-2790 — Provider token not marked sensitive

- `rudderstack/provider.go` exposes `access_token` as an optional provider
  schema field but does not mark it `Sensitive: true`, so tokens entered in HCL
  can land in Terraform state and plan output.

## Stale code and deps

- No clearly stale dependency cluster surfaced in the sampled manifest files.
- The main stale-code signal is the pagination TODO in
  `cmd/generatetf/main.go::getAPIRetlSources`; that is a known functional gap,
  not just dead code.

## INT-6562 — Terraform Auto-Install 403 Blocks Validation Paths

- Full destination resource tests and docs generation can be environment-blocked when Terraform CLI auto-install fails with HTTP 403 before test/doc logic executes.
- In this failure mode, compile-only checks (for example `go test ./rudderstack/integrations/destinations -run '^$' -count=1`) can still validate build integrity, but they do not replace behavior/doc validation.

## INT-7014 — Customer.io docs regeneration scope

- Running `make docs` for a focused Customer.io update can also regenerate unrelated destination docs with sensitivity-marker changes (observed for ActiveCampaign `event_key`, Intercom `api_key`, Redis `ca_certificate`, and Redshift/S3/S3 Datalake `access_key_id`); keep only the intended Customer.io doc diff unless the broader sensitivity changes are in scope.

## RUD-3119 — Destination docs regeneration churn

- Running `make docs` while adding Spotify Pixel again regenerated unrelated destination docs for ActiveCampaign, Intercom, Redis, Redshift, S3, and S3 Datalake with sensitivity-marker-only changes; keep those unrelated doc diffs out of focused destination PRs unless explicitly in scope.

## INT-7142 — Singular gaps

- Singular `src/configurations/destinations/singular/db-config.json` currently omits `connectionMode` from `destConfig.web`, even though `supportedConnectionModes.web = ["cloud"]` and `schema.json` allows `connectionMode.web`; the Terraform provider includes `connection_mode.web` and this runtime no-op gap is tracked separately in `rudder-integrations-config`.
- Singular `match_id.unity` is deliberately sent in the nested API-validated shape (`match_id: { unity: ... }`); backend `getDestinationConfigForSource` later flattens `match_id[sourceType]` to the transformer's flat `Config.match_id` runtime value.

## SDK-7364 — Unrelated Google Sheets docs formatting

- `make docs` can reformat the embedded example in `docs/resources/destination_google_sheets.md` even when its schema and example have not changed; for focused destination updates, discard this whitespace-only diff and retain only in-scope resource docs.

## INT-7840 — HTTP v2 override block normalization

- Writes keep the difference between an explicitly empty override `query_params`/`path_params` ("clear inherited") and an omitted one ("inherit"), because `HTTPV2OverrideConfig` reads the raw config. Plans do not: SDKv2 diffs lists by element count and has no null, so `[]` and omitted both count as 0 and switching between them plans no change. The switch only reaches the API when another field changes in the same apply. Fixing it needs a different Terraform representation (e.g. an explicit `clear_*` flag) or the plugin framework.
