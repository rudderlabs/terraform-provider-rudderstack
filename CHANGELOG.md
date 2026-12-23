# Changelog

## [5.3.0](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v5.2.1...v5.3.0) (2026-12-23)


### Features

* add customerio_audience version 2 resource (DEX-1330) ([#376](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/376)) ([b748771](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/b748771eab7530f90d67eac68da9926232ba8838))
* add Zendesk v2 Terraform destination resource ([#367](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/367)) ([59edbd3](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/59edbd355f4bdcb02fa63c6dbbda54968cfde081))


### Documentation

* **customerio_audience:** account and upgrade notes for the v2 resource (DEX-1330) ([#378](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/378)) ([d056cab](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/d056cabe8726e92985bca340d80ea94dda07d046))
* **customerio_audience:** say how to create the v2 account and how to upgrade (DEX-1330) ([d056cab](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/d056cabe8726e92985bca340d80ea94dda07d046))

## [5.2.1](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v5.2.0...v5.2.1) (2026-12-18)


### Bug Fixes

* keep omitted HTTP v2 override params inheriting ([#374](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/374)) ([cfba630](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/cfba63063aed754452017fd0ea4452174bf5b7ef))

## [5.2.0](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v5.1.0...v5.2.0) (2026-12-18)


### Features

* add HTTP v2 Terraform destination resource ([#365](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/365)) ([9ed14f6](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/9ed14f661e45300b0e86980158d904866e539b27))
* add optional sri hashes for destination script urls ([#368](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/368)) ([7b8cbe6](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/7b8cbe6351cb60a8628110e1f54b351cca2eeacb))
* **webhook:** add optional config block to webhook source ([#369](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/369)) ([d63b06e](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/d63b06ee4d543a9d08c6ef6e77704d63f6a41973))


### Bug Fixes

* map ga4 extend_page_view_params to its web key ([#372](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/372)) ([5ff730c](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/5ff730c054b28ef7c7881f762c45ea19b5554934))


### Reverts

* remove HTTP v2 specific branch from shared destination code ([#373](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/373)) ([d1f28c1](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/d1f28c15ca5e383f33e32a92f8993a8bdc469788))


### Miscellaneous

* **qualtrics:** use a zone ID as the sample project ID ([#371](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/371)) ([65808d0](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/65808d00baf89358a1f624b6a620079f4c72f62e))

## [5.1.0](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v5.0.3...v5.1.0) (2026-12-03)


### Features

* **customerio:** support web device SDK v2 in Terraform ([#363](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/363)) ([a9ca7d1](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/a9ca7d1b4722f820063fd8f86ca67efe0a319ae2))


### Bug Fixes

* send false for intercom update_last_request_at and salesforce map_properties ([#364](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/364)) ([0af37bf](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/0af37bfc433ef179bca0152cc25f9e31edd3ae4c))


### Miscellaneous

* run all e2e suites when go.mod changes ([#359](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/359)) ([cd2d8d6](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/cd2d8d63c459ede9ece43b379e55e3ce0fd55254))

## [5.0.3](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v5.0.2...v5.0.3) (2026-11-16)


### Bug Fixes

* retry rate-limited API requests by upgrading rudder-iac to v1.1.0 ([#357](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/357)) ([cd14709](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/cd147092bd0102b4ccfe516ee7988b192cfe0bf5))

## [5.0.2](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v5.0.1...v5.0.2) (2026-10-28)


### Bug Fixes

* **build:** skip windows/arm, which Go 1.27 no longer supports ([#354](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/354)) ([aa67934](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/aa67934f5ab8e872b2dd2c049f156a9793094f14))

## [5.0.1](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v5.0.0...v5.0.1) (2026-10-28)


### Bug Fixes

* **deps:** build with Go 1.27.3 to reject the compromised eMudhra intermediates ([#352](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/352)) ([c98224f](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/c98224f3f5f01825635c1f0ebda07c72e06648ac))

## [5.0.0](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v4.17.0...v5.0.0) (2026-10-08)


### ⚠ BREAKING CHANGES

* HCL still setting any of these attributes now fails at plan time with "An argument named ... is not expected here". No data-plane behaviour changes, since the keys were never stored or read. Remove the attributes from your configuration.
* event_key_map is now a required property on rudderstack_destination_google_sheets. Configurations omitting it were already failing at apply with a 400; they now fail at plan with a clear required-argument error. Add an event_key_map block.
* changing allow_users_context_traits on rudderstack_destination_snowflake_streaming now destroys and recreates the destination, which assigns a new destination ID and requires any connection pointing at it to be re-pointed. Previously such a change produced a plan that always failed to apply.

### Features

* remove dead config keys from five destinations ([#337](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/337)) ([68e5b45](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/68e5b45e7c63ba2cfa86a68fbc6894c20da3db0d))


### Bug Fixes

* **adjust:** write partnerParamsKeys, not partnerParamKeys ([#335](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/335)) ([3a2b860](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/3a2b86008db428fb8e5048e26899e12c2c89ecdf))
* align e2e inputs and posthog/iterable keys with config-backend ([#347](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/347)) ([5f1f6a3](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/5f1f6a3b523a426c4bc30ef19de77023b0353e06))
* **ci:** select destination e2e tests by exact name ([#336](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/336)) ([8681e6f](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/8681e6f7a1e2022a4a1523fafb9b4a5bf5eb08ff))
* force replacement on snowflake_streaming immutable fields ([#339](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/339)) ([55187a4](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/55187a451990cc708ca3654958d2525e5619f65a))
* require event_key_map on google_sheets ([#338](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/338)) ([a9dc4bd](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/a9dc4bdbfde1370b3a934b5fc13e2d0c563bb734))

## [4.17.0](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v4.16.0...v4.17.0) (2026-09-29)


### Features

* add connection mode support to Google Ads destination ([#342](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/342)) ([f0f0b79](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/f0f0b79dd24a8a82dc236b2488eae9ad57165289))


### Miscellaneous

* **google_ads:** set connection mode alongside native SDK in e2e update ([#344](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/344)) ([5c62eed](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/5c62eeddc06157fceba312d9b539cbed5a9bf786))

## [4.16.0](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v4.15.0...v4.16.0) (2026-09-22)


### Features

* **destinations:** add Reddit integrations ([#340](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/340)) ([4744be9](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/4744be971a77f3db688bdf643c0414d4f9a7c45d))


### Miscellaneous

* **e2e:** resolve OAuth destination accounts at runtime ([#341](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/341)) ([9e9d26b](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/9e9d26b847c09dfc9a79e3fd2d19113962021579))
* strengthen onboard-integration skill and log E2E CRUD configs ([#333](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/333)) ([ae03ddc](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/ae03ddc6dba61b66ae2a31a334994719e03fbdaa))

## [4.15.0](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v4.14.0...v4.15.0) (2026-09-16)


### Features

* add Singular and impact.com destination resources ([#331](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/331)) ([82f8d59](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/82f8d592b215b29b62f21602e2fe05b3f67437fe))

## [4.14.0](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v4.13.1...v4.14.0) (2026-09-11)


### Features

* add spotify pixel destination resource ([#328](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/328)) ([e7a216c](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/e7a216ca9614bdf03d7774ccd4a9d53d26faa11b))

## [4.13.1](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v4.13.0...v4.13.1) (2026-09-09)


### Bug Fixes

* **customerio:** default api version to v2 ([#325](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/325)) ([227176b](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/227176b2988543c7b0c26daf7e3bc03753662a25))

## [4.13.0](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v4.12.0...v4.13.0) (2026-08-28)


### Features

* **destinations:** add offline conversions destinations ([#316](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/316)) ([d520068](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/d5200684d1e8011bbb2a8a3b515a2f963b002ca0))
* expose customerio connection mode config ([#317](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/317)) ([655b6b9](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/655b6b9d90468c13db477a099025d53a26551b20))

## [4.12.0](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v4.11.0...v4.12.0) (2026-08-24)


### Features

* **retl:** support Customer.io event object syncs ([#302](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/302)) ([875841a](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/875841add11efef6102d11f85ed3d370304b0faf))


### Bug Fixes

* handle backend secret redaction (destination read + e2e verify) ([#301](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/301)) ([b9cd742](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/b9cd7425e03378b6d9fdcb2baaa958f4cf7ceb54))
* remove HubSpot legacy API-key auth option ([#312](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/312)) ([c893f62](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/c893f62ac154b7ae2ce1f265ed90fd164dbebf99))


### Miscellaneous

* **deps:** bump google.golang.org/grpc ([35b97ea](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/35b97ea28a10998aec8fc1c769efb4d7cb8a78d6))
* **deps:** bump google.golang.org/grpc from 1.80.0 to 1.82.1 in the go_modules group across 1 directory ([#224](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/224)) ([35b97ea](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/35b97ea28a10998aec8fc1c769efb4d7cb8a78d6))
* **deps:** bump the actions group across 1 directory with 5 updates ([#280](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/280)) ([592b7a1](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/592b7a171a302aa2d5816bcf7bf21ad520cb9393))
* upgrade rudder-iac to v0.22.0 ([#299](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/299)) ([672fa72](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/672fa72b9a092d5591eee6c107d282f8dbc164c1))

## [4.11.0](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v4.10.0...v4.11.0) (2026-07-30)


### Features

* add Amplitude Browser SDK v2 auto_capture fields ([6859a48](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/6859a4871eb16d9df047d0032388f8248a5a4608))
* **amplitude:** add Browser SDK v2 auto_capture fields ([#298](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/298)) ([6859a48](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/6859a4871eb16d9df047d0032388f8248a5a4608))
* **amplitude:** default sdk_version to browser sdk v2 ([#294](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/294)) ([5024fa0](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/5024fa0438952838a0c2dc931b2c8320ff3ab9bb))
* destination version scaffolding for ConfigMeta and generatetf (INT-6494) ([#289](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/289)) ([6f0a77f](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/6f0a77fdc232f5ccc7f5c267c1f6c72b77c2e16b))

## [4.10.0](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v4.9.0...v4.10.0) (2026-07-10)


### Features

* add missing source type support in destinations ([#292](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/292)) ([9fd66af](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/9fd66af65ec790d2305319ae993ee2907ed71626))

## [4.9.0](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v4.8.0...v4.9.0) (2026-07-07)


### Features

* add Confluent Cloud destination support ([#268](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/268)) ([ff157c8](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/ff157c853fe4d7ef3bf0049d8ddd0971dd00df6f))
* require non-empty consents in consent management schema [SDK-4965] ([#276](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/276)) ([3b37744](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/3b37744009f759d23f7c9984152018f464509d50))


### Miscellaneous

* **e2e:** BigQuery → Customer.io Audience smoke + per-scenario harness refactor ([#288](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/288)) ([fd048e3](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/fd048e36e0b7b42cc0b387ee778fdcd2cba84c40))

## [4.8.0](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v4.7.0...v4.8.0) (2026-06-25)


### Features

* **retl:** add rudderstack_retl_connection_customerio resource ([#275](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/275)) ([a779a18](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/a779a18ae74bb745869ace65bf30b68f9244304f))


### Bug Fixes

* **accounts:** BigQuery account uses options.project, not projectId ([c4834ca](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/c4834ca6932613b3c4abed6db16ce49e7dd927cc))


### Miscellaneous

* retl-bq-account support ([#277](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/277)) ([c4834ca](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/c4834ca6932613b3c4abed6db16ce49e7dd927cc))

## [4.7.0](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v4.6.0...v4.7.0) (2026-06-17)


### Features

* align snowflake destination schema with config parity ([#267](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/267)) ([1060519](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/1060519cc5352767d6a6a339f3c829cd705f818d))

## [4.6.0](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v4.5.1...v4.6.0) (2026-06-12)


### Features

* add Amplitude sdk_version selector ([#257](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/257)) ([558dec6](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/558dec6ea701f9226ed82b83b1fce812229da922))
* validate duplicate consent providers in plan diff ([#254](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/254)) ([ed5229a](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/ed5229aec6bcd98630a2010b0e0f53acca70794a))


### Miscellaneous

* upgrade vulnerabilities ([#252](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/252)) ([2253c38](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/2253c38361204eb590c18a2d556a5816b1831d93))


### Documentation

* **e2e:** add operational guide for E2E test suite ([#250](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/250)) ([f72d00d](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/f72d00d70b6b7dbed73e88f1825b202f72b70392))
* refresh knowledge docs for repo-local skill ([#255](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/255)) ([3c4a52e](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/3c4a52ec8619ce799f8a5ef19e77c1d2f133abd1))

## [4.5.1](https://github.com/rudderlabs/terraform-provider-rudderstack/compare/v4.5.0...v4.5.1) (2026-05-19)


### Miscellaneous

* **release:** adopt release-please for automated releases ([#247](https://github.com/rudderlabs/terraform-provider-rudderstack/issues/247)) ([0f8812d](https://github.com/rudderlabs/terraform-provider-rudderstack/commit/0f8812d638bf074d96d5c1d78c8d1e83ff4ac525))
