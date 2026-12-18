# Technical Refinement Spec — [INT-6494](https://linear.app/rudderstack/issue/INT-6494/terraform-provider-rudderstack-codegen-resolve-by-apitype-version)

Refinement of the original story. All decisions below were validated against the current codebase (`91b4919`) and rudder-iac `feat/rud-2864-destination-resource-handler-updated` (PR #625). Open items listed at the bottom.

## 1\. Type & wire format

* `ConfigMeta.Version` is `int` (aligns with `client.Destination.Version int` in rudder-iac).
* Wire sends `version: 1` (numeric, not string). Matches ` Destination.Version` `json:"version,omitempty"`.
* Backfill value across the existing fleet is `1` (int), not `"1"`.

## 2\. State schema — no `version` field

* The destination Terraform resource schema is **unchanged**. No `version` attribute is added to state.
* Version is encoded purely by the resource type name (`rudderstack_destination_braze` vs `rudderstack_destination_braze_v2`).
* `populateDestinationFromState` writes `destination.Version = cm.Version` on create/update (wire-only).
* `storeDestinationToState` does **not** read `destination.Version` back — there is no state field to write into.
* Rationale: adding any version field (Required / Optional / Computed) causes a one-time plan diff across the entire existing fleet on upgrade. The story's "behaviorally a no-op, no plan diff" guarantee only holds if the schema is untouched.
* Known gap (deferred to rollout milestone): if the backend ever migrates a v1 instance to v2 in place, the provider cannot detect it (no state field to diff). Out of scope here.

## 3\. Backfill strategy — explicit, all 47 destinations

* Every existing bare (suffix-less) `Destinations.Register` call site in `rudderstack/integrations/destinations/destination_*.go` is edited to set `Version: 1` on its `ConfigMeta` literal.
* 47 files touched (one registration per file).
* Sources and Accounts are **not** versioned in this story. Their `ConfigMeta.Version` stays at the zero value; their registries keep the current name-only uniqueness check.

## 4\. Registry guards

* `Destinations.Register` gains two new panic guards (sources/accounts unaffected):
  1. **Presence**: panic if `cm.Version == 0` — forces every destination registration to declare an explicit version.
  2. **Uniqueness on** `(apiType, version)`: panic if another entry with the same `(APIType, Version)` is already registered. Requires a secondary index in `Registry` keyed by `(apiType, version)`, scoped to the destinations registry.
* These guards replace the "ambiguous match" risk inside the codegen resolver: failures happen at provider init (loud, early) rather than at codegen lookup time (silent, late).

## 5\. `generatetf` codegen resolver — two functions

* `configMeta(entries, apiType)` — **unchanged**, first-match on `APIType`. Used by source and account callers (lines 59, 143 — sources; accounts have no codegen path).
* `configMetaByVersion(entries, apiType, version int)` — **new**, mandatory version filter. Used by destination callers (lines 67, 162). Signature: `func configMetaByVersion(entries map[string]configs.ConfigMeta, apiType string, version int) (string, *configs.ConfigMeta)`.
* `configMetaByVersion` matches strictly on `e.APIType == apiType && e.Version == version`. **No coercion of** `version == 0` — see §6.
* Destination call sites become `configMetaByVersion(destinationConfigs, dst.Type, dst.Version)`.
* When lookup fails, both `GenerateTerraform` and `GenerateImportScript` log a shared reason from `unsupportedDestinationReason`: unknown API type vs known API type with unsupported/absent version (lists sorted available versions). Import generation must not skip destinations silently.
* Source call sites stay `configMeta(sourceConfigs, src.Type)`.

## 6\. `absent version on the wire` — owned by [INT-6489](https://linear.app/rudderstack/issue/INT-6489/public-api-contract-version-on-rudder-api-dtos-migrate-proxy-and), not this story

* Q4 decision: this provider **relies on the backend (**[INT-6489](https://linear.app/rudderstack/issue/INT-6489/public-api-contract-version-on-rudder-api-dtos-migrate-proxy-and)**) to always send a real** `version` on every destination response.
* `configMetaByVersion` does **not** coerce `0 → 1`. If `dst.Version == 0`, no entry matches → the destination is skipped in codegen output.
* Consequence: the original story AC bullet *"absent* `version` *round-trips as v1"* and the corresponding test *"a* `null`*/absent version resolves to the v1 entry"* are **moved to** [INT-6489](https://linear.app/rudderstack/issue/INT-6489/public-api-contract-version-on-rudder-api-dtos-migrate-proxy-and) (backend concern: backfill `version: 1` on all existing records, default on create).
* This story's provider-side AC for absent version is replaced with: *"provider assumes backend always sends* `version`*; verified via mocked-API unit tests, gated on* [INT-6489](https://linear.app/rudderstack/issue/INT-6489/public-api-contract-version-on-rudder-api-dtos-migrate-proxy-and) *backend rollout for the live acceptance test."*

## 7\. Shared-base composition helper — scaffolding

* **Location**: `rudderstack/integrations/destinations/compose.go` (next to `common_config_meta.go`). Destinations-only for now.
* **Delta struct** (typed, compile-checked):

  ```go
  type Delta struct {
      Renamed           map[string]string          // old schema key -> new schema key
      Added             map[string]*schema.Schema   // new top-level schema fields
      Removed           []string                    // dropped schema keys
      AddedProperties   []c.ConfigProperty          // appended to Properties
      RemovedProperties []string                    // removed from Properties (by name)
  }
  ```
* **Helper signature**:

  ```go
  func ComposeConfigMeta(base c.ConfigMeta, delta Delta, version int) c.ConfigMeta
  ```
  * Clones `base.ConfigSchema` (shallow map copy) and `base.Properties` (slice copy). `SettingsSchema` / `Settings` are shared with base (destinations do not use them today; cloning them is out of scope).
  * Validates the full delta before mutation and panics with a deterministic message on invalid input (unknown Removed/Renamed/RemovedProperties keys, Removed/Renamed source overlap, chained renames, duplicate rename targets, collisions with retained or Added keys) — same class of fail-fast as `Destinations.Register`.
  * Applies `Renamed` from original base values in sorted old-key order (delete old key, insert under new key), then `Added`, then `Removed` (Removed applied before Renamed in the helper). Map iteration order must not affect the result.
  * Applies `AddedProperties` / `RemovedProperties` to the Properties slice.
  * Sets `result.Version = version`.
  * Returns `ConfigMeta` by value (matches `Registry.Register` signature).
* **Shallow-copy constraint (documented)**: `Renamed` / `Removed` operate by map-key delete+insert only. Callers must **not** mutate nested `*schema.Schema` fields in place — those pointers are shared with the base. Documented at the helper and enforced by the unit test (assert base unchanged after composing a v2).
* No real v2 destination is registered in this story. The helper exists + is unit-tested + sits ready for the rollout milestone.

## 8\. Dependency sequencing — rudder-iac SHA pin + split blockers

* `go.mod` currently pins `github.com/rudderlabs/rudder-iac v0.18.0`, which does **not** have `Destination.Version`. Confirmed by `git show v0.18.0:api/client/destinations.go`.
* The `Version` field lands in rudder-iac PR #625 (branch `feat/rud-2864-destination-resource-handler-updated`).
* **This story's PR pins rudder-iac to PR #625's merge SHA** via a pseudo-version: `go get github.com/rudderlabs/rudder-iac@<merge-sha> && go mod tidy` → `require github.com/rudderlabs/rudder-iac v0.18.1-0.<timestamp>-<sha12>`. Only valid after PR #625 **merges** (not while open — SHA must be reachable from a merged branch).
* [INT-6489](https://linear.app/rudderstack/issue/INT-6489/public-api-contract-version-on-rudder-api-dtos-migrate-proxy-and) is split into two blockers for this story:
  1. **Blocker A (rudder-iac client struct)**: PR #625 merge. Unblocks provider code + unit tests. This story can merge on this.
  2. **Blocker B (backend wire guarantee)**: backend always sends `version` on every destination response. Unblocks the live env-gated acceptance test (braze no-plan-diff). The acceptance test is written in this PR but skipped in CI until Blocker B is rolled out.
* Follow-up trivial PR (separate): once rudder-iac cuts a real tag, swap the pseudo-version → tag. No code change.

## 9\. Tests

| Test | File | Type | Gated on |
| -- | -- | -- | -- |
| `configMetaByVersion` resolution: v1, v2, mismatch → skip | `cmd/generatetf/generator/generator_version_test.go` (new) | Unit, table-driven | Blocker A |
| Existing `generator_test.go` destination fixtures bumped to `Version: 1` | `cmd/generatetf/generator/generator_test.go` | Unit (edit existing) | Blocker A |
| `populateDestinationFromState` sets `destination.Version = cm.Version` | `rudderstack/resource_destination_test.go` (new case) | Unit | Blocker A |
| `Destinations.Register` panics on `Version == 0` and on duplicate `(apiType, version)` | `rudderstack/configs/registries_test.go` (new cases) | Unit | Blocker A |
| `ComposeConfigMeta`: base + delta → expected ConfigMeta; base unchanged after; invalid deltas panic | `rudderstack/integrations/destinations/compose_test.go` (new) | Unit | Blocker A |
| `unsupportedDestinationReason` + skip logs in HCL/import generators | `cmd/generatetf/generator/generator_version_test.go` | Unit | Blocker A |
| Acc destination version check uses registered `ConfigMeta.Version` (exact) | `internal/testutil/acc/destinations.go` | Acceptance helper | Blocker B |
| Braze applies with `version: 1` in request body, no plan diff before/after provider upgrade | `rudderstack/resource_destination_test.go` | Acceptance, `RUDDERSTACK_ACCESS_TOKEN`-gated | Blocker B |

## 10\. Updated acceptance criteria

- [ ] `Version int` added to `ConfigMeta`; `populateDestinationFromState` sets `destination.Version = cm.Version` (depends on rudder-iac PR #625 / [INT-6489](https://linear.app/rudderstack/issue/INT-6489/public-api-contract-version-on-rudder-api-dtos-migrate-proxy-and) Blocker A).
- [ ] All 47 existing bare destination registrations carry `ConfigMeta.Version = 1`.
- [ ] `Destinations.Register` panics on `Version == 0` and on duplicate `(apiType, version)`.
- [ ] `generatetf` has a new `configMetaByVersion(entries, apiType, version int)`; destination callers thread `dst.Version`; source/account callers unchanged.
- [ ] `generatetf` `configMeta(entries, apiType)` (first-match) retained for sources.
- [ ] Shared-base composition helper `ComposeConfigMeta(base, delta, version)` available in `integrations/destinations/compose.go` with typed `Delta` struct; unit-tested.
- [ ] No `_vX` resource type / registry double-registration (deferred to rollout milestone).
- [ ] Destination resource schema unchanged — no `version` field in state.
- [ ] "absent `version` ⇒ v1" handling moved to [INT-6489](https://linear.app/rudderstack/issue/INT-6489/public-api-contract-version-on-rudder-api-dtos-migrate-proxy-and) (backend); this provider relies on backend always sending `version`.
- [ ] `go.mod` pinned to rudder-iac PR #625 merge SHA via pseudo-version.
- [ ] All unit tests above pass on Blocker A; env-gated acceptance test written and skipped until Blocker B.
- [ ] Existing single-version HCL (`rudderstack_destination_braze`) plans/applies with no diff.

## 11\. Out of scope (explicit)

* Sources and Accounts versioning.
* The actual `_v2` destination registration (e.g. `rudderstack_destination_braze_v2`) — deferred to rollout milestone.
* Registry double-registration of `<name>_v2` resource types.
* Backend-driven v1→v2 in-place migration detection.
* rudder-iac tag release (follow-up trivial PR swaps SHA → tag).
* Backfill verification mechanism (see Open items).

## 12\. Open items

* **Backfill verification** (deferred): how to prove none of the 47 `Version: 1` edits were missed — options were (a) a unit test iterating `configs.Destinations.Entries()` asserting `Version == 1` for all bare names, (b) PR review + grep, (c) a static check. Decision deferred. Recommend (a) as a cheap belt-and-suspenders test regardless of review.
* `common_config_meta.go` **interaction**: the existing consent-management helper returns `([]ConfigProperty, map[string]*schema.Schema})` fragments composed by callers into a `ConfigMeta`. It does not need to know about `Version` — callers set `Version` on the assembled `ConfigMeta`. To be confirmed during implementation that no `common_config_meta` caller breaks.
* **PR #625 merge target**: confirm it merges into a branch the provider can consume (main or a release branch) before pinning the SHA.

## 13\. Rollout framework — INT-7840

Decisions made before registering the first `_v2` resource, so every later version follows one pattern.

* **Definition guard (closes the §2 known gap).** `resourceDestinationRead` fails when the API returns a `type` or `version` other than the resource's `ConfigMeta.APIType` / `ConfigMeta.Version`. It applies to every destination, v1 included, and import inherits it through Read. A destination upgraded in the UI otherwise gets read through the old version's schema, losing fields, and the next update sends the old version back. Comparing the type also stops a destination ID of another type that happens to share the version number from being imported.
  * It returns an error and never clears the ID: clearing it would plan a create, i.e. a duplicate destination.
  * A response with no `type` (empty) or no `version` (0) is not compared, per §6.
  * If no resource exists yet for the remote version, `terraform state rm` is the way out; the error message says so.
* **Versioning adds no per-destination hooks; shared code stays destination-agnostic.** `resource_destination.go` must not branch on `APIType` or `Version`, apart from the temporary HTTP v2 exception below. A new version's schema quirks are handled at the integration level, inside its own `ConfigMeta`, with the existing mechanisms:
  * **Payload mapping** uses `Properties`, including custom `ConfigProperty` funcs.
  * **Cross-field rules** use the schema's `ConflictsWith`, `RequiredWith`, `ExactlyOneOf` and `AtLeastOneOf`. Value-dependent rules, such as "required when format is JSON", are left to the backend's API validation.
  * **Omitted vs explicitly empty.** `ConfigProperty` sees only state, where the SDK flattens both to an empty list. Prefer HCL that makes such a meaning explicit.
  * **The one exception is HTTP v2 `event_overrides`.** Upstream gives an explicitly empty `queryParams`/`pathParams` the meaning "clear inherited params", and an omitted one "inherit". To match upstream exactly, `populateDestinationFromState` calls `HTTPV2OverrideConfig` with `d.GetRawConfig()` for `HTTP` v2 only. It is documented at the call site and is temporary: remove it once the provider moves to terraform-plugin-framework, which keeps null and empty lists apart. Don't generalise it into a `ConfigMeta` hook, and don't add more destination branches without updating this section.
* **Standalone `ConfigMeta` vs `ComposeConfigMeta`.** Use `ComposeConfigMeta` only when the new version really is a delta of the old one. `Delta.RemovedProperties` matches on `ConfigProperty.Name`, which no v1 property sets yet, so dropping a v1 mapping requires naming it first. A redesigned definition (for example, HTTP v2 with account-based auth and event overrides) registers a standalone `ConfigMeta` with `Version: 2`.
* **Upgrade documentation.** No automatic v1→v2 state move exists: Terraform Plugin SDK v2 can't move state across resource types. Each `_vN` resource's docs carry an "Upgrading from `rudderstack_destination_<name>`" section with these steps:
  1. Upgrade the destination to the new version in the RudderStack UI. From this point the v1 resource fails to refresh with the guard error above.
  2. Run `terraform state rm` on the v1 resource. This does not delete the remote destination.
  3. Replace the HCL with the `_vN` resource and run `terraform import` with the same destination ID.
  4. Run `terraform plan` and expect no changes.