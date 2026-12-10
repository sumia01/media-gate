# Disposable Test Harness

The harness starts an isolated Media Gate instance for manual development checks
or deterministic release-gate tests. Each instance owns its database, runtime
cache, library, download directory, ports, processes, credentials, and logs.

## Safety Model

The default harness never inherits `backend/.env`. It configures only a local
stateful tracker and a local qBittorrent-compatible HTTP server. The fake server
accepts the production qBittorrent client protocol but never joins a torrent
network, and it refuses to create or remove payloads outside the instance's
download root.

TMDB and TVDB remain opt-in live, read-only dependencies. Pass their keys
explicitly as `HARNESS_TMDB_APIKEY` and `HARNESS_TVDB_APIKEY`; they are not
written to the manifest. Plex, Jellyfin, Discord, OpenSubtitles, FlareSolverr, and real
trackers are not configured.

Do not configure a real tracker in an instance used for download tests. Media
Gate fetches the `.torrent` from the tracker before submitting it to
qBittorrent, so a fake qBittorrent alone does not prevent a private-tracker
snatch.

## Local Usage

Local mode runs Air and Vite with hot reload. It currently targets Linux and
requires Go, Node.js, `curl`, util-linux `setsid`/`flock`, coreutils `timeout`,
Linux pidfds, and Air; install project dependencies first with `make tools` and
`npm ci` in `frontend/`.

Backend, Vite, and fake-integration ports are assigned by the kernel on every
startup. A host-global, per-user startup lock serializes allocation and service
binding across harness roots. Fixed `HARNESS_API_PORT`, `HARNESS_UI_PORT`,
and `HARNESS_FAKE_PORT` overrides remain available for debugging and fail rather
than falling through to a different port when occupied.

```bash
make harness-up
make harness-status
make harness-logs SERVICE=backend
make harness-smoke
make harness-down
make harness-destroy
```

`harness-down` preserves the database, filesystem, manifest, and logs for
inspection. `harness-destroy` removes the instance completely.

Use `HARNESS_ID` for concurrent instances:

```bash
make harness-up HARNESS_ID=download-fix
make harness-logs HARNESS_ID=download-fix SERVICE=all FOLLOW=1
make harness-destroy HARNESS_ID=download-fix
```

The generated `tmp/harness/<id>/manifest.json` contains the assigned ports and
URLs, disposable login credentials, paths, PIDs, and seeded entity IDs. Vite is
started with that frontend port and proxies `/api` to the assigned backend URL;
the seeded qBittorrent settings use the assigned fake-server URL. Logs are
available directly in `tmp/harness/<id>/logs/`:

- `backend.log`: Air output and JSON backend logs
- `frontend.log`: Vite output
- `fakes.log`: fake tracker/qBittorrent process output

Startup runs the backend's embedded schema migrations as a foreground,
migration-only step against the instance database before launching any service.
A migration error aborts startup immediately and leaves the instance logs and
filesystem available for inspection.

Each long-running service has its own session and a Linux child-subreaper that
stays alive until every process in that session has exited and been reaped.
Startup and CI commands trap interruption and failure and stop every started
session. `harness-down` and `harness-destroy` validate the recorded PID identity
and session before signalling through pidfds, including Air child process
groups, Vite, Node.js, and esbuild. Pidfds prevent a concurrently reused PID
from redirecting a teardown signal to another instance or host process.

The initial library sync queues normal metadata matching. Without an explicit
TMDB/TVDB key, that background match job reports that no API key is configured;
the seeded disk item and deterministic harness flow remain available.

## nCore NFO Viewer Verification

Run `go test -count=1 ./internal/nfo ./internal/indexer/... ./internal/api/v1`
in `backend/` for the standalone parser, fake tracker session, request
boundaries, cancellation while waiting for the indexer session, and authenticated
router.

Run `node --test src/utils/__tests__/releaseNfo.test.mjs` in `frontend/` for lazy
loading, cancellation, retry focus, and reopening.

When changing recognition, use synthetic fixtures for the supported layouts and
their ambiguous or source-only counterparts. Cover framed numbered audio fields,
source-only audio continuations, unchecked audio and subtitle cells, typed
subtitle columns with blank neighbors, wrapped lists and included sidecars, and
mixed audio/video tables. Check that BDInfo excludes source reports and that an
unconfirmed episode heading ends the previous episode's scope.
A separately authorized live NFO sample may be replayed privately to compare
summary coverage and check new claims against the source. Keep tracker bodies
out of fixtures and logs.

