# Patterns

## INT-7758 — OAuth account lookup for versioned resources

- `internal/testutil/acc/oauth_destinations.go`: preserve the existing `AccAssertOAuthDestination` resource-key lookup for ordinary OAuth destinations. For `zendesk_v2`, use a separate parameterized wrapper that resolves account-definition type `zendesk`; the resource registry key and account catalog type differ, and switching the shared lookup globally would break sibling destinations.
