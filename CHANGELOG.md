# Changelog

## Unreleased

- fix: release binaries are no longer built with coverage instrumentation; it was meant for e2e test builds only
- feat(chart): optional NetworkPolicy that only admits the Steadybit agent to the extension port (`networkPolicy.create` or `global.networkPolicy.create`, off by default)

## v1.1.36

### Dependency updates

- github.com/steadybit/action-kit/go/action_kit_test v1.4.18 → v1.4.19

## v1.1.35

### Dependency updates

- github.com/steadybit/action-kit/go/action_kit_test v1.4.17 → v1.4.18
- github.com/steadybit/discovery-kit/go/discovery_kit_api v1.8.0 → v1.9.0
- golang.org/x/net v0.63.0 → v0.64.0
- k8s.io/api v0.37.2 → v0.37.3
- k8s.io/apimachinery v0.37.2 → v0.37.3
- k8s.io/client-go v0.37.2 → v0.37.3
- k8s.io/streaming v0.37.2 → v0.37.3

## v1.1.34

- fix: texts quote values and labels with double quotes instead of single quotes
- fix: the check mode parameter is called "Check mode", like in the other checks
- fix: the event check's filter descriptions said "problems" instead of "events"
- fix: sentence case for all user-visible labels, following the [wording guide](https://github.com/steadybit/extension-kit/blob/main/docs/wording.md)

### Dependency updates

- alpine 3.24 → 3.25
- github.com/cenkalti/backoff/v7 v7.0.3 (added)
- github.com/ebitengine/purego v0.11.2 (added)
- github.com/elastic/go-sysinfo v1.15.5 → v1.16.0
- github.com/getkin/kin-openapi v0.153.0 → v0.154.0
- github.com/grpc-ecosystem/grpc-gateway/v2 v2.31.0 → v2.34.0
- github.com/steadybit/action-kit/go/action_kit_sdk v1.4.3 → v1.4.4
- github.com/steadybit/discovery-kit/go/discovery_kit_sdk v1.6.0 → v1.6.1
- github.com/steadybit/extension-kit v1.13.2 → v1.13.4
- go.opentelemetry.io/auto/sdk v1.2.1 → v1.2.2
- go.opentelemetry.io/otel/* v1.47.0 → v1.48.0 (7 modules)
- go.yaml.in/yaml/v3 v3.0.5 → v3.0.6
- golang.org/x/exp v0.0.0-20260908205506-85c1c2202aba → v0.0.0-20261113113407-e3970619a1a4
- golang.org/x/net v0.62.0 → v0.63.0
- golang.org/x/term v0.47.0 → v0.48.0
- google.golang.org/genproto/* v0.0.0-20260928230214-8a89bd6388cc → v0.0.0-20261202194610-22e8acf14972 (2 modules)
- google.golang.org/grpc v1.84.0 → v1.85.0

## v1.1.33

- chore(deps): bump extension-kit to v1.13.1 and discovery-kit SDK to v1.5.1
- chore(deps): update action_kit_sdk to v1.4.3 and discovery_kit_sdk to v1.5.2
- chore(deps): update discovery_kit_sdk to v1.5.3
- chore(deps): update discovery_kit_sdk to v1.6.0
- chore: stop passing the unused token to ghcr-cleanup (#112)
- fix: stopping a maintenance window reports an error if it can't be deleted
- fix: targets no longer disappear while the extension runs its first discovery after a restart. Until that discovery has finished, the extension tells the agent that it is not ready yet instead of reporting no targets, and the agent keeps the targets it already had. Needs [agent 2.5.1](https://changelog.steadybit.com/#agent-2.5.1) or later.

## v1.1.32

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- chore(deps): bump github.com/steadybit/extension-kit
- chore: remove invalid artifacthub.io/images annotation
- ci: CLA check with a GitHub App token (#105)
- ci: restart test environments without the deployer token (#109)
- ci: stop passing unused secrets to the shared workflow (#107)

## v1.1.31

- chore(deps): bump the steadybit group with 2 updates

## v1.1.30

- chore(deps): bump golang.org/x/net to v0.62.0
- feat: show the event filters of the Instana event check in a group
- feat: the event check shows its severity and event type filters in an "Event Filter" group on platforms that support parameter groups

## v1.1.29

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- chore(deps): bump github.com/steadybit/extension-kit

## v1.1.28

- chore(deps): bump golang.org/x/net to v0.61.0

## v1.1.27

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test

## v1.1.26

- Add OpenTelemetry tracing support
- Refuse to start when a required parameter is set but empty
- Update dependencies

## v1.1.25

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test

## v1.1.24

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_test
- chore(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_test
- chore(deps): bump github.com/stretchr/testify from 1.11.1 to 1.12.1
- chore(deps): bump golang from 1.26-alpine to 1.27-alpine

## v1.1.23

- chore(deps): bump steadybit kits and drop Go patch pin (#91)
- chore(deps): bump steadybit kits and drop Go patch pin (#92)

## v1.1.22

- feat: support filtering targets out of discovery

## v1.1.21

- chore(deps): update dependencies

## v1.1.20

- ci: skip build on .trivyignore.yml-only changes [skip ci]

## v1.1.19

- chore(deps): bump github.com/steadybit/action-kit/go/action_kit_sdk
- chore(deps): bump github.com/steadybit/discovery-kit/go/discovery_kit_sdk
- chore(deps): bump github.com/steadybit/extension-kit
- chore(deps): bump go to 1.26.5 (#89)
- chore: add Claude Code workflows (#84)
- chore: silence SonarQube finding on secrets: inherit in Claude workflows
- fix: URL-escape values interpolated into Instana API requests — the maintenance-window id (derived from the experiment key) is path-escaped and the application/event query parameters are query-escaped, preventing path traversal and query-parameter injection
- fix: escape Instana API URL values and guard handler panics (#85)
- fix: guard the event check and maintenance-window actions against missing target attributes and non-numeric duration config instead of panicking
- refactor: register extension index via exthttp.RegisterRevisionedHandler (#90)

## v1.1.18

- chore(deps): bump github.com/steadybit/extension-kit
- chore(deps): bump golang.org/x/net to v0.55.0 (CVE-2026-39821) (#80)

## v1.1.17

- chore(deps): bump alpine from 3.23 to 3.24

## v1.1.16

- chore: update to go 1.26.4
- feat: add weekly auto patch-release workflow

## v1.1.15

- Support discovery group attribute via `STEADYBIT_EXTENSION_DISCOVERY_GROUP` env var (or `discovery.group` Helm value) — when set, the extension adds `steadybit.group=<value>` to every discovered target
- Update dependencies

## v1.1.14

- Bump Go to 1.26.3
- Update dependencies

## v1.1.13

- Bump Go to 1.25.9
- Support if-none-match for the extension list endpoint
- Update dependencies

## v1.1.12

- feat(chart): split image.name into image.registry + image.name
- Support global.priorityClassName
- Update alpine packages in Docker image to address CVEs
- Update dependencies

## v1.1.11

- Update dependencies

## v1.1.10

- Update dependencies

## v1.1.9

- Update dependencies

## v1.1.8

- Updated dependencies

## v1.1.7

- Updated dependencies
- add insecureSkipVerify option

##  v1.1.6

- update dependencies
- Use uid instead of name for user statement in Dockerfile

##  v1.1.5

- Set new `Technology` property in extension description
- Update dependencies (go 1.23)

## v1.1.4

- Update dependencies (go 1.22)

## v1.1.3

 - Update dependencies

## v1.1.2

 - Update dependencies

## v1.1.1

 - Update dependencies

## v1.1.0

 - Added a discovery for application perspectives
 - Added an action to create a maintenance window
 - Filter event check based on application perspective(s)
 - Events are shown in a timeline with clickable links to the event details

## v1.0.0

 - Initial release