In a disposable browser instance, the default harness tracker can supply search
results. Intercept a local `/indexers/search` response to add a synthetic
`nfoTorrentId` to one result and intercept its `/indexers/{id}/nfo/{torrentId}`
read (the backend route is covered against a separate loopback tracker in the Go
tests). Check that opening the search sends no NFO request; opening its
**Audio & subtitles** button shows the reported release and episode tracks.
Open **Original NFO** and verify long lines scroll inside the dialog and markup
is displayed as text. Return a 502 for the first NFO request and hold the retry
pending; activate **Retry** with the keyboard and press Escape. Only the NFO
dialog should close, leaving the search results and returning focus to the
release's trigger. Verify no-result, retry and close behavior at desktop,
sidebar-visible tablet, portrait mobile and short landscape sizes. Use separate
smoke tests for downloads, and stop the instance with `make harness-down`.

## Watched Poster Verification

Use a fresh task-specific instance without live metadata keys. For a deterministic
browser check, intercept only that local instance's watched-list, external-detail,
and image responses with synthetic fixtures (`items` plus `hasMore: false` for a
single list page). Include an unlinked entry with a
legacy local filename (`52.jpg`), a linked entry whose cached image returns 404,
a valid external image, and a provider failure. Verify recovered images and the
failure placeholder at desktop, sidebar-visible tablet, and mobile sizes, with
unchanged card bounds and no horizontal overflow. Leave the page while a detail
response is pending and verify cancellation/no late updates. No watched mutations
or live integrations are required; the ordinary smoke does not cover this flow.

Run `node --test src/composables/__tests__/watchedPosters.test.mjs` in `frontend/`
for exact-identity sharing, bounded concurrency, image fallback, failure and
unmount regressions, plus the full frontend tests/type-check/lint/build. Stop the
instance with `make harness-down HARNESS_ID=<name>`.

## Watched Lazy-Load Verification

Start a fresh task-specific instance without live provider keys. Create more than
60 synthetic watched entries through its authenticated API; use only local fake
image URLs and intercept artwork/external-detail responses if necessary. Verify:

- The first grid read requests `/watched?limit=30`, not the full badge list. Only
  30 cards appear until the sentinel is approached; later reads use the returned
  `before` cursor and append without replacing existing cards or changing scroll.
- Scrolling loads subsequent pages, a tall underfilled viewport continues after
  the observer rearms, and the final page stops further reads. The Load more button
  works without relying on the observer. Poster repair never queries unloaded rows.
- Intercept an initial or append read with a 502/network failure. Show Retry,
  preserve already-loaded cards, do not retry in an observer loop, and reuse the
  same cursor on explicit retry.
- Remove a loaded title, including the previous page's cursor anchor, then load
  the next page: no unseen title is skipped. Failed removal retains the card and
  shows an error. Leave with a page request pending and verify abort/no late cards.
- Check desktop, sidebar-visible tablet, portrait mobile and short landscape
  layouts for reachable status/actions and no horizontal overflow. Use a second
  disposable user plus shared/per-user mode to check visibility before pagination;
  unpaged `/watched` must still supply all visible entries to badges.

Focused commands:

```bash
# In backend/
go test -count=1 ./internal/watched ./internal/store/sqlite ./internal/api/v1
# In frontend/
node --test src/utils/__tests__/watchedPaging.test.mjs src/composables/__tests__/discover.test.mjs src/composables/__tests__/watchedPosters.test.mjs
```

Run the ordinary fake tracker/qBittorrent smoke separately; it does not cover
Watched paging. Stop the instance and retain artifacts with
`make harness-down HARNESS_ID=<name>`.

## Queue Shutdown Verification

