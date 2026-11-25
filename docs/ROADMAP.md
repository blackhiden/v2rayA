# Roadmap & Future Work

## Overview

This document outlines the current development roadmap, known issues, technical debt, and planned features for v2rayA. Priorities may shift based on community feedback and security considerations.

## Current Version (v2rayA 2.x)

### Completed Features

- ✅ Multi-protocol support (VMess, VLESS, SS, SSR, Trojan, TUIC, Juicity)
- ✅ Web-based GUI with Vue.js
- ✅ Transparent proxy support (TProxy)
- ✅ System proxy configuration (Windows/macOS)
- ✅ Subscription management with auto-update
- ✅ Routing rules (RoutingA)
- ✅ DNS configuration and anti-pollution
- ✅ Multi-language support
- ✅ Cross-platform compatibility
- ✅ Docker support
- ✅ JWT authentication

## Short-term Roadmap (Next 3-6 months)

### High Priority

1. **Security Enhancements**
   - [ ] Implement rate limiting for API endpoints
   - [ ] Add CSRF protection
   - [ ] Enhance input validation
   - [ ] Regular security audits

2. **Performance Improvements**
   - [ ] Optimize database queries
   - [ ] Implement connection pooling
   - [ ] Add response caching
   - [ ] Reduce memory footprint

3. **Bug Fixes**
   - [ ] Fix subscription update race conditions
   - [ ] Resolve transparent proxy leaks on crash
   - [ ] Improve error handling consistency
   - [ ] Fix platform-specific edge cases

