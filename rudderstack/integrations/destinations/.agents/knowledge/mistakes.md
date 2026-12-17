# Mistakes

## SDK-7364 — PostHog integrity-removal fixture drift

- `TestAccDestinationPosthogScriptIntegrityRemoval` initially used a minimal `connection_mode { web = "device" }` fixture, but live E2E's post-apply plan removed `use_native_sdk { web = true }` and added empty `property_blacklist`/`xhr_headers` lists. PostHog API defaults and readback depend on web connection mode; base integrity-removal acceptance coverage on the known drift-free `posthogTestConfigs[0].TerraformCreate` (iOS Swift cloud) instead of introducing a minimal web-device fixture.