Library sync/match queue admission closes at the start of graceful shutdown,
before HTTP drain. New submissions are rejected, waiting jobs are discarded, and
only the active job finishes before event-bus/database teardown. A successful
sync cannot enqueue its automatic match during shutdown. Full/stopping queue
submissions use HTTP 503; duplicate type/library jobs keep HTTP 409. Pending work
is in memory and is not resumed after restart; see
[ADR-152](DECISIONS.md#adr-152-active-job-only-queue-shutdown-and-owned-status-snapshots).

Run `go test -race -count=1 ./internal/worker ./internal/jobqueue` in `backend/`
for controlled process/history gates, concurrent readers/admission, and real
SQLite persistence followed by bus/database closure. The ordinary smoke verifies
normal queue composition but does not by itself prove active-job shutdown.

For a separate application shutdown check, use a fresh task-specific harness,
add synthetic files only under its library root, and queue a sync plus waiting
jobs while the sync is visibly running. Send exactly one identity-checked
SIGTERM to the actual backend child (not the supervisor/session), using the
instance's `bin/harness-signal --leader <backend-pid> --start-time <start-ticks>
--signal TERM --target-only`. Verify the PID's executable, parent/session, and
start time against that instance before signaling. Wait for backend shutdown,
then run `make harness-down HARNESS_ID=<name>` for remaining services. Retain its
database/logs and verify the active job completed after shutdown began, its
terminal record exists, and waiting jobs never ran or gained terminal history.
The workload must last through shutdown initiation; an already-finished job is
not evidence of in-flight draining. Never use production data or live metadata
keys for this check.

**Current teardown limitation:** Session-wide `harness-down` can deliver SIGTERM
directly and again through supervisor forwarding. The app deliberately restores
default handling after its first signal, so a second can force-quit active work.
The resulting teardown success is not proof of graceful draining. Keep this
harness signaling fix separate from the queue policy; ordinary smoke remains
useful, and the single-target procedure above avoids duplicate delivery for the
in-flight check.

## Media Settings Mutation Verification

For changes to `PATCH /media/{id}` or the standalone season/episode monitor PUT
endpoints, start a fresh task-specific instance and use only its manifest URLs,
disposable users, and library paths. No live metadata
keys are needed. The ordinary smoke remains a separate search-to-import check;
it does not exercise settings transactions by itself.

- Sign in as the seeded admin and create a quality profile plus an ordinary user
  through the API. Verify that the ordinary user can still edit media settings;
  absent authentication must remain unauthorized.
- Save a profile, mixed-case/duplicate release keywords, explicit
  `forceRelease: false`, and monitoring changes. Refetch the item, requester list, and activity:
  values must persist, keywords must be canonical, and monitoring/settings rows
  from the same save must share an operation ID.
- Repeat the same settings and verify no duplicate activity/request attribution.
  Try a missing item/profile and check the existing distinct 404 messages and
  unchanged saved state.
- Use a series fixture under the disposable library root for mixed season and
  episode updates. Verify season-reset-before-episode-override ordering, parent
  disable clearing overrides, and omitted versus explicit empty monitor lists.
- Exercise `PUT /media/{id}/season-monitors/{seasonNumber}` and
  `PUT /media/{id}/episodes/{seasonNumber}/{episodeNumber}/monitor` as an ordinary
  user. A same-value season save still removes its episode overrides; an episode
  save must preserve siblings. Verify create/update responses, no-op history,
  fresh parent timestamps after refetch, missing-item 404s, and absent-auth 401s.
  Child settings while parent monitoring is off must not attribute new requests.
- Check private keyword suggestions from both accounts and request/activity SSE
  hints after successful saves. SQLite fault-injection tests, not smoke success,
  establish rollback on keyword, child/parent writes, override clearing,
  attribution, activity, or transaction failure.

Run `go test -count=1 ./internal/media ./internal/api/v1 ./internal/sync ./internal/monitor`
in `backend/` for the focused service/HTTP and monitor-freshness regressions. Stop the instance with
`make harness-down HARNESS_ID=<name>` and retain diagnostics when needed. See
[ADR-153](DECISIONS.md#adr-153-own-media-settings-mutations-in-the-media-service).

## Media Server Refresh Verification

Use a fresh task-specific instance and local fake Plex/Jellyfin HTTP servers;
never point routine checks at a homelab server. The standard harness does not
configure these servers. Keep fake tracker and fake qBittorrent enabled for imports.
When verifying a built binary, finish `make build` first, then run:

```bash
make harness-up HARNESS_ID=media-server-check HARNESS_MODE=ci HARNESS_BINARY="$PWD/media-gate"
```

- Configure each server through its Libraries tab. Jellyfin's fake must implement
  authenticated `GET /Library/VirtualFolders` and `POST /Items/{id}/Refresh`;
  Plex uses `/library/sections` and `/library/sections/{id}/refresh`.
- Jellyfin's fake must require `Authorization: MediaBrowser Token="…"` and return
  401 for missing/wrong credentials or legacy-only `X-Emby-Token` requests. This
  covers servers configured with `EnableLegacyAuthorization=false`.
- Test unsaved and saved credentials, masking after save, mapping suggestions,
  saving and removing mappings, and successful/failed manual refresh feedback.
- Verify each top-level toggle persists independently through reloads. Disabled
  automatic refresh must make no scan requests; disabled manual refresh returns
  HTTP 409. Connection testing and mapping edits remain available.
- Enable both servers, save mappings, then run `make harness-smoke` on this fresh
  instance and verify each fake receives a debounced refresh after import. Disable
  one server and remove imported files through the API; only the enabled server
  should receive a deletion refresh. Re-enable and verify the mapping is retained.
- Verify anonymous HTTP 401 and ordinary-user 403 on settings, connection tests,
  library listings, mappings, and refresh endpoints. The generated strict router
  passes capitalized Go method names; admin middleware normalizes them before
  checking the OpenAPI operation-ID allowlist.
- Also check ordinary-user media workflows: `GET /media-profiles` and
  `GET /indexers/options` must succeed, with the latter containing only enabled
  IDs/names. Profile/indexer mutations and full indexer configuration must remain
  forbidden. On a matched item's detail page, quality profiles and indexer choices
  must be available and manual searches must retain the item's profile ID.
- Ordinary users must neither see the global auto-subtitles control nor request
  `/settings` from media details. As an admin, fail the settings read/save and verify
  unavailable/retry feedback and preservation of the last successfully saved toggle.
- Delay a media-server mapping reload, change and save the connection, then release
  the old response (also test old errors). Only the current server's options/mappings
  may remain; an old completion must not clear the current loading indicator.
- Check both tabs at desktop, sidebar-visible tablet, mobile, and short heights;
  inputs, toggles, mapping selectors, and action buttons must remain reachable.

Focused checks: `go test -count=1 ./internal/integration/jellyfin ./internal/integration/mediaserver ./internal/mediarefresh ./internal/settings ./internal/api/v1`
and `go test -race -count=1 ./internal/mediarefresh ./internal/integration/jellyfin ./internal/api/v1`
in `backend/`, plus `npm test` in `frontend/`. Stop the instance with
`make harness-down HARNESS_ID=media-server-check` and stop any extra fake servers.
Keep failed-instance artifacts. Do not run builds (which replace generated files
and frontend dependencies) concurrently with local Air/Vite interaction or lint.

## Fake Controls

New torrents start in qBittorrent's downloading state. They can be advanced or
failed without any external I/O:

```bash
make harness-complete
make harness-error
make harness-reset-fakes
```

The fake control state is also available at the `fakeUrl` from the manifest:

```text
GET  /_harness/health
GET  /_harness/state
POST /_harness/complete
POST /_harness/error
POST /_harness/reset
```

`make harness-smoke` verifies the frontend endpoint, login, fake tracker search,
torrent fetch and submission, completion, import, and resulting library file.
Run it on a fresh instance because it intentionally creates a download.

## CI And Release Gates

CI mode builds and runs the production-style single binary instead of Air and
Vite:

```bash
make harness-ci
```

The command creates a unique instance, runs the deterministic smoke flow, and
destroys it on success. On failure it attempts teardown and retains the instance
directory for diagnosis. Do not upload raw instances, manifests, databases, or
environment files; any exported diagnostics must be an explicitly reviewed,
redacted log-only selection. Set `HARNESS_BINARY=/path/to/media-gate` when the
pipeline already built the binary.

### Backend pull-request checks

[Backend checks](../.github/workflows/backend-checks.yml) is a non-publishing
Linux workflow triggered by pushes to `main`, pull requests, and manual dispatch.
Direct-main pushes are checked without a PR; other branch pushes and tag pushes
do not trigger this workflow by themselves. Updating an open PR still triggers
another check. Manual dispatch requires the workflow file to exist on the default
branch.

The job selects Go from `backend/go.mod` and Node.js 24, then runs:

1. Root `make tools`, frontend `npm ci`, and root `make build`, in that order.
   Generation and real embedded assets are required before whole-backend tests.
2. `go test -count=1 ./...` and `golangci-lint run --timeout=5m ./...` in
   `backend/`. The job separately installs golangci-lint v1.64.8 from source with
   the selected Go toolchain, retaining the existing default lint rules.
3. Root `make harness-ci` with a unique `HARNESS_ID` and an absolute
   `HARNESS_BINARY` pointing at the already-built application. Both fake
   integrations are used; live provider keys are empty.

The workflow grants read-only repository permissions, does not persist checkout
credentials, bounds job/step execution, and always attempts a final
`make harness-down` for its instance. Successful instances are removed; failure
files remain on the runner for diagnosis, but no harness artifacts are uploaded.
Hosted runner storage is ephemeral, so those files are not durable CI artifacts.

This gate includes frontend type-check/build, not frontend tests/lint. It does
not configure required checks or branch protection, gate the separate tagged
release workflow, or replace targeted race, browser, or feature-specific checks.
A successful smoke does not prove cleanup during forced runner termination or
shutdown with in-flight work. Air's existing `@latest` install remains unpinned;
future Go/linter compatibility must be revalidated. See
[ADR-151](DECISIONS.md#adr-151-separate-non-publishing-backend-pull-request-verification).

### Release-gate guidance

A release pipeline should keep deterministic and live checks separate:

```text
backend tests with -count=1
frontend type-check, tests, and lint
production build
make harness-ci (or HARNESS_BINARY=... harness/harness.sh ci)
release packaging
```

Only deterministic fake-backed tests should block a release. Checks against
TMDB, TVDB, or real trackers should run manually or on a schedule because rate
limits and provider outages are not Media Gate regressions.

Use the harness when a change affects UI/API interaction, authentication, SSE,
database migrations, worker lifecycle, filesystem imports, integration
protocols, or multi-service behavior. Unit tests remain the faster and more
useful signal for isolated parsers, helpers, and pure service logic.