4. **Bulk Add Protocol and Transport Exclusions**
   - [ ] Persist user-selected protocol/transport exclusions and apply them across all node-add paths, with backend enforcement.
   - [ ] Save through a narrow endpoint that does not restart the core; show locked "Always excluded" entries for XHTTP and insecure VMess/VLESS.
   - [ ] Detailed plan: [Planned Feature: Bulk Add Protocol and Transport Exclusions](#planned-feature-bulk-add-protocol-and-transport-exclusions).

### Completed Features

- ✅ **Per-proxy-group load balancing (Round Robin)**
  - Each proxy group persists its own enabled flag and algorithm; the global Settings toggle was removed.
  - Enabled groups with two or more members generate one Xray routing balancer with exact member selector tags (for example, `『PROXY』_0` through `『PROXY』_4`).
  - The group settings UI exposes an on/off switch and an algorithm selector, currently offering round robin.
  - Group routing is translated to the Xray balancer tag, so all new proxied connections are distributed sequentially across that group’s active members.

- ✅ **Active Proxy Group Selection**
  - The **PROXY GROUP** node tab lists every group in a table with a radio button, member count, and active status.
  - One validated group is always active; missing or deleted selections recover to the built-in `proxy` group.
  - The persisted selection drives default, transparent, and reserved RoutingA `proxy` routing, while explicit named routes remain unchanged.

### Advanced Options (Future Work)

- [ ] **Advanced Load Balancing Algorithms**
  - [ ] Weighted round-robin
  - [ ] Least connections
  - [ ] IP hash / session persistence
  - [ ] Latency-based selection
  - [ ] Custom weighting per server

- [ ] **Multi-node Load Balancing**
  - [ ] Distributed load balancing across multiple v2rayA instances
  - [ ] Centralized configuration management
  - [ ] Health check coordination

- [ ] **Load Balancing Analytics**
  - [ ] Traffic distribution statistics
  - [ ] Server performance metrics
  - [ ] Load balancing effectiveness reports

### Medium Priority

1. **UI/UX Improvements**
   - [ ] Responsive design enhancements
   - [ ] Dark mode support
   - [ ] Improved mobile experience
   - [ ] Accessibility improvements (WCAG 2.1)

2. **Monitoring & Logging**
   - [ ] Structured logging with levels
   - [ ] Traffic statistics dashboard
   - [ ] Connection history
   - [ ] Export logs feature

3. **Configuration Management**
   - [ ] Configuration import/export
   - [ ] Profile management
   - [ ] Backup and restore
   - [ ] Cloud sync (optional, user-controlled)

## Planned Feature: Bulk Add Protocol and Transport Exclusions

**Status:** Partially implemented — backend contract/persistence/transport metadata/enforcement, settings UI/localization, and node-add filtering/warnings were merged into `main`; documentation and final validation remain pending.
**Feature domain:** Node management → Bulk Add by Latency (local preservation domain: `docs/MERGE-PRESERVATION.md`, Feature 5).
**Planning source:** `docs/roadmap-creator.md`; user request reproduced there.

### Problem and Intended Outcome

`Bulk Add by Latency` currently filters candidates by active tab/source, latency, and `disableReason` only. In the current Vue 3 code this is `matchingServers()` in `gui/src/dialogs/BulkAddByLatency.vue`. A node that is not marked disabled but uses an unwanted protocol or transport (the user named `xhttp` and `httpupgrade`) is still added to the target proxy group, which can produce a core configuration the user does not want and a failed group add.

The intended outcome is a persisted user setting with checkboxes for excluding selected proxy protocols and transports. When the bulk-add dialog opens, it reads those exclusions and removes matching candidates from its preview and from the `PUT /api/outboundConnections` payload. Existing connections from all subscriptions must still be preserved, as required by Feature 5 of `docs/MERGE-PRESERVATION.md`.

### Confirmed Requirements

1. Provide a settings UI with checkboxes for excluding named protocols and transports from **Bulk Add by Latency**.
2. Persist the selection across restarts and upstream merges; document it under the Feature 5 domain in `docs/MERGE-PRESERVATION.md`.
3. Apply the exclusions to **all node-add paths**: bulk add, manual **Add to Group**, batch membership, and single-node connect actions (REC-001 accepted). Explicit selections show a clear warning; because REC-003 is also accepted, there is no override that bypasses backend enforcement.
4. Enforce the exclusions in the backend on `PUT /api/outboundConnections` (REC-003 accepted). They remain a user-configurable preference, not a global `DisableReason()` change.
5. Keep the existing `disableReason` guard, tab/source scoping, latency threshold, and cross-subscription connection preservation intact.
6. Include `xhttp` and `httpupgrade` as selectable transport exclusions. Also show `xhttp` and the existing insecure VMess/VLESS rules as **checked, disabled** informational checkboxes with a note such as "Always excluded" (OQ-001 answered).
7. Save the checkboxes through a dedicated `PUT /api/bulkAddExclusions` endpoint that reuses existing setting validation/persistence but does not call `UpdateSetting()` (REC-002 accepted, OQ-003 answered).
8. Update all six GUI locales together (`en`, `zh`, `fa-ir`, `ko`, `pt-br`, `ru`) and keep `yarn i18n-check` passing.
9. Add regression tests for persistence, API contracts, backend enforcement, filtering, all node-add paths, and the settings UI.

### Implementation Decisions (supported by the current code)

- **No database migration.** `configure.Setting` is serialized as JSON under `system_config:setting` (`SCHEMA.md`, `service/db/configure/setting.go`, `service/db/configure/configure.go`). Two new JSON fields are additive; absent fields resolve to empty slices through `common.FillEmpty` because `NewSetting()` will return non-nil empty slices.
- **Two fields, not one prefixed list:** `bulkAddExcludedProtocols` and `bulkAddExcludedTransports` on `configure.Setting`. This avoids parsing `protocol:xhttp`-style strings and matches the two checkbox groups.
- **Backend owns the option catalog.** Add canonical option lists and normalization helpers in `service/db/configure` (new `bulkAddExclusions.go`). `GET /api/setting` exposes `bulkAddExclusionOptions: { protocols: string[], transports: string[], alwaysExcluded: { protocols: string[], transports: string[], policies: { value: string, reason: string }[] } }`. The `alwaysExcluded` entries are display-only: `xhttp` in transports and a `insecure-vmess-vless` policy entry representing the existing `DisableReason()` rules. They render checked and disabled with an "Always excluded" note and are not persisted.
- **Canonical transport metadata.** `GET /api/touch` currently sends `protocol` and display-oriented `net` (`vless(xhttp+tls)`) but no canonical transport. Add `transport` to `touch.Server` via a small optional interface in `service/kernel/touch/touch.go` (the same pattern as the existing `disablable` interface) implemented by `*V2Ray` in `service/kernel/serverObj/v2ray.go`. Do not widen the `ServerObj` interface.
- **Separate settings dialog and narrow write endpoint.** Follow the DNS dialog pattern: a `SettingRow` action in `gui/src/views/SettingsView.vue` opens a new Vuetify dialog that owns only these two fields. It saves with `putBulkAddExclusions({ bulkAddExcludedProtocols, bulkAddExcludedTransports })` → `PUT /api/bulkAddExclusions`. That endpoint reuses the same validation/persistence helpers as `PUT /api/setting` but does not call `service.UpdateSetting()`, so the core is not restarted. `GET /api/setting` remains the read path; `PUT /api/setting` keeps its existing semantics for all other settings and still normalizes/validates these fields if an older client sends them. The main settings form in `gui/src/views/settings/model.ts` must not add these arrays, so its existing save contract and `SettingsView.spec.ts` expectation stay valid.
- **One shared exclusion predicate.** Add `isNodeExcluded(row, setting)` in `gui/src/views/nodes/model.ts` and use it from `BulkAddByLatency.vue`, `setMembership()`, `batchMembership()`, and single-node connect actions. `matchingServers()` keeps its `disableReason` and latency checks; a fallback parser for older services reads the first token inside `net`'s parentheses (for example `vless(xhttp+tls)` → `xhttp`).
- **Warning, not override, for explicit actions.** REC-001 is implemented as a clear warning when a user explicitly selects an excluded node. Because REC-003 makes the backend authoritative, the GUI must not offer an override that would be rejected by `PUT /api/outboundConnections`.
- **Backend enforcement.** `PUT /api/outboundConnections` resolves each touch to its server object and rejects the whole request with an explicit error when a node has a `DisableReason()` or matches the user's protocol/transport exclusions. No partial update is performed. This is a user preference enforced at the mutation boundary, not a change to global server eligibility.
- **Normalization:** lowercase, trim, deduplicate, and map aliases (`ss`→`shadowsocks`, `ssr`→`shadowsocksr`, `socks5`→`socks`, `https`→`http`, `trojan-go`→`trojan`, `hysteria`→`hysteria2`, `raw`→`tcp`, `mkcp`→`kcp`) before storing and before matching. Unknown values are rejected with the existing `BAD_REQUEST` envelope rather than silently stored.
- **Initial catalog:** protocols emitted by `GetProtocol()` after normalization: `vmess`, `vless`, `shadowsocks`, `shadowsocksr`, `trojan`, `hysteria2`, `tuic`, `juicity`, `anytls`, `wireguard`, `socks`, `http`, `plugin`. Transports from `V2Ray.Net` after normalization: `tcp`, `ws`, `grpc`, `xhttp`, `httpupgrade`, `h2`, `http`, `kcp`, `quic`. Empty transport means "not applicable" and is never excluded by a transport checkbox.

### Verified Current Touchpoints

- `gui/src/dialogs/BulkAddByLatency.vue` — `getAllServers()`, `matchingServers()`, `serversToAdd()`, `confirm()`; currently filters only `disableReason` and latency.
- `gui/src/views/proxies/model.ts` — `bulkAddByLatency()` passes `source`, `rows`, and `subscriptions` to the dialog.
- `gui/src/views/ProxiesView.vue` — overflow menu launches bulk add/remove.
- `gui/src/api/types.ts` — `TouchServer` has `protocol`, `security`, `encryptions`, `disableReason`, but no `transport`; `Setting` is an open record.
- `gui/src/api/index.ts` — `getSetting()` / `putSetting()` already exist; `putSetting` accepts a partial body.
- `gui/src/views/SettingsView.vue`, `gui/src/views/settings/model.ts`, `gui/src/views/settings/options.ts` — settings page and option helpers.
- `service/kernel/touch/touch.go` — `Server` struct and `serverRawsToServers()` build `/api/touch` entries.
- `service/kernel/serverObj/v2ray.go` — `V2Ray.Net` holds the transport; `DisableReason()` already hard-blocks `xhttp` and insecure VMess/VLESS combinations.
- `service/db/configure/setting.go`, `service/db/configure/configure.go`, `service/common/tools.go` — setting JSON load/default behavior.
- `service/server/controller/setting.go` — `PutSetting()` decodes over the stored setting and validates fields before `service.UpdateSetting()`.
- `docs/MERGE-PRESERVATION.md` Feature 5 — preservation contract for bulk add.

### Documentation Discrepancies Found During Planning

- `docs/MERGE-PRESERVATION.md` Feature 5 still names Vue 2 paths (`gui/src/components/modalBulkAddByLatency.vue`, `gui/src/node.vue`, `tabType`/`tabIndex`). The current code is Vue 3: `gui/src/dialogs/BulkAddByLatency.vue`, `gui/src/views/ProxiesView.vue`, and a `source` prop. Task BAE-009 must correct this while adding the new setting.
- `docs/ARCHITECTURE.md` and `CODE_GRAPH.md` still describe Vue 2/Buefy and Vuex in places; `AGENTS.md` and `CONTRIBUTING.md` identify the current stack as Vue 3, Vuetify 4, and Pinia. Only the sections touched by this feature will be corrected; a broad documentation rewrite is out of scope.
- `DisableReason()` already returns a reason for `v.Net == "xhttp"`; `httpupgrade` is not hard-blocked there. The bundled core registers the `httpupgrade` transport (`core/main/distro/all/all.go`). OQ-001 is now answered: leave `DisableReason()` unchanged and surface the always-excluded rules as checked, disabled informational checkboxes.

### Open Questions — ANSWERED

- **OQ-001 — ANSWERED:** Leave `DisableReason()` unchanged. Keep `xhttp` and the existing insecure VMess/VLESS rules visible in the checkbox UI as **checked and disabled**, with a note such as "Always excluded". They are informational, not persisted, and are not user-toggleable. `httpupgrade` remains a normal user-selectable transport exclusion. This resolves REC-004 without changing global eligibility.
- **OQ-002 — ANSWERED:** Advisory in intent: exclusions are a user-configurable preference, not a new global `DisableReason()` rule. REC-003 is accepted, so the preference is enforced at the `PUT /api/outboundConnections` mutation boundary for consistency across clients. "Advisory" therefore means "not a global eligibility change", not "ignored by the backend".
- **OQ-003 — ANSWERED:** Use existing `PUT /api/setting` semantics for validation and persistence. REC-002 is accepted, so the GUI writes through a narrow `PUT /api/bulkAddExclusions` endpoint that reuses those semantics but does not call `UpdateSetting()` and therefore does not restart the core. `PUT /api/setting` keeps its existing behavior for all other settings and still accepts/normalizes these fields from older clients.

### Implementation Strategy

Modify the setting API, add a narrow exclusion write endpoint, add touch metadata, enforce exclusions at the connection mutation boundary, and share one GUI predicate across all node-add paths. No new service, framework, database table, or migration is introduced. The data flow is:

```text
Settings dialog (checkboxes + locked "Always excluded" entries)
  → PUT /api/bulkAddExclusions { bulkAddExcludedProtocols, bulkAddExcludedTransports }
  → configure.Setting JSON in system_config:setting (no UpdateSetting/core restart)
  → GET /api/setting (values + option catalog + alwaysExcluded metadata)

GET /api/touch → touch.Server { protocol, transport, net, disableReason, ... }
  → shared isNodeExcluded(row, setting)
  → BulkAddByLatency preview/filter
  → manual add / batch membership / connect show a warning for excluded nodes
  → PUT /api/outboundConnections rejects excluded touches (whole request, no partial update)
```

Tasks in Phase 1 and Phase 2 touch different files from the GUI filtering work and can proceed in parallel after BAE-001 fixes the contract. BAE-007 depends on BAE-002, BAE-003, BAE-004, and BAE-006. BAE-012 and BAE-013 depend on BAE-001/BAE-003/BAE-004. BAE-008 depends on BAE-007, BAE-012, and BAE-013. BAE-009 depends on all implementation tasks. BAE-010 is the final integration gate.

### Phase 1 — Backend Contract and Persistence

**Objective:** Persist, validate, and expose exclusion values; expose canonical transport metadata; enforce exclusions at the connection mutation boundary.
**Prerequisites:** None.
**Completion criterion:** API tests prove round-trip persistence, narrow-endpoint writes, validation, option exposure, `transport` metadata, and backend rejection of excluded touches.

#### BAE-001 — Define exclusion catalog, normalization, and setting fields

- **Status:** Completed — implemented and merged into `main` (`94bb98fd`).
- **Objective:** Give the backend one authoritative definition of allowed values and defaults.
- **Files affected:** `service/db/configure/bulkAddExclusions.go` (new), `service/db/configure/setting.go`, `service/db/configure/setting_test.go` or a new `bulk_add_exclusions_test.go`.
- **Implementation details:** Add `BulkAddExcludedProtocols` and `BulkAddExcludedTransports` (`[]string`, JSON keys above) to `Setting`; initialize both to non-nil empty slices in `NewSetting()`. Add exported option slices, an `alwaysExcluded` descriptor (`protocols`, `transports`, and `policies` with `{ value, reason }`), and `NormalizeBulkAddExclusions(values []string, allowed []string) ([]string, error)` plus `IsBulkAddExcluded(setting *Setting, protocol, transport string) bool`. The `alwaysExcluded` descriptor contains `xhttp` in transports and `insecure-vmess-vless` in policies; it is display-only and never persisted. Normalization must lowercase, trim, deduplicate, map aliases, and reject values outside the catalog.
- **Dependencies:** None.
- **Acceptance criteria:** A fresh setting has empty non-nil slices; absent JSON fields resolve to empty; aliases normalize; unknown values return an error; matching is case-insensitive and ignores empty transport; the `alwaysExcluded` descriptor is returned by the catalog helper and contains no user-writable state.
- **Tests:** Go unit tests in `service/db/configure`.
- **Verification:** `cd service && go test ./db/configure`.
- **Risks:** `common.FillEmpty` treats nil slices as empty; using non-nil defaults is required so an explicit `[]` is not replaced by defaults.

#### BAE-002 — Expose values/options and add the narrow write endpoint

- **Status:** Completed — implemented and merged into `main` (`94bb98fd`).
- **Objective:** Make `GET /api/setting` carry values and options, and save exclusions without restarting the core.
- **Files affected:** `service/server/controller/setting.go`, `service/server/router/index.go`, `service/server/service/setting.go` (shared persistence helper if needed), `service/server/controller/setting_bulk_add_exclusions_test.go` (new).
- **Implementation details:** In `GetSetting()`, add `bulkAddExclusionOptions` (protocols, transports, `alwaysExcluded`) to the success envelope. Add `PUT /api/bulkAddExclusions` registered as `auth.PUT("bulkAddExclusions", controller.PutBulkAddExclusions)`; the handler decodes only the two arrays, normalizes/validates them with the BAE-001 helpers, and writes with `configure.SetSetting()` without calling `service.UpdateSetting()`. Keep `PutSetting()`'s existing semantics for all other settings; if these fields are present there, normalize/validate them through the same helper so older clients remain safe.
- **Dependencies:** BAE-001.
- **Acceptance criteria:** `GET` returns both arrays and the full option catalog; `PUT /api/bulkAddExclusions` with valid arrays persists them and does not restart the core; an unknown value returns `BAD_REQUEST` and leaves the store unchanged; a partial body preserves the other array; `PUT /api/setting` still behaves as before for unrelated fields.
- **Tests:** Gin controller tests following `setting_dns_mode_test.go` patterns, including a test that `UpdateSetting()` is not invoked by the narrow endpoint.
- **Verification:** `cd service && go test ./server/controller -run 'TestPutSetting|TestGetSetting|TestPutBulkAddExclusions'`.
- **Risks:** Two write paths must share one normalizer; do not duplicate validation logic.

#### BAE-003 — Add canonical transport metadata to `/api/touch`

- **Status:** Completed — implemented and merged into `main` (`94bb98fd`).
- **Objective:** Let the GUI match transports without parsing display strings.
- **Files affected:** `service/kernel/touch/touch.go`, `service/kernel/serverObj/v2ray.go`, `service/kernel/touch/touch_test.go`, `service/kernel/serverObj/display_test.go` if a helper is added there.
- **Implementation details:** Add `Transport string json:"transport,omitempty"` to `touch.Server`. Define a local optional interface (for example `transportProvider { GetTransport() string }`) in `touch.go` and set the field when a server implements it. Implement `(*V2Ray).GetTransport()` returning the normalized `Net` value. Do not change `ServerObj`.
- **Dependencies:** BAE-001 for the shared normalizer.
- **Acceptance criteria:** A VLESS/VMESS node with `Net: "xhttp"` yields `transport: "xhttp"`; `httpupgrade` likewise; non-V2Ray nodes omit the field; existing `protocol`, `net`, and `disableReason` fields are unchanged.
- **Tests:** Go tests in `service/kernel/touch` and `service/kernel/serverObj`.
- **Verification:** `cd service && go test ./kernel/touch ./kernel/serverObj`.
- **Risks:** Additive JSON field is backward compatible; older services simply omit it.

#### BAE-012 — Enforce exclusions in `PUT /api/outboundConnections`

- **Status:** Completed — implemented and merged into `main` (`94bb98fd`).
- **Objective:** Make the backend authoritative so no client can bypass the user's exclusions.
- **Files affected:** `service/server/controller/outbound.go`, `service/server/service/connect.go` or a new validation helper, `service/kernel/touch/touch.go` if a resolver helper is needed, `service/server/controller/outbound_exclusions_test.go` (new).
- **Implementation details:** Before replacing connections, resolve each `Which` in the request to its `ServerObj`. Reject the whole request with an explicit error when the node has a non-empty `DisableReason()` or matches `configure.IsBulkAddExcluded()` for its normalized protocol/transport. Do not perform a partial update. Use the existing error envelope and include the rejected node identifiers in the message or params.
- **Dependencies:** BAE-001, BAE-003.
- **Acceptance criteria:** A request containing an excluded node is rejected and leaves the stored connections unchanged; a request with only allowed nodes succeeds; hard `DisableReason()` nodes are rejected without changing `DisableReason()` itself; the error is actionable.
- **Tests:** Go controller/service tests covering protocol exclusion, transport exclusion, hard-disabled node, and all-allowed success.
- **Verification:** `cd service && go test ./server/controller ./server/service -run 'TestOutboundConnections|TestBulkAddExclusions'`.
- **Risks:** Resolving touches must preserve subscription indices; a bad resolution must fail closed rather than silently allow the touch.

### Phase 2 — Settings UI and Localization

**Objective:** Let the user choose exclusions with checkboxes, show locked always-excluded entries, and save through the narrow endpoint.
**Prerequisites:** BAE-001 and BAE-002 define the contract; GUI work can start against the documented contract before backend tests finish.
**Completion criterion:** The settings page opens a dialog, shows all options plus locked "Always excluded" entries, saves only the two exclusion arrays through `PUT /api/bulkAddExclusions`, and all locales pass `i18n-check`.

#### BAE-004 — Extend GUI API types for options and transport

- **Status:** Completed — implemented and merged into `main` (`4cca9c93`).
- **Objective:** Describe the new wire fields without loosening existing types.
- **Files affected:** `gui/src/api/types.ts`, `gui/src/api/index.ts` if a typed helper is added.
- **Implementation details:** Add `transport?: string` to `TouchServer`. Add `bulkAddExcludedProtocols?: string[]`, `bulkAddExcludedTransports?: string[]` to `Setting`, and `bulkAddExclusionOptions?: { protocols: string[]; transports: string[]; alwaysExcluded: { protocols: string[]; transports: string[]; policies: { value: string; reason: string }[] } }` to `SettingResponse`. Add `putBulkAddExclusions(body: { bulkAddExcludedProtocols: string[]; bulkAddExcludedTransports: string[] })` to `gui/src/api/index.ts` targeting `PUT /api/bulkAddExclusions`. Keep `getSetting()`/`putSetting()` unchanged.
- **Dependencies:** BAE-001, BAE-002 (contract only).
- **Acceptance criteria:** `vue-tsc` accepts the new fields and helper; no existing call site changes behavior.
- **Tests:** Covered by typecheck and the dialog specs in BAE-005/BAE-006.
- **Verification:** `cd gui && yarn typecheck`.
- **Risks:** Optional fields keep older services compatible.

#### BAE-005 — Build the exclusion settings dialog

- **Status:** Completed — implemented and merged into `main` (`4cca9c93`).
- **Objective:** Provide the checkbox UI requested by the user.
- **Files affected:** `gui/src/dialogs/settings/BulkAddExclusions.vue` (new), `gui/src/dialogs/settings/BulkAddExclusions.spec.ts` (new).
- **Implementation details:** Use `<script setup lang="ts">`, `v-card`, `v-checkbox-btn` (or `v-checkbox`) in three groups: protocols, transports, and **Always excluded**. Props: `protocols: string[]`, `transports: string[]`, `excludedProtocols: string[]`, `excludedTransports: string[]`, `alwaysExcluded: { protocols: string[]; transports: string[]; policies: { value: string; reason: string }[] }`. Render `xhttp` and the `insecure-vmess-vless` policy as checked, disabled checkboxes with an "Always excluded" note; they are not persisted and cannot be unchecked. Emit `close(saved?: boolean)`. Save with `putBulkAddExclusions({ bulkAddExcludedProtocols, bulkAddExcludedTransports })`; show `errorText(err)` through `useNotify()` on failure. Do not include any other setting field in the request.
- **Dependencies:** BAE-004.
- **Acceptance criteria:** Checkboxes reflect loaded values; toggling updates local arrays; locked entries are checked, disabled, and omitted from the save payload; Save sends exactly the two arrays to `PUT /api/bulkAddExclusions`; Cancel sends nothing; accessible labels exist for every checkbox; layout works at phone width and in both themes.
- **Tests:** Vitest + `mountWithApp` spec asserting initial state, locked entries, save payload/endpoint, and cancel behavior.
- **Verification:** `cd gui && yarn test -- BulkAddExclusions`.
- **Risks:** Do not let a locked value enter the persisted arrays; the backend remains authoritative.

#### BAE-006 — Wire the dialog into SettingsView and all locales

- **Status:** Completed — implemented and merged into `main` (`4cca9c93`).
- **Objective:** Make the setting discoverable and fully translated.
- **Files affected:** `gui/src/views/SettingsView.vue`, `gui/src/views/settings/model.ts` (expose response options/values only; do not add them to `defaultForm`), `gui/src/locales/{en,zh,fa-ir,ko,pt-br,ru}.js`, `gui/scripts/i18n-check.mjs`, `gui/src/views/settings/SettingsView.spec.ts`.
- **Implementation details:** Add a `SettingRow` action under the **More** section (title from `bulkAddExclusions.title`) that opens the new dialog with values/options from `getSetting()`. Add locale keys for title, hint, protocol/transport/always-excluded group labels, option labels, and the "Always excluded" note. Because option labels and policy reasons are chosen dynamically from backend values, add the prefixes `bulkAddExclusions.protocol.`, `bulkAddExclusions.transport.`, and `bulkAddExclusions.always.` to `dynamicPrefixes` in `i18n-check.mjs` rather than adding a prefix for each value. Update `SettingsView.spec.ts` to mock the new response fields and assert the main form save body still excludes them.
- **Dependencies:** BAE-004, BAE-005.
- **Acceptance criteria:** The row opens the dialog; all six locales have identical key sets; `yarn i18n-check` passes; the existing settings save contract test still passes unchanged apart from added mocks.
- **Tests:** Updated `SettingsView.spec.ts`; `yarn i18n-check`.
- **Verification:** `cd gui && yarn i18n-check && yarn test -- SettingsView`.
- **Risks:** A literal `@` in any locale string must be written `{'@'}`; do not add 700-weight typography or hex colors.

### Phase 3 — Bulk Add Filtering and Regression Coverage

**Objective:** Apply the persisted exclusions across all node-add paths without breaking the Feature 5 invariants.
**Prerequisites:** BAE-002, BAE-003, BAE-004, BAE-006, BAE-012.
**Completion criterion:** Bulk-add preview/payload and all manual add paths honor exclusions; the backend rejects bypass attempts; existing connections remain preserved.

#### BAE-007 — Filter bulk-add candidates by exclusion setting

- **Status:** Completed — implemented and merged into `main` (`44e8d59`).
- **Objective:** Make the setting affect the actual bulk-add operation.
- **Files affected:** `gui/src/dialogs/BulkAddByLatency.vue`, `gui/src/views/nodes/model.ts` if a shared `transportOf(row)` helper is added, `gui/src/dialogs/BulkAddByLatency.spec.ts` (new).
- **Implementation details:** In `onMounted()`, call `getSetting()` and store the two arrays in refs. Use the shared `isNodeExcluded(row, setting)` from `gui/src/views/nodes/model.ts` in `matchingServers()`; keep the `disableReason` and latency checks. The fallback parser for older services reads the first token inside `net`'s parentheses (for example `vless(xhttp+tls)` → `xhttp`). Show a short localized summary of active exclusions and the locked "Always excluded" entries so users understand why candidates are missing. Do not change `serversToAdd()`'s preservation of `existingTouches` across all subscriptions.
- **Dependencies:** BAE-002, BAE-003, BAE-004, BAE-006.
- **Acceptance criteria:** With `bulkAddExcludedTransports: ["xhttp", "httpupgrade"]`, rows whose transport is either value are absent from preview and payload; with `bulkAddExcludedProtocols: ["vmess"]`, VMess rows are absent; rows with `disableReason` remain absent; existing connections from other subscriptions remain in the `PUT /api/outboundConnections` body; an older service without `transport` still filters via `net`.
- **Tests:** New Vitest spec with mocked `getSetting`, `getOutbounds`, `getTouch`, and `putOutboundConnections`; include a case asserting the full preserved touch list.
- **Verification:** `cd gui && yarn test -- BulkAddByLatency`.
- **Risks:** A stale setting response must not overwrite a newer user choice; reuse the dialog's existing error handling and do not mutate `props.rows`.

#### BAE-013 — Apply exclusions to all node-add paths with a warning

- **Status:** Completed — implemented and merged into `main` (`44e8d59`).
- **Objective:** Implement accepted REC-001 consistently with accepted REC-003.
- **Files affected:** `gui/src/views/nodes/model.ts`, `gui/src/views/proxies/model.ts`, `gui/src/views/proxies/NodeMenu.vue`, `gui/src/views/proxies/NodeCard.vue`, `gui/src/views/proxies/NodeListItem.vue`, `gui/src/views/dashboard/GroupMembers.vue` if it offers add actions, and their specs.
- **Implementation details:** Use the shared `isNodeExcluded(row, setting)` in `setMembership()`, `batchMembership()`, and single-node connect actions. For explicit user selections, show a clear warning that the node is excluded and that the backend will reject it; do not offer an override. Bulk selection paths should filter excluded rows before issuing `PUT /api/outboundConnections` so the request is not rejected. Keep the warning text in the six locale files.
- **Dependencies:** BAE-001, BAE-003, BAE-004, BAE-012.
- **Acceptance criteria:** Manual add, batch add, and connect actions warn on excluded nodes; no request containing an excluded node is sent from these paths; allowed nodes still work; the warning is localized and accessible.
- **Tests:** Vitest specs in `gui/src/views/proxies/model.spec.ts` and component specs for the affected menus/cards.
- **Verification:** `cd gui && yarn test -- proxies`.
- **Risks:** A warning-only flow must not imply an override exists; keep wording explicit that the action is blocked.

#### BAE-008 — Add end-to-end regression coverage for the Feature 5 invariants

- **Status:** Completed — implemented and merged into `main` (`44e8d59`).
- **Objective:** Prove the new filter did not regress tab scoping or cross-subscription preservation.
- **Files affected:** `gui/src/views/proxies/model.spec.ts`, `gui/src/dialogs/BulkAddByLatency.spec.ts`, `service/kernel/touch/touch_test.go` if fixture data needs a transport field.
- **Implementation details:** Add cases for: local source vs one subscription source; excluded node in one subscription does not affect another; bulk add from subscription B still preserves connections from subscription A; latency threshold and `disableReason` behavior unchanged; backend rejects a direct request containing an excluded touch; manual/batch add paths warn and do not send excluded touches.
- **Dependencies:** BAE-007, BAE-012, BAE-013.
- **Acceptance criteria:** All existing Feature 5 behaviors pass with the new filter enabled and disabled, and the new enforcement/warning paths are covered.
- **Tests:** Vitest and Go tests listed above.
- **Verification:** `cd gui && yarn test && cd ../service && go test ./kernel/touch ./server/controller ./server/service`.
- **Risks:** Fixtures must include `protocol` and `transport` explicitly; otherwise tests pass vacuously.

### Phase 4 — Documentation, Preservation, and Final Validation

**Objective:** Keep authoritative docs synchronized and prove the whole change works.
**Prerequisites:** BAE-001 through BAE-008, BAE-012, BAE-013.
**Completion criterion:** Merge-preservation manifest and related docs describe the shipped behavior; full CI commands pass; `session.md` records the outcome.

#### BAE-009 — Update documentation and merge-preservation manifest

- **Status:** Pending
- **Objective:** Fulfill the user's explicit request to document the feature for upstream merges.
- **Files affected:** `docs/MERGE-PRESERVATION.md`, `docs/SPECIFICATION.md`, `docs/ARCHITECTURE.md`, `SCHEMA.md`, `CODE_GRAPH.md`, `CHANGELOG.md`, `README.md`.
- **Implementation details:** In `docs/MERGE-PRESERVATION.md`, extend Feature 5 with a "Protocol/Transport Exclusion Setting" subsection: rationale, exact JSON keys, option catalog and `alwaysExcluded` metadata, key files (`service/db/configure/bulkAddExclusions.go`, `service/server/controller/setting.go`, `service/server/router/index.go`, `service/server/controller/outbound.go`, `service/kernel/touch/touch.go`, `gui/src/dialogs/settings/BulkAddExclusions.vue`, `gui/src/dialogs/BulkAddByLatency.vue`, `gui/src/views/nodes/model.ts`, `gui/src/views/proxies/model.ts`, six locale files), upstream hazards (lost setting fields, lost `transport` field, lost narrow endpoint, reverted filter, reverted backend enforcement, reverted preservation), resolution steps, and verification commands. Record the accepted REC-001–REC-004 decisions and the answered OQ-001–OQ-003. Correct the stale Vue 2 paths in the same Feature 5 section. Add the new files to the Quick Reference Merge Checklist Matrix. In `docs/SPECIFICATION.md`, document the new setting fields, `GET /api/setting` options, `PUT /api/bulkAddExclusions`, `GET /api/touch` `transport`, backend rejection on `PUT /api/outboundConnections`, and the all-node-add-path UI rule. In `docs/ARCHITECTURE.md`, `SCHEMA.md`, and `CODE_GRAPH.md`, update only the affected sections. Add an Unreleased entry to `CHANGELOG.md` and a short capability note to `README.md`.
- **Dependencies:** BAE-001 through BAE-008, BAE-012, BAE-013.
- **Acceptance criteria:** Every changed API/UI behavior is documented; Feature 5 preservation instructions are executable; no unrelated documentation is rewritten.
- **Tests:** Documentation review only.
- **Verification:** `git diff --check` and manual review of the listed files.
- **Risks:** Documentation drift is the main merge risk; keep field names identical to code.

#### BAE-010 — Final integration and regression validation

- **Status:** Pending
- **Objective:** Run the repository's required checks and exercise the feature in the running app.
- **Files affected:** None (verification task).
- **Implementation details:** Run the full GUI and service checks from the repository root. Because `service/server/router/web` is empty until the GUI is copied, build the GUI into that directory first (or run `./build.sh`) before `go build ./...`. Start `v2raya`, open Settings → Bulk Add Exclusions, confirm `xhttp` and the insecure VMess/VLESS entry are checked and disabled with an "Always excluded" note, check `httpupgrade`, save, and confirm the proxy keeps running (no core restart). Open Bulk Add by Latency on a local and a subscription source and confirm those nodes are absent while other low-latency nodes are added and existing group members from other subscriptions remain. Try a manual Add to Group on an excluded node and confirm the warning appears and no request is sent. Send a direct `PUT /api/outboundConnections` containing an excluded touch and confirm it is rejected without changing connections. Repeat at phone width and in both themes.
- **Dependencies:** BAE-009.
- **Acceptance criteria:** All commands below exit 0 (except the documented known non-root test); manual behavior matches the acceptance criteria; no unrelated files changed.
- **Tests:** Full suites.
- **Verification:**
  ```sh
  (cd gui && yarn lint && yarn typecheck && yarn i18n-check && yarn test && yarn build)
  (cd service && go build ./... && go vet ./... && go test ./...)
  (cd core && go build ./... && go vet ./...)
  ```
- **Risks:** `TestResolvHijackerConcurrentResetRemove` fails for a non-root user and is known; `go build ./...` in `service/` fails while `service/server/router/web` is empty.

#### BAE-011 — Record session outcome

- **Status:** Pending
- **Objective:** Preserve short-lived working context for the next session.
- **Files affected:** `session.md`.
- **Implementation details:** Record the objective, decisions (two JSON fields, backend-owned catalog, narrow write endpoint, backend enforcement, all-node-add-path warnings, locked always-excluded entries), the answered OQ-001/OQ-002/OQ-003, accepted REC-001–REC-004, files changed, test commands and results, and any limitations from manual verification.
- **Dependencies:** BAE-010.
- **Acceptance criteria:** `session.md` reflects the actual final state and does not claim unrun tests.
- **Tests:** None.
- **Verification:** Read the final `session.md` entry.
- **Risks:** Stale session notes can mislead later merge work.

## Feature Recommendations — Decisions

All four recommendations have been **ACCEPTED** by the user and are incorporated into the BAE task scope above. The original recommendation text is retained for rationale; each entry records its accepted resolution.

### REC-001: Apply exclusions to all node-add paths

**Category:** UX / Business Logic

**Recommendation:**
Extend the exclusion check from `Bulk Add by Latency` to manual **Add to Group**, batch membership, and single-node connect actions, with a clear override or warning when a user explicitly selects an excluded node.

**Reasoning:**
The user's stated pain is a failed group add. Exclusions that apply only to the latency bulk action leave the same unwanted node reachable through the group menus in `gui/src/views/proxies/model.ts` (`setMembership()`, `batchMembership()`).

**Expected Benefits:**
Consistent behavior; fewer ways to create an unwanted core configuration; one rule to explain in the UI.

**Trade-offs:**
Changes established manual workflows and could surprise users who deliberately add an excluded node. Needs a decision on whether exclusions are a hard policy or a default with override.

**Implementation Impact:**
`gui/src/views/proxies/model.ts`, `gui/src/views/nodes/model.ts`, `NodeMenu.vue`, `NodeCard.vue`, `NodeListItem.vue`, and their specs.

**Priority:** High

**Status:** ACCEPTED

**Accepted resolution:** Implemented as a clear warning on manual add, batch membership, and connect actions. No override is offered because REC-003 makes the backend authoritative. See BAE-013.

### REC-002: Dedicated exclusion endpoint without core restart

**Category:** Architecture / UX

**Recommendation:**
Add `PUT /api/bulkAddExclusions` that writes only the two arrays to `system_config:setting` without calling `service.UpdateSetting()`.

**Reasoning:**
`PutSetting()` currently applies every setting through `UpdateSetting()`, which can restart `v2raya_core`. A UI-only filter should not interrupt active proxy connections.

**Expected Benefits:**
No proxy interruption when changing checkboxes; smaller request contract; easier authorization and audit of a narrow mutation.

**Trade-offs:**
One more route, controller, and test surface; duplicates a small part of setting persistence logic unless a shared helper is introduced.

**Implementation Impact:**
`service/server/router/index.go`, `service/server/controller/setting.go` or a new controller, `service/server/service/setting.go`, `gui/src/api/index.ts`, BAE-005.

**Priority:** Medium

**Status:** ACCEPTED

**Accepted resolution:** `PUT /api/bulkAddExclusions` reuses existing setting validation/persistence but skips `UpdateSetting()`, so the core is not restarted. `PUT /api/setting` keeps its existing semantics for other settings. See BAE-002 and OQ-003.

### REC-003: Enforce exclusions in the backend connection API

**Category:** Security / Business Logic

**Recommendation:**
Have `PUT /api/outboundConnections` reject touches whose server protocol/transport is excluded, instead of relying on the GUI to filter them.

**Reasoning:**
The GUI filter is advisory. A stale tab, another client, or a script can still add an excluded node and reproduce the failure the user wants to avoid.

**Expected Benefits:**
One enforcement point; consistent behavior across clients; testable server-side invariant.

**Trade-offs:**
Breaking API behavior for clients that intentionally add excluded nodes; requires resolving each touch to a server object and deciding the error code and partial-success semantics.

**Implementation Impact:**
`service/server/controller/outbound.go`, `service/server/service/connect.go`, `service/kernel/touch/touch.go`, API documentation, and BAE-007 tests.

**Priority:** Medium

**Status:** ACCEPTED

**Accepted resolution:** `PUT /api/outboundConnections` rejects the whole request when any touch has a `DisableReason()` or matches the user's exclusions; no partial update. Exclusions remain a user preference, not a global eligibility change. See BAE-012 and OQ-002.

### REC-004: Reconcile hard-coded XHTTP eligibility with core support

**Category:** Compatibility / Business Logic

**Recommendation:**
Decide whether `xhttp` should remain a hard `DisableReason()` block and whether `httpupgrade` should join it, or remove the hard block now that the bundled core registers both transports.

**Reasoning:**
`service/kernel/serverObj/v2ray.go` says XHTTP is unsupported by the bundled core, but `core/main/distro/all/all.go` imports the XHTTP and HTTPUpgrade transports. The user's request treats both as things they may want to exclude, not necessarily globally unsupported.

**Expected Benefits:**
Removes a contradictory rule; avoids blocking valid nodes by default while still letting users opt out.

**Trade-offs:**
Changing `DisableReason()` affects every selection path, not just bulk add, and could reintroduce the startup failures the hard block was added to prevent. Needs live core verification before acceptance.

**Implementation Impact:**
`service/kernel/serverObj/v2ray.go`, `service/kernel/serverObj/display_test.go`, `service/kernel/touch/touch_test.go`, `docs/MERGE-PRESERVATION.md` Feature 4, and OQ-001.

**Priority:** High

**Status:** ACCEPTED

**Accepted resolution:** Per OQ-001, leave `DisableReason()` unchanged. Show `xhttp` and the insecure VMess/VLESS rules as checked, disabled informational checkboxes with an "Always excluded" note; they are not persisted or toggleable. `httpupgrade` remains a normal user-selectable exclusion. See BAE-001, BAE-005, and BAE-006.

### Feature-Level Acceptance Criteria

- A user can open Settings, find **Bulk Add Exclusions**, check any supported protocol or transport, save through `PUT /api/bulkAddExclusions`, reload the page, and see the same checkboxes checked. The proxy keeps running across the save.
- `xhttp` and the insecure VMess/VLESS entry appear checked and disabled with an "Always excluded" note; they cannot be unchecked and are not persisted. `httpupgrade` is a normal selectable checkbox.
- Opening Bulk Add by Latency after checking `httpupgrade` never offers those nodes and never sends them in `PUT /api/outboundConnections`.
- Checking a protocol such as `vmess` excludes all normalized VMess nodes regardless of transport, in bulk add and in manual/batch add paths.
- Manual add, batch membership, and connect actions warn on an excluded node and send no request for it.
- A direct `PUT /api/outboundConnections` containing an excluded touch is rejected without changing stored connections.
- Unchecked values behave exactly as before: same candidates, same latency threshold, same `disableReason` guard, same source scoping, same cross-subscription preservation.
- Unknown values submitted to either write path are rejected without changing stored settings.
- All six locales pass `yarn i18n-check`; GUI and service checks in BAE-010 pass; the feature is exercised in a running app at desktop and phone widths in both themes.

### Risks and Mitigations

| Risk | Mitigation / verification |
|---|---|
| Upstream merge removes the new setting fields or filter | BAE-009 adds explicit Feature 5 preservation rules and checklist rows; verify with the documented Go/Vitest commands after every merge. |
| `common.FillEmpty` replaces an explicit empty exclusion list | Initialize both fields to non-nil empty slices in `NewSetting()` and test an explicit `[]` round trip (BAE-001). |
| Core restart interrupts traffic when saving checkboxes | RESOLVED: OQ-003 answered and REC-002 accepted; GUI uses `PUT /api/bulkAddExclusions` without `UpdateSetting()` (BAE-002). |
| Display `net` string is ambiguous on older services | Add canonical `transport` (BAE-003) and a `net` fallback parser (BAE-007); test both. |
| Exclusions silently bypassed by other clients | RESOLVED: REC-003 accepted; backend rejects excluded touches on `PUT /api/outboundConnections` (BAE-012). |
| Hard `DisableReason()` contradicts core transport support | RESOLVED: OQ-001 answered and REC-004 accepted; leave `DisableReason()` unchanged and show locked informational checkboxes (BAE-001/BAE-005). |
| REC-001 warning implies an override exists | RESOLVED: warning only; no override because backend enforcement is authoritative (BAE-013). |
| Locale key drift | Add dynamic prefixes to `i18n-check.mjs` and update all six locale files in one task. |

### Scope Boundaries for This Plan

**In scope:** persisted protocol/transport exclusions, settings checkbox dialog with locked always-excluded entries, `GET /api/setting` additive response, `PUT /api/bulkAddExclusions`, `/api/touch` additive contract, backend enforcement on `PUT /api/outboundConnections`, filtering across all node-add paths with warnings, tests, documentation, and merge preservation.

**Not in scope:** implementing the feature now; changing `DisableReason()`; an override that bypasses backend enforcement; new dependencies; database migrations; commits or pushes; modifying any file other than this roadmap during planning.

### Planning Verification Performed

- Read `docs/roadmap-creator.md`, `session.md`, `CODE_GRAPH.md`, `CONTRIBUTING.md`, `CHANGELOG.md`, `docs/ROADMAP.md`, `docs/SPECIFICATION.md`, `docs/ARCHITECTURE.md`, `SCHEMA.md`, `docs/MERGE-PRESERVATION.md`, `docs/CONTRIBUTING.md`, `AGENTS.md`, and relevant source files.
- Traced the actual bulk-add path through `gui/src/views/ProxiesView.vue`, `gui/src/views/proxies/model.ts`, `gui/src/dialogs/BulkAddByLatency.vue`, `gui/src/api/index.ts`, `service/kernel/touch/touch.go`, `service/kernel/serverObj/v2ray.go`, `service/db/configure/setting.go`, and `service/server/controller/setting.go`.
- Confirmed test commands from `gui/package.json`, `CONTRIBUTING.md`, and `AGENTS.md`.
- Confirmed the working tree had only the pre-existing `.gitignore` modification before planning; this task changed only `docs/ROADMAP.md`.
- No feature code, tests, migrations, dependencies, or configuration were changed, and no feature tests were run because the feature is not implemented.
- User decisions recorded: OQ-001, OQ-002, and OQ-003 marked ANSWERED; REC-001, REC-002, REC-003, and REC-004 marked ACCEPTED and folded into the BAE task scope.

**Recommendations explicitly accepted by the user:** REC-001, REC-002, REC-003, REC-004.

## Medium-term Roadmap (6-12 months)

### Major Features

1. **Plugin System**
   - [ ] Plugin architecture design
   - [ ] Plugin SDK/CLI
   - [ ] Plugin marketplace
   - [ ] Community plugin support

2. **Advanced Routing**
   - [ ] Visual routing rule editor
   - [ ] Rule testing and simulation
   - [ ] Rule sharing and import
   - [ ] Machine learning-based routing

3. **Multi-user Support**
   - [ ] Role-based access control
   - [ ] User management interface
   - [ ] Usage quotas and limits
   - [ ] Audit logging

4. **Network Features**
   - [ ] WireGuard integration
   - [ ] TUN mode support
   - [ ] Split tunneling improvements
   - [ ] DNS-over-HTTPS/TLS enhancements

5. **Live Flow Visualization**
   - [ ] Real-time animated dashboard of proxy traffic flows (source → proxy → destination)
   - [ ] Uses WebSocket for efficient, low-latency updates
   - [ ] Dynamic, interactive frontend visualization in Vue.js
   - [ ] Extensible foundation for advanced filtering and collaborative features
   - 📋 **Implementation Guide:** [LIVE_FLOW_IMPLEMENTATION.md](LIVE_FLOW_IMPLEMENTATION.md)

### Platform Expansion

1. **Mobile Support**
   - [ ] Android companion app
   - [ ] iOS integration
   - [ ] Mobile-optimized GUI

2. **Embedded Systems**
   - [ ] OpenWrt optimization
   - [ ] Router firmware integration
   - [ ] Low-memory optimizations

3. **Cloud Integration**
   - [ ] Kubernetes operator
   - [ ] Cloud deployment templates
   - [ ] Infrastructure-as-code support

## Long-term Vision (1-2 years)

### Ecosystem Development

1. **Community Platform**
   - [ ] Official plugin repository
   - [ ] Community forum
   - [ ] Documentation site
   - [ ] Tutorial and guide library

2. **Enterprise Features**
   - [ ] Centralized management console
   - [ ] LDAP/Active Directory integration
   - [ ] Compliance and audit features
   - [ ] SLA and monitoring integration

3. **AI/ML Integration**
   - [ ] Intelligent routing optimization
   - [ ] Anomaly detection
   - [ ] Predictive scaling
   - [ ] Natural language configuration

## Technical Debt

### Code Quality

- [ ] Increase test coverage to 80%
- [ ] Refactor legacy code sections
- [ ] Improve error handling patterns
- [ ] Add comprehensive documentation

### Architecture

- [ ] Implement clean architecture patterns
- [ ] Improve separation of concerns
- [ ] Add dependency injection container
- [ ] Implement CQRS for complex operations

### Dependencies

- [ ] Regular dependency updates
- [ ] Remove unused dependencies
- [ ] Evaluate alternative libraries
- [ ] Improve build system

## Known Issues

### Critical

- None reported currently

### High

1. **Transparent Proxy Leaks**
   - Some traffic may leak on unexpected shutdown
   - Workaround: Manual cleanup
   - Status: Investigation ongoing

2. **Memory Usage**
   - Long-running sessions may accumulate memory
   - Workaround: Periodic restarts
   - Status: Optimization planned

### Medium

1. **Subscription Updates**
   - Large subscriptions may timeout
   - Workaround: Split subscriptions
   - Status: Batch processing implemented

2. **Platform-specific Issues**
   - Some features unavailable on Windows/macOS
   - Workaround: Use Linux for full features
   - Status: Feature parity planned

3. **Load Balancer Grouping and Selector Mismatch** (resolved 2026-09-09)
   - The former global implementation grouped by server object instead of proxy-group name, so a group of different servers could not produce one complete selector and could emit invalid balancer metadata.
   - Fix: Build an Xray routing balancer from all selected members sharing the outbound-group name, with exact `『groupName』_N` member tags and raw-name-to-balancer routing translation.
   - Status: Resolved

### Low

1. **UI Responsiveness**
   - Large server lists may slow UI
   - Workaround: Virtual scrolling implemented
   - Status: Ongoing optimization

2. **Log Rotation**
   - Logs may grow large over time
   - Workaround: Manual cleanup
   - Status: Auto-rotation planned

## Feature Requests

### Top Community Requests

1. **Split Tunneling UI**
   - Visual interface for process-based routing
   - Priority: High
   - Status: Design phase

2. **Multi-server Load Balancing**
   - Per-proxy-group round-robin distribution is complete; advanced algorithms and analytics remain planned.
   - Priority: Medium
   - Status: Initial implementation complete

3. **Protocol Compression**
   - Reduce bandwidth usage
   - Priority: Low
   - Status: Research

### Experimental Features

1. **AI-powered Routing**
   - Machine learning for optimal routing
   - Status: Prototype

2. **Blockchain Integration**
   - Decentralized node discovery
   - Status: Research

3. **AR/VR Interface**
   - 3D visualization of network topology
   - Status: Concept

## Release Cycle

### Versioning

- **Major (X.0):** Breaking changes, new architecture
- **Minor (X.Y):** New features, backward compatible
- **Patch (X.Y.Z):** Bug fixes, security updates

### Release Schedule

- **Major:** Every 12-18 months
- **Minor:** Every 2-3 months
- **Patch:** As needed (critical fixes immediately)

### Long-term Support (LTS)

- **Current LTS:** v2.0.x
- **Next LTS:** v3.0.x (planned)
- **LTS Duration:** 24 months

## Contributing to Roadmap

We welcome community input on priorities!

1. **Vote on Issues:** Add 👍 to GitHub issues
2. **Propose Features:** Open feature request issues
3. **Join Discussions:** Participate in GitHub Discussions
4. **Contribute:** Submit PRs for planned features

## Roadmap Review

This roadmap is reviewed quarterly and updated based on:
- Community feedback
- Security considerations
- Technical feasibility
- Resource availability

Last updated: 2026-11-24 (bulk add exclusions plan added; OQ-001–OQ-003 answered; REC-001–REC-004 accepted)
