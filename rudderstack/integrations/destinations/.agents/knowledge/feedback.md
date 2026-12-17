# Feedback

## SDK-7364 — Google Ads URL validation diagnostics

- For Google Ads `sdk_base_url`, make invalid URL format errors human-readable rather than exposing the upstream API regex. Preserve the separate 500-Unicode-code-point limit diagnostic and API-matching format validation.
