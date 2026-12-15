# Conventions

## INT-7758 — Zendesk v2 schema semantics

- Keep Zendesk v2 `source_name` optional and map it with `c.Simple` and `c.SkipZeroValue`; the console's `Rudder` default is not applied by the Public API, so Terraform must not inject it. Validate literal names at 0–100 characters or allow the `{{ ... || ... }}` dynamic form, while explicitly rejecting the discontinued `env.` prefix even when it matches the literal length rule.
- Zendesk v2 `connection_mode` is optional and cloud-only for all 13 supported source types. Use `GetCommonConfigMeta` for consent rather than exposing separate OneTrust/Ketch fields.
