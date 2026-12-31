# Media Gate — Roadmap

## Phase 0: Project Skeleton ✅
- [x] Go module init (`go mod init`)
- [x] Vue 3 + TypeScript project init (frontend/)
- [x] Minimal OpenAPI spec (health endpoint)
- [x] oapi-codegen setup (strict server generation)
- [x] Frontend API client generation from OpenAPI spec
- [x] Go server serving the embedded Vue SPA
- [x] Makefile for full build pipeline (`build`, `generate`, `dev`, `tools`, `clean`)
- [x] GORM setup with Store interface + SQLite driver
- [x] Basic slog configuration
- [x] API versioning (`/api/v1` routes, `internal/api/v1/` package)
- [x] Nested config structure (api/db/log groups)
- [x] Dev workflow: Air (Go hot-reload) + Vite (frontend HMR)

## Phase 0.5: Frontend Layout ✅
- [x] App shell layout — sidebar + topbar + content area
- [x] Modular component architecture (layout/ + media/ separation)
- [x] Collapsible sidebar navigation
- [x] Search bar in topbar
- [x] Responsive media card grid with poster images
- [x] Dummy data with real TMDB posters for visual prototyping

## Phase 0.75: Libraries & Catalog Sync ✅
- [x] Library CRUD — API endpoints, store layer, service with basePath guard
- [x] Folder browser component for visual path selection
- [x] Libraries admin page (add/edit/delete/scan)
- [x] MediaItem model — tracks folders within a library (title, year, status)
- [x] Sync service — reads library directory, creates/removes MediaItem records
- [x] In-memory job queue with single worker goroutine and duplicate prevention
- [x] API: `GET /libraries/{id}/media`, `POST /libraries/{id}/sync`, `GET /jobs`
- [x] Library detail view with media item grid and sync button
- [x] Dynamic sidebar — fetches libraries from API, shows per-library nav items
- [x] Topbar sync status icon with jobs dropdown panel
- [x] Auto-reload media items when library sync completes (per-library callback)
- [x] Cascade delete media items when library is deleted

## Phase 1a: TMDB/TVDB Integration & Settings ✅
- [x] TMDB client — API v3 integration (search movie/TV, get details, test connection)
- [x] TVDB client — API v4 integration (JWT auth, search series, get details, test connection)
- [x] Settings system — DB-backed settings with sensitive value masking, Settings UI
- [x] Connection test — test API keys on-the-fly (unsaved) or from saved settings
- [x] Media matching — auto-match MediaItems to TMDB/TVDB entries, manual match UI
- [x] Job history persistence — completed/failed jobs stored in SQLite (survives restarts)

## Phase 1b: Core Media Management ⬜
- [x] Rich media detail page (poster, overview, ratings, genres, match info)
- [x] Add media to library — search TMDB/TVDB from library detail page, add as requested item with full metadata
- [x] Delete requested media items (with metadata + poster cleanup)
- [x] Global search bar in topbar triggers add-media panel on library pages
- [x] Global search rework — search overlay with movie/series toggle, media preview page, "Add to Library" modal with library picker, Esc to close
- [x] Entity model redesign — split logical media (MediaItem) from physical files (MediaFile), add QualityProfile and SeasonMonitor models, quality profile CRUD API
- [x] Update media item endpoint (`PATCH /media/{id}`) — assign quality profile, toggle monitored (auto-grab)
- [x] Quality profile selector on media detail page
- [x] Cast & crew display on media detail page
- [x] Collapsible files list on media detail page (collapsed by default)
- [x] Season lists collapsed by default on media detail page
- [x] Media detail top bar — actions, settings & quality profile moved to header row alongside back nav
- [x] IMDb ID tracking — extracted from TMDB/TVDB during matching, stored on MediaMetadata, displayed on media detail page with link
- [x] Match mode modal — library match button offers "unmatched only" or "full re-match all" via modal

## Phase 2: Indexer Integration (Prowlarr replacement) ✅
- [x] Cardigann YAML engine (parse + execute Prowlarr indexer definitions)
- [x] Built-in indexer definitions (ncore.yml embedded via go:embed)
- [x] Remote indexer definitions — fetch ~550 Prowlarr/Indexers v11 YAML definitions from GitHub tarball, disk cache with 24h TTL, background refresh worker, embedded fallback when offline
- [x] Cardigann `ErrorBlock.Message` flexible parsing (string or `{text: "..."}` map form for v11 compatibility)
- [x] Indexer CRUD (store model, service, API endpoints)
- [x] Multi-indexer search with parallel execution
- [x] Indexer connection testing
- [x] Indexer management UI (frontend)
- [x] Search results UI (frontend)
- [x] Per-indexer seeding rules (seedMinRatio, seedMinTime)
- [x] "Try it out" modal — meta search + indexer search from indexer management page
- [x] On-demand nCore NFO viewer in manual results — reported audio/subtitle languages, forced flags, explicit episode scope, and original text ([ADR-156](DECISIONS.md#adr-156-on-demand-ncore-nfo-inspection))
- [x] Expand NFO recognition for compact audio continuations, Hungarian labels, and track tables while keeping unsupported layouts and ambiguous subtitle references unknown.
- [x] Use the larger NFO sample to recognize marked subtitle cells, Dolby TrueHD, and release-name headers for individual episode blocks.
- [x] Recognize explicit abbreviated fields, BDInfo track tables, and additional framed layouts from the 160-NFO sample.
- [x] Preserve wrapped subtitle lists and confirmed sidecar files while excluding unchecked tracks, source-disc reports, and ambiguous episode assignments.
- [x] Extract NFO track recognition into `internal/nfo` for reuse with text from any source.
- [x] Recognize dotted audio track numbers (`Audio.1`, `Audio.2`) in framed NFOs.
- [x] Recognize bracketed codec lists (`Audio: [AC3/DTS] HuN 5.1 448, EnG 5.1 1509`) and additive forced entries (`Subtitle: HuN + Forced, EnG`) in compact NFO rows.
- [x] Prowlarr v11 regex and templated filter compatibility — `regexp2` fallback with bounded timeout for .NET lookarounds, dependency-ordered field evaluation, and filter argument template rendering ([ADR-157](DECISIONS.md#adr-157-prowlarr-regex-and-templated-filter-compatibility)).
- [ ] **Low priority:** The nCore NFO parser in `v0.52.1` is sufficient for now. Revisit format coverage when new examples show missed or misclassified tracks. The last replay found both audio and subtitles in 136 of 160 NFOs; leave ambiguous entries unknown ([ADR-156](DECISIONS.md#adr-156-on-demand-ncore-nfo-inspection)).

## Phase 3: Download Management (Sonarr/Radarr replacement) ✅
- [x] Download model + CRUD API (persistent Download records, POST/GET/PUT /downloads)
- [x] IndexerSearchModal — search indexers from media detail page with indexer dropdown
- [x] Search result season/episode matching — parse SxxExx from torrent titles, sort and highlight full (season+episode) and partial (season) matches in IndexerSearchModal
- [x] Quality profile match indicator — yellow star on search results matching media item's profile (resolution + source)
- [x] Search buttons at item, season, and episode level (EpisodeGrid)
- [x] Episode download status display (computed from Download records, shown in EpisodeGrid)
- [x] Auto-refresh episode list when closing search modal after adding downloads
- [x] qBittorrent API integration (client adapter, settings UI, connection test)
- [x] Download path setting (FolderBrowser selection, mutual exclusion with library paths)
- [x] Download queue management (server worker: send pending → qBit, poll status, seeding rules)
- [x] Download status monitoring (poll qBittorrent, update Download records)
- [x] Authenticated torrent fetch (indexer session cookies, two-step download.selectors resolution)
- [x] qBittorrent category setting (auto-create, defaults to media-gate-dl)
- [x] Download path fix (savepath + downloadPath + useAutoTMM=false for qBit 4.4+)
- [x] Duplicate torrent handling (reuse existing torrent in qBit on retry)
- [x] Downloads section on media detail page (list, progress, retry/delete/replace, torrent file tree)
- [x] DELETE /downloads/{id} endpoint (removes from DB + qBit, optional deleteFiles param)
- [x] Real-time progress/speed enrichment on download list (server-side qBit polling)
- [x] Import worker — hardlink/copy completed downloads into library, create MediaFile records
- [x] Seed cleanup worker — monitor seeding obligations, remove torrents from qBit when met
- [x] Full delete — remove torrents from qBit, imported library files, empty dirs, poster, and cascade DB records
- [x] Post-import resync — trigger ResyncMediaItem after import, frontend auto-refreshes file list on status transition
- [x] FK constraint rebuild migration — startup detects missing FK constraints and rebuilds tables
- [x] Startup integrity checks — orphan record cleanup, torrent hash reconciliation with qBit client
- [x] Download status lifecycle: pending → downloading → downloaded → importing → seeding → completed
- [x] Release folder isolation — each import creates a release subfolder, companion files (subtitles, NFO, images) imported alongside video
- [x] Event bus + SSE — internal event bus (Go channels) with typed events for download lifecycle, library sync/match, media item changes; SSE endpoint for real-time frontend push; replaced polling in useJobQueue, DownloadList, LibraryDetailView, MediaDetailView
- [x] Media item status recalculation — auto-recalc after import, download delete, and re-match based on file presence (available/partial/requested/missing); poster shown for all matched statuses; episode list auto-refreshes on download changes
- [x] Path traversal protection — basePath validation on library/settings/importer; torrent file name validation during import; comprehensive test suite (69 cases)
- [x] Auto-grab monitor worker — background worker polls every 15min for monitored items, searches indexers by IMDb ID with quality profile filtering, auto-creates downloads for released movies and aired episodes
- [x] Season pack preference setting — global setting (prefer_packs/prefer_episodes/packs_only) controls season pack vs individual episode download strategy with 70% threshold
- [x] Season monitor API — per-season monitored toggle (GET/PUT /media/{id}/season-monitors/{seasonNumber})
- [x] Auto-grab UI — monitored toggle on media detail page, "Searching for Xd" indicator, per-season monitored badges in episode grid, release date in stats grid
- [x] Atomic Add-to-Library — external episode prefetch endpoint, extended AddMediaRequest with seasonMonitors/monitored/mediaProfileId, DB transaction wrapping entire create flow (Store.WithTx), fully client-side modal until final submit
- [x] Season monitor modal on enable — toggling monitor ON for a series shows season selector modal (reuses season data from episodes endpoint), PATCH /media/{id} extended with seasonMonitors for atomic upsert, skip season step in Add-to-Library when unmonitored
- [x] Configurable worker poll intervals — DB settings for monitor/download/importer intervals with live notification and dynamic ticker reset, frontend Settings UI
- [x] Typed settings API — replaced generic key-value array with explicit typed fields per setting (string/integer/enum), eliminating stringly-typed bugs
- [x] Auto-download based on watchlist (implemented as auto-grab monitor worker)

## Phase 4: Request System (Overseerr replacement) ✅
- [x] Requested media items (source: request, status: requested) — foundation
- [x] Scoped requester attribution — distinguish title, whole-series, future-season, season, and direct episode intent; attribute later monitoring enable transitions to the acting user; show a cumulative requester summary while retaining detailed scope history; merge repeat requests idempotently
- [x] Quality profiles model + CRUD API (data model ready, frontend deferred)
- [x] Quality profile assignment on media detail page (dropdown + PATCH endpoint)
- [x] MediaFile model for multi-copy/multi-quality file tracking
- [x] SeasonMonitor model for per-season monitoring
- [x] Quality profile UI (list/create/edit)
- [x] Multi-copy handling (same media in different qualities)
- [x] Series episode tracking (which seasons/episodes are present/missing)
- [x] Season bundles vs standalone episodes vs complete series downloads (implemented as season pack preference setting with prefer_packs/prefer_episodes/packs_only modes)
- [x] Library Copies UI — completed downloads split into dedicated section on media detail page, per-release delete with inline confirmation (reuses existing cleanupImportedFiles backend logic)
- [x] User management — email/password auth with JWT access tokens + refresh token rotation, bcrypt hashing, remember-me, HTTP-only cookie refresh tokens, auth middleware on all API routes, SSE token query param fallback, default user bootstrap from env vars, login/profile/change-password/user-list/register/delete views

## Phase 4.5: Security Hardening ✅
- [x] AES-256-GCM encryption for sensitive settings (API keys, passwords) at rest in the database
- [x] Master key via environment variable (`MEDIAGATE_SECRET_KEY`) — SHA-256 key derivation, plaintext fallback for dev mode
- [x] Unified secrets management — indexer credentials (password-type fields) migrated from `Indexer.Settings` JSON to shared `Settings` table with `indexer:{id}:{field}` key pattern
- [x] `internal/crypto` package — stdlib-only AES-256-GCM with `enc:` prefix format for migration detection
- [x] Idempotent startup migrations — `MigrateEncryption` (plaintext → encrypted) and `MigrateCredentials` (Indexer JSON → Settings table)

## Phase 4.6: Initial Setup Wizard ✅
- [x] Setup wizard / onboarding flow — 6-step guided setup on first launch (account, base path, torrent client, indexer, TMDB, TVDB)
- [x] `POST /api/v1/auth/setup` — unauthenticated first-user creation with auto-login
- [x] `GET /api/v1/setup/status` — onboarding state endpoint (needsSetup, step, completed)
- [x] Dynamic library base path — `LIBRARY_BASEPATH` moved from env-only to DB-backed setting with env fallback (`BasePathProvider` interface)
- [x] Server starts without users — lenient `Bootstrap()` logs info instead of erroring when no users and no env vars
- [x] Frontend router guard redirects all routes to `/setup` when onboarding incomplete
- [x] Existing installations auto-detected as completed (users exist → wizard never shown)
- [x] Progress persistence — wizard resumes at correct step on page refresh via `onboarding_step` setting

## Phase 4.7: Discover Page ✅
- [x] TMDB client extensions — `TrendingAll(timeWindow)`, `PopularMovies()`, `PopularTV()` methods with `VoteAverage` field on result types
- [x] Store method — `ListRecentMediaItems(limit)` for cross-library recently added query
- [x] 4 new API endpoints — `GET /discover/recently-added`, `/discover/trending`, `/discover/popular-movies`, `/discover/popular-series`
- [x] `DiscoverItem` schema in OpenAPI — source, externalId, title, overview, year, posterUrl, mediaType, rating
- [x] Discover handlers — graceful degradation (empty array when TMDB key not configured)
- [x] HomeView rewrite — 4 sections with independent loading, skeleton placeholders, click navigation to media detail / external preview
- [x] Removed static demo data (`dummyData.ts`, `MediaCardA.vue`)

## Phase 4.8: Cardigann Engine Hardening ✅
- [x] Cookie-based login (`login.method: cookie`) — cookie string injection into HTTP client jar + session verification
- [x] Character encoding support — `readBody()` converts non-UTF-8 responses (e.g. ISO-8859-2) via `golang.org/x/text/encoding/ianaindex`
- [x] URL building fix — proper `&` separator between encoded params and `$raw` suffix
- [x] Search path template rendering — `RenderTemplate` on `search.paths[].path` for dynamic URLs
- [x] Browser User-Agent header — `uaTransport` RoundTripper injects Chrome UA on all requests
- [x] Field `default` support — `FieldDef.Default` with template rendering referencing `.Result`
- [x] Search headers support — `search.headers` with template rendering (e.g. `x-milkie-auth: {{ .Config.apikey }}`)
- [x] JSON response parsing — `response: type: json` detection, `resolveJSONPath` for dot-path/array-index/parent traversal, `jsonValueToString` with proper number/bool formatting, `parseRowsJSON` handling flat arrays, root arrays, attribute sub-objects, and nested arrays with `multiple: true`
- [x] FlareSolverr integration — global URL setting, `doRequest()` wrapper routing GET requests through FlareSolverr `/v1` API for Cloudflare-protected indexers, cookie injection from solved responses, Settings UI with test connection, indexer form warning when FlareSolverr needed but not configured
- [x] Fuzzy-searchable dropdown for indexer definition picker
- [x] Info settings display — read-only `info_*` type settings shown in indexer add/edit form
- [x] Indexer test button scoping — test result shown only next to the tested indexer
- [x] Try-it-out query fix — candidate title sent alongside IMDB ID for indexers that don't support IMDB search
- [x] Try-it-out modal overflow fix — scrollable results within fixed-height modal
- [x] Media detail search query fix — IndexerSearchModal now sends title (without year suffix) as text query fallback for indexers that don't support IMDB search
- [x] Download retry with exponential backoff — automatic retry (5 attempts, 30s→1h backoff) for transient failures (qBit unreachable, indexer fetch errors), qBit health check skips send pass when offline, manual retry resets state, UI shows last error and retry countdown

## Phase 4.9: Download Retry Resilience ✅
- [x] Download retry with exponential backoff (30s, 2m, 10m, 30m, 1h — max 5 retries)
- [x] qBit health check before send pass — skip entirely when unreachable, don't consume retries
- [x] `RetryCount`, `NextRetryAt`, `LastError` fields on Download model + SQLite DDL
- [x] Manual retry resets retry state (count, backoff, error)
- [x] Frontend shows last error for failed downloads, retry count and countdown for pending downloads in backoff
- [x] OpenAPI schema updated with retry fields

## Phase 5.0: Cross-Platform Prod Builds ✅
- [x] Pure-Go SQLite driver (`glebarez/sqlite` replacing CGO-dependent `mattn/go-sqlite3`)
- [x] `Dockerfile.build` — multi-stage builder (Node frontend + Go cross-compile, `--output` extraction)
- [x] Makefile targets: `build-linux-amd64`, `build-darwin-arm64`, `build-windows-amd64`, `build-all`
- [x] All builds use `CGO_ENABLED=0` — no C compiler or SDK required
- [x] TypeScript strict mode fixes (setup wizard `ConnectionTestResult`, layout `noUncheckedIndexedAccess`)

## Phase 5.1: Profile Test Search ⬜
- [x] `GET /media-profiles/{id}/test-search` API endpoint — searches indexers and applies profile filter server-side
- [x] Shared `indexer.FilterByProfile` function (`internal/indexer/filter.go`) — single source of truth for profile-based result filtering, used by both monitor auto-grab and test-search endpoint
- [x] `ProfileTestSearchResult` OpenAPI schema — returns profile name, total/filtered counts, filtered torrent results
- [x] `TestProfileModal.vue` — 3-step wizard modal (TMDB/TVDB media search → season selection for series → filtered indexer results with auto-grab pick highlighted)
- [x] "Test" button on each profile row in the Profiles page
- [ ] Optional: IMDb ID passthrough for more precise indexer search
- [ ] Optional: Season dropdown from external media detail

## Phase 5.2: CI/CD & Proxmox LXC Deployment ⬜
- [x] GitHub Actions release workflow — `v*` tag push triggers frontend build + Go cross-compile for 3 platforms, creates GitHub Release with binary assets
- [x] Public Gist sync — deploy script auto-published to Gist on each release for easy access from Proxmox hosts
- [x] Proxmox LXC deploy script — interactive `pct create` with Debian 12, binary download via GitHub PAT, systemd service, security hardening
- [x] Optional CIFS NAS mount — credentials file, fstab entry, mount verification
- [x] DB migration support — `pct push` existing DB + matching secret key for container rebuilds/host moves
- [x] In-place update script — `media-gate-update` downloads latest (or specific) release, swaps binary, restarts service
- [ ] GitHub repo: add `GIST_TOKEN` secret (PAT with `gist` scope)
- [ ] GitHub repo: first `git tag v1.0.0 && git push --tags` to test pipeline

## Phase 5.4: Observability & Polish ⬜
- [x] OpenTelemetry tracing — always-on instrumentation (HTTP, GORM, workers) with noop/real TracerProvider hot-swap
- [x] Runtime-configurable OTel via Settings UI (enable/disable, OTLP endpoint, service name) — changes take effect immediately without restart
- [x] Shared instrumented HTTP client across all integrations (TMDB, TVDB, qBit, OpenSubtitles, Discord, FlareSolverr)
- [x] Structured log export via OpenTelemetry — slog records tee'd to OTLP backend via `otelslog` bridge, configurable minimum log level (debug/info/warn/error), independent of stdout log level
- [x] Log level setting in Settings UI — dropdown in Observability section
- [ ] Dashboard / monitoring integration
- [ ] Postgres driver implementation

## Phase 5.3: Branding ✅
- [x] Custom logo image (`small_logo.png`) replacing text "MG" placeholder on login, setup wizard, and sidebar
- [x] Page title set to "MediaGate"
- [x] Brand text color matched to logo inner line color (`#c4b5fd`) with subtle white glow effect
- [x] Consistent branding across all entry points (login, setup, sidebar header)

## Phase 5.5: Backend directory restructuring ✅
- [x] Move all Go backend files (`cmd/`, `internal/`, `go.mod`, `go.sum`, `.air.toml`, `.env.example`) into `backend/` subdirectory
- [x] Move `frontend/embed.go` to `backend/frontend/embed.go` (must stay within Go module root)
- [x] Keep `api/` at repo root (shared by backend go:generate and frontend openapi-typescript)
- [x] Update Makefile, Dockerfile.build, GitHub Actions, .air.toml, .gitignore for new paths
- [x] Go import paths unchanged (module root = `backend/`, module name unchanged)

## Phase 5.6: Security hardening round 2 ✅
→ See ADR-075, ADR-117
- [x] Admin role system (`IsAdmin` bool on User model, migration V7 promotes first user)
- [x] Centralized `AdminMiddleware` — operationID-based `StrictMiddlewareFunc` guards ~40 operations
- [x] Manual handler admin guard (DB export has inline `IsUserAdmin` check)
- [x] Self-delete prevention (`DeleteUser` returns 403 when user targets themselves)
- [x] Frontend admin enforcement: router guards (`meta.admin`), sidebar filtering (`visibleBottom`), UI element hiding
- [x] XSS sanitization — DOMParser-based allowlist sanitizer (`frontend/src/utils/sanitize.ts`) for indexer description HTML

## Phase 5.7: Dead code cleanup ✅
- [x] Remove unused exported methods: `RevokeAllUserTokens`, `BroadcastJSON`, `AddTorrent`/`extractHash`/`btihRegexp`/`postMultipart`, `Caps()`
- [x] Remove unused event constants: `ImportStarted`, `MediaItemSynced`, `MediaItemRemoved`, `MediaItemDeleteReq`, `MediaItemDeletePayload`
- [x] Remove dead struct field: `SearchResult.Description`
- [x] Verified: Cardigann YAML schema fields and template-consumed fields are NOT dead (used at runtime by external definitions)

## Phase 5.8: Code duplication cleanup ✅
→ See ADR-078
- [x] Shared `qbittorrent.Provider` replacing 4 duplicate `getClient()` implementations, with settings invalidation
- [x] Generic `worker.Loop` replacing 3 identical Start/Stop/run patterns in download/importer/monitor
- [x] `indexer.FilterByMediaProfile` replacing 2 duplicate unmarshal+filter callsites
- [x] Indexer definition refresh worker migrated from hand-rolled ticker to `worker.Loop` (now all 6 periodic workers use the same pattern)
- [x] Unified discover handlers (`fetchDiscover` helper + `toDiscoverItem` converter) replacing 3+3 duplicates
- [x] Shared `dateutil.ParseYear` replacing 2 divergent implementations
- [x] Cached TMDB/TVDB clients in matching.Service replacing 6 inline `NewClient` calls
- [x] `applyProfileFields` merging 85%-identical create/update profile functions
- [x] `derefString` helper replacing duplicated optional `*string` deref blocks

## Phase 6.0: Mobile responsive UI ✅
→ See ADR-080
- [x] Sidebar: auto-collapsed on mobile (<768px), overlay with backdrop, hamburger in topbar
- [x] Reduced main content padding on mobile (p-4 vs p-8)
- [x] Library detail view: header wraps to column layout, buttons flex-wrap, path hidden
- [x] Media detail page: stacked hero (poster above info), action bar wraps, Unmatch/Delete hidden, cast/crew/external links/files hidden
- [x] Discover/preview page: same stacked hero treatment, cast/crew/external links hidden
- [x] Torrent result lists: card layout on mobile (title row + size/S/L/indexer/icon-actions row), table preserved on desktop
- [x] Removed freeleech/volume labels (`volumeLabel`) from all torrent result lists (desktop + mobile)

## Phase 6.1: Metadata refresh worker ✅
→ See ADR-081, ADR-118, ADR-119
- [x] `metarefresh.Service` with `worker.Loop` — periodic TMDB/TVDB check for new seasons on monitored series
- [x] `matching.RefreshSeriesMetadata` — compares stored vs external season count, fetches only new seasons (no delete+recreate)
- [x] Episode backfill on last known season — when season count is unchanged, re-fetches episode list for the last known season and inserts any new episodes not yet in the DB (covers providers adding episodes to a currently-airing season)
- [x] Skips ended/canceled series, 500ms inter-item rate limiting
- [x] `MetadataRefreshed` SSE event with `MediaItemPayload`
- [x] `KeyWorkerMetadataRefreshInterval` setting (default 6 hours, min 1 hour, configurable in UI)
- [x] Settings UI: metadata refresh interval input in Workers section
- [x] Orphan download resolution — backfills `episode_id` on active downloads whose episode now exists after metadata refresh

## Phase 6.2: Remote download path mapping ✅
→ See ADR-082
- [x] `qbit_save_path` optional setting — override path sent to qBittorrent as `savepath` when NAS mount differs from MediaGate's
- [x] Download service reads `qbit_save_path`; if non-empty uses it for qBit, keeps local `qbit_download_path` on download record for import/sync
- [x] No validation on remote path (it's on the qBit host, not MediaGate's filesystem)
- [x] Frontend: optional text input in Settings view and setup wizard below Download Path folder browser
- [x] Backwards-compatible: empty `qbit_save_path` = same behavior as before

## Phase 6.3: Check Indexers & Add-and-Download from preview ✅
→ See ADR-083
- [x] "Check Indexers" button on media preview page — opens `IndexerSearchModal` in browse-only mode (no `mediaItemId`, Download buttons hidden)
- [x] "Add & Download" button on each torrent result row — inline library picker overlay, two-step flow: add to library + create download, navigates to media detail page
- [x] `IndexerSearchModal` refactored: `mediaItemId` optional, new `source`/`externalId` props, `added` emit, library fetch + picker UI

## Phase 6.4: Library default quality profile ✅
→ See ADR-084
- [x] `LibraryCreate` OpenAPI schema extended with optional `mediaProfileId` field
- [x] `CreateLibrary` and `UpdateLibrary` handlers wire `mediaProfileId` to store model (nullable)
- [x] Library add/edit modal: "Default Quality Profile" dropdown with helper text
- [x] Library list view: profile name badge on library cards
- [x] Library detail page: compact profile select in header action bar, immediate PUT on change
- [x] `AddToLibraryModal`: pre-selects `selectedProfileId` from library's default when library is chosen, user can override

## Phase 7.0: Watched / Seen Tracking ✅
- [x] `WatchedItem` store model — keyed by (UserID, Source, ExternalID) composite unique index, stores title/year/mediaType/posterPath for display
- [x] Store layer — Create, Delete, ListAll, ListByUser, GetBySourceExternal (with optional user filter)
- [x] API endpoints — `POST /watched` (mark as seen), `DELETE /watched/{id}` (unmark), `GET /watched` (list all), `GET /watched/check?source=...&externalId=...` (quick lookup)
- [x] Configurable watched list mode — `watched_list_mode` setting (global/per_user) in Settings API and UI, controls whether watched state is shared or per-user
- [x] "Watched" toggle on media detail page — eye icon button in action bar with watched/unseen state
- [x] "Watched" toggle on media preview page (global search results) — mark without adding to library
- [x] Watched list page (`/watched`) — poster grid with unmark overlay, click navigates to media preview
- [x] Sidebar nav item for Watched page
- [x] "Seen" badge on discover page cards — green tag with eye icon on Recently Added, Trending, Popular Movies/Series
- [x] "Seen" badge on library media grid — green tag next to status pill (available/new/missing/etc.)
- [x] Optional `mediaItemId` on WatchedItem — links to library media item for cached poster resolution
- [x] Watched poster fix — library items use `/api/v1/media/{id}/poster` endpoint, non-library items use TMDB URL
- [x] Versioned schema migration system — replaces ad-hoc `rebuildTablesWithForeignKeys` with ordered `schema_version` migrations in `settings` table
- [x] Graceful RecalcMediaItemStatus — returns nil on `ErrNotFound` instead of failing when media item deleted during match
- [x] Preserved original TMDB poster path in metadata — `savePoster` no longer overwrites `meta.PosterPath` with local filename

## Phase 7.1: Sidebar System Info ✅
- [x] App version — embed build version string at compile time (`-ldflags -X`), expose via `GET /api/v1/health` or dedicated endpoint
- [x] Disk usage API — `GET /api/v1/health` returns total/used/free bytes for the configured `LIBRARY_BASEPATH` mount point
- [x] Sidebar: horizontal divider below user section, version label + disk usage bar/text (e.g. "v1.2.0 · 1.2 TB / 4 TB")
- [x] Collapsed sidebar: show only version number with tooltip showing disk info
- [x] Graceful fallback when disk info unavailable (e.g. permission error, Windows)

## Phase 7.2: Custom Scrollbar Styling ✅
- [x] Themed scrollbar — thin, violet-tinted scrollbar matching dark UI theme via CSS `scrollbar-width`/`scrollbar-color` + WebKit pseudo-elements

## Phase 7.3: Explicit Season Monitoring ✅
- [x] `MonitorNewSeasons` bool on MediaItem — explicit control over auto-monitoring of newly discovered seasons
- [x] Flipped implicit default — no SeasonMonitor row = not monitored (previously meant monitored)
- [x] Migration v3 — backfills explicit SeasonMonitor rows for all monitored series to preserve existing behavior
- [x] Metarefresh auto-creates SeasonMonitor rows for new seasons when MonitorNewSeasons is true
- [x] "Monitor future seasons" toggle in SeasonMonitorModal and AddToLibraryModal
- [x] "New seasons auto-monitored" badge in EpisodeGrid

## Phase 7.4: Episode-level monitoring + UI polish ✅
→ See ADR-089, ADR-090
- [x] `EpisodeMonitor` model — separate table keyed by (MediaItemID, SeasonNumber, EpisodeNumber) surviving episode re-creation on re-match
- [x] Store layer — ListEpisodeMonitorsByMediaItem, UpsertEpisodeMonitor, DeleteEpisodeMonitorsBySeason, DeleteEpisodeMonitorsByMediaItem + migration v4
- [x] Hierarchical resolution — EpisodeMonitor > SeasonMonitor > not monitored (like Sonarr) in AssembleEpisodes and monitor worker auto-grab
- [x] Season cascade — toggling season deletes all episode overrides for that season
- [x] Item disable cleanup — setting monitored=false clears all episode monitors
- [x] API — `PUT /media/{id}/episodes/{seasonNumber}/{episodeNumber}/monitor`, episodeMonitors on MediaItemUpdate and AddMediaRequest, monitored field on Episode schema
- [x] Frontend: per-episode toggle in EpisodeGrid (right-aligned mini toggle pill) and SeasonMonitorModal (with cascade)
- [x] Frontend: "unmonitored" episode status (gray styling for aired+unmonitored episodes)
- [x] Frontend: AddToLibraryModal sends episode monitor overrides (only diffs from season default)
- [x] Renamed "Auto-grab" → "Auto-download" across all UI
- [x] Download settings bar — auto-download, monitor new seasons, quality profile moved to dedicated row between hero and content
- [x] Unified toggle styling — all monitoring controls use consistent toggle pill pattern
- [x] Season header layout — left (chevron+name+count) / right (search icon+toggle) split
- [x] Search icon — replaced "Search" text with magnifying glass in season/episode rows
- [x] Non-flickering refetch — EpisodeGrid only shows loading on initial load, not refetches

## Phase 7.5: YouTube trailer button ✅
→ See ADR-091
- [x] TMDB client — `videos` added to `append_to_response`, `VideoResult`/`VideosResult` types, `Videos` field on `MovieDetails`/`TVDetails`
- [x] `BestTrailerURL` helper — picks best YouTube trailer: official EN > EN > any language, newest first
- [x] `TrailerURL` field on `MediaMetadata` store model (auto-migrated by GORM)
- [x] `trailerUrl` optional field on `MediaMetadata` and `ExternalMediaDetail` OpenAPI schemas
- [x] API layer maps `TrailerURL` in `mediaMetadataToAPI` and `GetExternalMediaDetail`
- [x] Frontend: red-themed "Watch Trailer" card on `MediaDetailView` and `MediaPreviewView` (hidden when no trailer)

## Phase 7.6: Store subpackage split ✅
→ See ADR-093
- [x] Moved 1093-line monolithic `store/sqlite.go` into `store/sqlite/` subpackage
- [x] 16 domain-focused files: `sqlite.go` (struct, constructor, helpers), `migrations.go` (versioned migrations), and one file per entity CRUD
- [x] `store/` retains only the `Store` interface (`store.go`) and models (`models.go`)
- [x] `NewSQLite()` renamed to `sqlite.New()` — only `main.go` import changed
- [x] Clean separation enables future database backends (e.g. `store/postgres/`)

## Phase 7.7: "In library" badge on discover ✅
→ See ADR-094
- [x] `GET /api/v1/media/external-ids` — lightweight endpoint returning `{source, externalId, mediaItemId}` tuples from `MediaMetadata`
- [x] `ListMediaMetadataExternalIDs()` store method selecting only `media_item_id`, `source`, `external_id`
- [x] Frontend `libraryMap` (`Map<string, number>`) built on mount, keyed by `source:externalId` → `mediaItemId`
- [x] Sky-blue "in library" badge with house icon on trending, popular movies, and popular series cards
- [x] Clicking an "in library" discover item navigates to `/media/:id` (library detail) instead of TMDB preview

## Phase 7.8: All Downloads page ✅
→ See ADR-095, ADR-134
- [x] `DownloadsView.vue` — standalone page listing all downloads across all media items
- [x] `mediaItemTitle` optional field added to `Download` OpenAPI schema — populated via LEFT JOIN on `media_items` in `ListDownloads()`
- [x] Sidebar nav item (`Downloads`) in top navigation after Watched
- [x] Status filter dropdown (all/pending/downloading/seeding/completed/failed/etc.)
- [x] Same row structure as per-media `DownloadList.vue`: status/season/indexer badges, title, progress bar, speed, error/retry info
- [x] Media item title shown as clickable link navigating to media detail page
- [x] "Open in library" icon button replaces "Replace" button
- [x] SSE subscription + progress polling for real-time updates
- [x] Retry/delete actions with inline confirmation
- [x] Incremental history loading — newest 30 records initially, then 100 more per click; status filters reset and paginate independently
- [x] Stable newest-first ordering across paginated and unpaginated download queries
- [x] Exact download completion timestamp from qBittorrent `completion_on`, persisted as nullable `downloaded_at` and displayed on download rows
- [x] Legacy finished rows with no exact timestamp remain visible with a labelled `Downloaded by` fallback from their closest recorded lifecycle time
- [x] Serialized polling/SSE refreshes with a queued trailing refresh and stale-response guard

## Phase 7.9: Discord webhook notifications ✅
→ See ADR-097
- [x] Discord integration client (`backend/internal/integration/discord/client.go`) — rich embed builder with thumbnail, fields, footer, timestamp
- [x] Notification service (`backend/internal/notification/service.go`) — subscribes to `ImportCompleted` eventbus event, sends Radarr-style rich embed with poster, overview, rating, genres, quality, size, TMDB/IMDb links
- [x] `discord_webhook_url` sensitive setting with URL validation and at-rest encryption
- [x] `POST /settings/test-discord` endpoint for webhook connectivity test
- [x] Settings UI "Notifications" section with Discord card: webhook URL input (show/hide), Test Webhook button, Disconnect button
- [x] Disconnect clears webhook URL from DB (row deletion, not empty string) — no notification sent when URL absent

## Phase 8.0: Discover category pages with infinite scroll ✅
→ See ADR-099
- [x] TMDB client `TrendingAll`, `PopularMovies`, `PopularTV` accept `page` parameter and return `totalPages`
- [x] OpenAPI spec: optional `page` query param + `page`/`totalPages` response fields on trending, popular-movies, popular-series endpoints
- [x] Backend handlers pass `page` through to TMDB client, default to page 1
- [x] Reusable `DiscoverCard.vue` component extracted from HomeView (poster, mediaType/inLibrary/seen badges, rating, title, year)
- [x] `DiscoverCategoryView.vue` — single view for all 3 categories via route prop, `IntersectionObserver`-based infinite scroll with 200px pre-fetch margin
- [x] Routes: `/discover/trending`, `/discover/popular-movies`, `/discover/popular-series`
- [x] "See more →" links on each HomeView discover section header
- [x] Router `afterEach` hook scrolls `<main>` container to top on navigation (inner scroll container, not window)

## Phase 8.1: Subtitle Search & Download (Bazarr replacement) ✅
→ See ADR-100
- [x] OpenSubtitles.com REST API client (`backend/internal/integration/opensubtitles/`) — JWT auth with mutex, login `base_url` capture, 401 retry with fresh request body, file hash computation
- [x] Generic subtitle `Provider` interface (`backend/internal/subtitle/provider.go`) — `Search`, `Download`, `Name` methods for multi-provider extensibility
- [x] OpenSubtitles adapter (`backend/internal/subtitle/opensubtitles_adapter.go`) — wraps API client into generic Provider interface
- [x] Subtitle service (`backend/internal/subtitle/service.go`) — search (multi-provider with rate limiting), download (save to library with release folder placement), list, delete (disk + DB), auto-search on import completion
- [x] Scoring algorithm (`backend/internal/subtitle/score.go`) — hash match +500, release group match +200, language priority, trusted source, download count, HI/foreign penalty
- [x] Release name tokenizer (`backend/internal/subtitle/release.go`) — token overlap matching between subtitle release and download title
- [x] Store model + CRUD (`store/models.go`, `store/sqlite/subtitle.go`) — Subtitle with language, provider, score, HI/foreign flags, source (manual/auto)
- [x] Event bus events — `subtitle.downloaded`, `subtitle.deleted`, `subtitle.auto_search_completed`
- [x] Settings — `opensubtitles_api_key`, `opensubtitles_username`, `opensubtitles_password`, `opensubtitles_rate_limit`, `subtitle_languages`, `subtitle_auto_search`
- [x] OpenAPI spec — `GET /subtitles/search`, `POST /subtitles/download`, `GET /subtitles`, `DELETE /subtitles/{id}`, `POST /settings/test-opensubtitles`
- [x] API handlers (`handlers_subtitle.go`) — thin HTTP adapters calling subtitle service
- [x] `SubtitleSearchModal.vue` — search results sorted by score with language/release/HI/hash/downloads columns, download button per result
- [x] `SubtitleList.vue` — movie subtitle list with SSE-driven refresh, delete button, language/provider/score/HI/auto badges
- [x] EpisodeGrid integration — subtitle search buttons at season and episode level
- [x] MediaDetailView integration — SubtitleList for movies, SubtitleSearchModal overlay, auto-subtitle toggle in download settings bar
- [x] Settings UI — Subtitles section with API key, username, password, test connection, language picker, auto-search toggle, rate limit
- [x] Auto-search on import — `HandleImportCompleted` event handler downloads best subtitle per language after media import
- [x] `TestOpenSubtitles` connection test via settings service

## Phase 8.2: Sample filtering & subtitle improvements ✅
→ See ADR-101
- [x] `fileparse.IsSampleFile` — regex-based sample file/directory detection with word-boundary matching
- [x] Importer sample skip — sample files excluded from import (no hardlink, no MediaFile record)
- [x] Sync sample skip — sample directories and files excluded from library scanning
- [x] Subtitle placement: `findMatchingMediaFile` prefers largest file by size (not first DB match)
- [x] Subtitle placement: `determineSavePath` builds filename from video file basename + language + format (replaces provider filename)
- [x] Subtitle `MediaFileID` association — subtitle DB records linked to matched video file
- [x] Subtitle cleanup on download delete — `CleanupImportedFiles` removes subtitle DB records under release folder + publishes `SubtitleDeleted` SSE events

## Phase 8.3: Settings page tab refactor ✅
- [x] Split monolithic `SettingsView.vue` (1065 lines) into 3 tab components
- [x] Horizontal tab bar (Media DB / Downloads / General) with underline-style active indicator
- [x] `SettingsMediaDb.vue` — TMDB, TVDB integrations + Metadata (primary source, rate limits)
- [x] `SettingsDownloads.vue` — qBittorrent, OpenSubtitles, FlareSolverr
- [x] `SettingsGeneral.vue` — Watched list mode, Discord notifications, Monitor (season pack pref), Workers
- [x] State management stays centralized in parent `SettingsView.vue` — tab components are pure template via props/emits
- [x] Save button persists across tabs, saves all dirty fields from any tab

## Phase 8.4: Self-update ✅
→ See ADR-102
- [x] `updater.Service` — GitHub Releases API client with periodic check via `worker.Loop` (configurable interval, default 6h)
- [x] In-process binary replacement — download asset → temp file → backup `.bak` → `os.Rename` → `syscall.Exec`
- [x] Linux-only gating — disabled on non-Linux, dev builds, or missing GitHub credentials
- [x] SSE notification — `app.update_available` event pushed to all connected frontends
- [x] API endpoints — `GET /update/status`, `POST /update/check`, `POST /update/apply`
- [x] TopBar update indicator — green badge with dropdown showing version + "Go to Settings" navigation (panel teleported to body for z-index correctness)
- [x] Settings General "Updates" section — current version, check now, apply update, check interval setting
- [x] Frontend restart detection — polls `/api/v1/health` after apply, reloads when server returns
- [x] Config — `MEDIAGATE_GITHUB_TOKEN` / `MEDIAGATE_GITHUB_REPO` via systemd EnvironmentFile
- [x] Deploy script — github.conf writes both `GH_*` and `MEDIAGATE_*` prefixed vars, systemd EnvironmentFile added

## Phase 8.5: Database export ✅
→ See ADR-107
- [x] `GET /api/v1/settings/database/export` manual handler — serves SQLite file as attachment with date-stamped filename
- [x] `dbPath` field on Handlers struct, passed from `cfg.DB.Path` at startup
- [x] Frontend: "Database" section in Settings General tab with "Download .db" button using `authFetch`

## Phase 8.6: Plex Library Refresh ✅
→ See ADR-108, ADR-122, ADR-154
- [x] Plex HTTP client (`backend/internal/integration/plex/client.go`) — XML section listing, section refresh trigger, `X-Plex-Token` auth
- [x] Lazy-cached Plex provider (`backend/internal/integration/plex/provider.go`) — settings-invalidated singleton (same pattern as `qbittorrent.Provider`)
- [x] Auto-matcher (now shared in `backend/internal/integration/mediaserver/matcher.go`) — scores library↔section by type+basename+fullpath
- [x] `plex_url` (plain) + `plex_token` (sensitive) settings keys with `TestPlex()` connection test
- [x] Refresh service (now shared in `backend/internal/mediarefresh/service.go`) — subscribes to `ImportCompleted`, `MediaItemDeleted`, `SubtitleDeleted`, and `DownloadDeleted` events, resolves the saved mapping, triggers refresh with 3x exponential backoff retry
- [x] Refresh on deletions, not just imports — deleting a media item, subtitle, or a download's imported files now triggers a Plex section scan so deleted content disappears without a manual rescan (`DownloadDeleted` event added; published only when files actually left disk)
- [x] Per-library debounce (3s window) — a burst of file changes for one library (e.g. a download whose release folder also drops several subtitle files) coalesces into a single Plex scan
- [x] OpenAPI spec: `POST /settings/test-plex`, `GET /plex/sections`, `GET/PUT /plex/mappings`, `POST /plex/refresh/{sectionId}`
- [x] Backend handlers (`handlers_plex.go`) — test connection, list sections, CRUD mappings, manual refresh
- [x] Settings stored as `plex:mapping:{libraryID}` → `{plexSectionID}` (no new DB model, consistent with `indexer:*` pattern)
- [x] Frontend: Libraries page split into tabs (Libraries / Media Server)
- [x] `LibrariesMediaServer.vue` — connection settings, test, auto-matched library↔section dropdowns, manual refresh per library
- [x] Jellyfin support (v0.50.0) — API-key client/provider, movie/TV library discovery, mapping suggestions, saved mappings, connection testing, and per-library refresh (ADR-154)
- [x] Jellyfin authentication correction (v0.50.1) — use `Authorization: MediaBrowser Token="…"` so valid API keys work with legacy authorization disabled; protocol fixtures reject legacy-only authentication
- [x] Libraries tabs renamed/expanded to **Plex server settings** / **Jellyfin server**, each with an immediately saved refresh toggle; credentials/mappings survive disabling
- [x] Independent enable policies for automatic/manual refresh (Plex defaults on; Jellyfin off), with pending debounce/retry checks and explicit unmapping
- [x] Review corrections: preserve authenticated profile/indexer selection without exposing configuration, make the global subtitle toggle admin-only with failure feedback, and abort/version mapping loads across connection saves, disconnects, and unmounts
- [ ] Emby support

## Phase 8.7: Background Workers Panel ✅
→ See ADR-109
- [x] `worker.Loop` status tracking — `lastRunAt`, `nextRunAt`, `running` fields (mutex-protected), `Status()` method, `RunNow()` channel trigger, `OnStateChange` callback
- [x] `worker.Registry` — named worker registration, `All()` for status listing, `RunByName()` for manual trigger, `MakePublisher()` for eventbus bridge
- [x] SSE events — `worker.started` / `worker.finished` with `WorkerPayload{Name, LastRunAt, NextRunAt}` via eventbus
- [x] OpenAPI spec — `GET /workers` (list status), `POST /workers/{name}/run` (manual trigger), `Worker` schema
- [x] API handlers (`handlers_workers.go`) — `ListWorkers` + `RunWorker` (thin adapters over registry)
- [x] 4 workers registered: monitor, metadata-refresh, indexer-def-refresh, update-check
- [x] Frontend `useWorkers.ts` composable — fetches worker list, subscribes to SSE worker events, auto-refetches on state change
- [x] TopBar Workers panel — cycle-arrows icon + "Workers" label, table dropdown with last/next run times, running dot with glow animation, "Run Now" / "Running…" button states
- [x] Panel teleported to `<body>` for z-index correctness, `w-[32rem]` width to prevent button wrapping

## Phase 8.8: Smart Profile Matching ✅
→ See ADR-112
- [x] Language parser (`fileparse/language.go`) — tokenizes release titles, recognizes ~50 language aliases with normalization
- [x] `LanguageMode` field on `MediaProfile` model — "and" (all required) or "or" (any match, order = priority)
- [x] `MatchesLanguages()`, `LanguageScore()`, `PriorityScore()` functions in `fileparse/match.go`
- [x] `FilterByProfile` extended with language filtering; `RankResults()` for multi-dimensional ranking (resolution > language > source)
- [x] `MatchesMediaProfile()` single-result checker with global exclude tags support
- [x] OpenAPI: `languageMode` on MediaProfile, `profileMatch` on TorrentResult, `profileId` query param on search endpoint
- [x] Backend handler: `SearchIndexers` annotates results with `profileMatch` using server-side logic
- [x] Frontend: removed duplicated matching logic from `utils/torrent.ts` — reads `profileMatch` from API response
- [x] Frontend: AND/OR toggle UI on profiles page, priority numbers on resolution/source/language buttons
- [x] DB migration v6: backfills `language_mode='or'` on existing profiles
- [x] English fallback: untagged releases (no detectable language token) treated as English when `eng` is in the profile — `MatchesLanguages` and `LanguageScore` short-circuit for the common case where indexers omit the language tag on English-only releases

## Phase 8.9: Icon system (Lucide) ✅
→ See ADR-114
- [x] Replaced all inline SVGs, Unicode characters, and HTML entities with Lucide Vue components (`lucide-vue-next`)
- [x] Consistent monochrome icons that inherit parent `color` — gray inactive, violet active
- [x] Consistent sizing via Tailwind classes (`w-3 h-3`, `w-4 h-4`, `w-5 h-5`)
- [x] Dynamic library-type icons in sidebar (Clapperboard for movies, Tv for series)
- [x] ~20+ frontend files converted to use Lucide components

## Phase 9.0: Preferred release & auto-download editing ✅
→ See ADR-123; soft-only selection is extended by ADR-148 / Phase 10.5
- [x] Per-item `PreferredRelease` field (comma-separated keywords) on media items
- [x] Soft preference: `indexer.PreferReleases` stably floats title-substring matches to the front of the already-profile-ranked list; when nothing matches, the normal best-ranked release is still grabbed (never blocks a download)
- [x] Applied in `monitor.filterByProfile` so both movie (`filtered[0]`) and series (`findBestForEpisode`) auto-grab pick it up; runs even when no quality profile is set
- [x] Empty string clears the preference; matching is case-insensitive substring (reuses `fileparse.ContainsExcludedTagLower`)
- [x] Migration V9 re-adds the column that the V1 FK rebuild drops on fresh installs (mirrors V3's `monitor_new_seasons` handling)
- [x] Frontend: pencil button in the media-detail download bar opens `MonitorSettingsModal` to edit `monitored` / `mediaProfileId` / `monitorNewSeasons` / `preferredRelease`; enabling a series routes through the season-selection flow
- [x] Manual indexer-search modal annotates results matching the preferred release with a violet tag (mirrors the profile-match star), via a `preferredRelease` query param + per-result `releaseMatch` flag on `/indexers/search`
- [x] Auto-download edit dialog gained a second step (like the add flow) to re-select monitored seasons/episodes — reuses `SeasonMonitorModal`, seeded from current state via a new `respectCurrentState` prop; pencil button moved to the left of the toggle

## Phase 9.1: Migration system overhaul — golang-migrate ✅
→ See ADR-125 (supersedes ADR-124)
- [x] Removed GORM AutoMigrate entirely — its per-boot `media_items` rebuild was the root cause of columns/data being dropped on restart (ADR-124 was a workaround)
- [x] Schema now managed by **golang-migrate** with embedded SQL files (`store/sqlite/migrations/NNNN_name.up.sql`/`.down.sql`), version tracked in `schema_migrations`
- [x] `0001_baseline.up.sql` reproduces the exact `schema_version 9` schema (+ the `media_metadata.trailer_url` column the old rebuild dropped)
- [x] Custom `database.Driver` (`migrator.go`) over the existing glebarez `*sql.DB` — golang-migrate's stock modernc driver panics alongside glebarez (double `"sqlite"` registration); no second driver, no CGO
- [x] Zero-data-loss adoption: existing DBs at `schema_version >= 9` are `Force`-stamped without running the baseline; below-v9 DBs are refused loudly (never silently stamped)
- [x] Deleted `migrateV1..V9`, `normalizeMediaItemsSchema`, `rebuildTable`, and the single-line/TAB-free DDL rule — all obsolete once nothing rebuilds tables
- [x] Verified end-to-end against a copy of the real production DB (145 media_items, 1933 episodes) — every row preserved; guards `TestAdoptExistingDatabasePreservesData`, `TestAdoptBelowBaselineRefusesWithoutDataLoss`, `TestFreshInstallSchema`, `TestMediaItemFieldsSurviveRestart`

## Phase 9.2: Import timestamp on in-progress downloads ✅
→ See ADR-127
- [x] Media-detail Downloads section rows now show `Updated at: <date time>`, mirroring where Library Copies renders its `Imported <date>` line
- [x] Uses the existing `download.updatedAt` — for a `seeding` row that IS the import moment, since nothing writes to the row between the importer's hardlink step and the end of seeding
- [x] No schema change: a new `imported_at` column was implemented then reverted, and deriving from `media_files.addedAt` was rejected (no `DownloadID` on `MediaFile`, so the join would be heuristic and wrong for season packs and replaced movies)

## Phase 9.3: Content / age ratings on media pages ✅
→ See ADR-128
- [x] "Age Rating" tile on the media-detail stats grid (next to Runtime / Status / First Aired) and on the external preview page, via a shared `ContentRatingTile.vue`
- [x] Certifications fetched with **zero extra HTTP calls**: TMDB rides the existing `append_to_response` (`release_dates` for movies, `content_ratings` for TV); TVDB's `/series/{id}/extended` already returned `contentRatings` and simply wasn't decoded
- [x] Full provider list persisted in `media_metadata.content_ratings` (migration `0003`); the country preference is a **display filter applied at response time**, so changing it takes effect immediately with no metadata re-fetch
- [x] Multi-select country picker in Settings → Media DB (selection order = display order); selected countries with no rating are skipped, none matching shows "No rating data found", and deselecting all hides the tile
- [x] Filtering is server-side by necessity — `listSettings` is admin-gated while media pages are not, so the frontend can't read the preference
- [x] TVDB's lower-case alpha-3 country codes normalized to TMDB's alpha-2, or an `HU` filter would silently never match a TVDB series
- [x] Multiple ratings for one country resolve series-level `contentType` first, then strictest `Order` — TVDB leaves `order` undocumented, so the tie-break errs strict rather than advertising a TV-MA series as TV-Y
- [x] Not backfilled by design: existing items pick ratings up on re-match only

## Phase 9.4: Tracker link on Downloads / Library Copies ✅
- [x] `Download.detailsUrl` (already stored end-to-end — model, both creation paths, OpenAPI schema — since it mirrors the "Open on tracker" link shown on indexer search results) was never rendered anywhere; `DownloadList.vue` now shows an "Open on tracker" icon link on both active Downloads rows and Library Copies rows
- [x] `:href` bindings on indexer-supplied URLs aren't covered by the existing HTML sanitizer (`sanitize.ts` only handles `v-html`), so the new link is gated on a local `isSafeTrackerUrl` (http(s) scheme only) to block a `javascript:` URI from a malicious indexer definition — pre-existing unchecked occurrences of `detailsUrl` in `IndexerSearchModal.vue`/`IndexerTryModal.vue`/`TestProfileModal.vue`/`IndexerSearchView.vue` were left as-is (out of scope for this pass)

## Phase 9.5: Similar-titles discovery from the media detail page ✅
→ See ADR-130
- [x] "Discover Similar" button on matched media-detail items opens `/discover/similar/:source/:externalId` — a paged DiscoverCard grid of titles like the current one (movies suggest movies, series suggest series), with the usual in-library/watched badges and preview navigation
- [x] New `GET /discover/similar/{source}/{externalId}?mediaType=&page=` endpoint returning the standard discover envelope; degrades to empty like trending/popular when no TMDB key is configured
- [x] TMDB-only by necessity: TVDB v4 has no similar/recommendations API, so TVDB series ids are resolved to TMDB ids via TMDB `/find` (memoized per process; TV branch forced regardless of `mediaType` — TMDB movie and TV ids are separate namespaces)
- [x] `MovieSuggestions`/`TVSuggestions` prefer TMDB's behavior-based recommendations and fall back to the genre-based "similar" list, keyed on `total_results == 0` so pages of the two datasets can never mix
- [x] Discover grid machinery extracted into shared `usePagedDiscover` + `useWatchedLibrary` composables (SimilarMediaView, DiscoverCategoryView, HomeView) — fixing unhandled fetch rejections that froze infinite scroll, an IntersectionObserver stall on tall viewports, a stale-response race on route change, duplicate cards across TMDB page snapshots, and the `totalPages: 0` latch on swallowed provider errors
- [x] Known gap (deferred): similar/trending/popular cards are always `source=tmdb`, so TVDB-matched library items show no in-library badge there and route to the preview page instead of the library item

## Phase 9.6: Per-item re-match indicator in the library grid ✅
→ See ADR-132
- [x] While a library match job runs, the card of the item currently being matched shows a slight poster blur (`blur-[2px]` + `scale-105` to hide the edge fringe), a centered violet `Loader2` spinner, and the hover border color — driven by a new `mediaItemId` field on the `library.match_progress` SSE payload
- [x] `MatchLibrary` now reports progress BEFORE matching each item (with the item's ID), so `current/total` means "working on the Nth of M" rather than "N done" — the button label reads more truthfully mid-item
- [x] Indicator clears on that item's `media.item_matched` (the next progress event can lag by a rate-limiter wait), on `match_completed`/`match_failed`, and on library switch; unmatched items simply hand the spinner to the next item

## Phase 9.7: Monitoring-aware media item status state machine ✅
→ See ADR-133
- [x] `sync.RecalcMediaItemStatus` is the single documented authority for `available`/`partial`/`missing`; series coverage now counts only monitored aired episodes (`EpisodeMonitor > SeasonMonitor > not monitored`, the monitor worker's own hierarchy) when the item is monitored — a series monitoring only future seasons with old seasons deleted is `available`, not stuck on `missing`
- [x] Unmonitored items keep all-aired disk-completeness semantics; zero coverage with unparseable-name files present stays `partial`; requested series with no files stay `requested`
- [x] Recalc fires on every input change: all three monitoring endpoints (response carries the fresh status), `SyncLibrary` per item whose files changed (previously only single-item resync recalced), and once per monitored item per monitor cycle so an episode airing flips `available` → `partial` without any other write
- [x] Recalc no-ops on unmatched items — it used to overwrite the `"new"` auto-match-queue marker on manual resync, silently excluding the item from `MatchLibrary`
- [x] `SyncLibrary`'s orphan pass no longer hard-deletes monitored items whose files all vanished from disk (was destroying monitors + metadata + episodes); they settle to `missing`/`available` via recalc
- [x] `EpisodeGrid` emits `monitorsChanged` on season/episode toggles so the media-detail status badge refreshes immediately
- [x] Table-driven state machine tests in `sync/status_test.go`, including the exact reported scenario

## Phase 9.8: Discovery, Episode Timeline, and Diagnostics
See ADR-135 through ADR-138. Included in v0.40.0; cross-provider identity normalization remains a separate follow-up.

- [x] Shared persistent "Hide in library" control on Discover home, categories, and similar titles; media-type-aware keys prevent movie/series ID collisions, and filtered pages do not stop pagination
- [x] Followed-series episode timeline on Discover home: past/future pointer drag, touch and keyboard controls, centered and highlighted Today view, 14-day lazy windows, bounded viewport/cache, and anchor-preserving live refresh
- [x] Bounded `GET /media/episode-timeline` with half-open date windows and the shared episode monitoring/download-status rules; migration 0006 indexes episode dates
- [x] Latest automatic-search snapshot per item, persisted by migration 0005 with up to 50 details; collapsible media-detail panel shows actual grabs, rejected/blocked selections, empty/error searches, and disabled/stale context
- [x] Migration 0007 records the evaluated item version separately from check completion; changes during a search remain stale after reload, legacy input freshness stays unknown, and later fresh snapshots clear the warning without remounting
- [x] Indexer search diagnostics distinguish no enabled indexers, all failures, and partial failures without changing manual search ordering or results
- [x] Discord terminal download/import failure alerts reuse the existing webhook; persist before publication, omit sensitive error details, and suppress mention parsing
- [x] Media deletion disables monitoring before cancelling downloads, serialized with the final automatic-grab check and insert; marker-only writes cannot restore stale settings
- [x] Download cancellation is saved before intentional deletion; optimistic snapshot updates reject stale worker writes and prevent false failure alerts. The committed completion update authorizes import finalization and best-effort torrent cleanup without a second database gate
- [x] Frontend regression tests run with `npm test`; backend migration, query, decision, notification, and cancellation tests run uncached
- [ ] Existing provider-identity gap remains: TVDB-matched library entries are not automatically normalized to TMDB Discover IDs (also documented in Phase 9.5 and the filter UI)

## Phase 9.9: Disposable local and CI test harness ✅
→ See ADR-139
- [x] Isolated named instances with their own SQLite DB, runtime cache, library/download filesystem, generated credentials, ports, process groups, manifest, and service logs
- [x] Local mode runs Air + Vite with hot reload; CI mode exercises the built single binary and embedded frontend through the same seed and smoke workflow
- [x] Stateful loopback-only fake tracker and qBittorrent Web API exercise the production Cardigann and qBittorrent clients without contacting a torrent network or real tracker
- [x] Deterministic API-driven seed and smoke flow covers login, settings, library sync, tracker search, `.torrent` fetch, qBittorrent submission/completion, import, Vite proxying, and the resulting library file
- [x] Safe lifecycle controls (`up`, `status`, `logs`, `down`, `destroy`, fake completion/error/reset) with marker-guarded deletion, PID identity checks, startup/instance locks, graceful shutdown, and retained failure artifacts
- [x] Harness-specific configuration remains opt-in (`API_HOST`, `DATA_DIR`, `BROWSER_OPEN`, `MEDIAGATE_ENV_FILE`, `VITE_API_PROXY_TARGET`); production defaults and single-binary deployment remain unchanged
- [x] Torrent info-hash parsing hardened to inspect the real top-level bencode `info` value with bounds/depth validation instead of accepting decoys or panicking on malformed tracker data

## Phase 10.0: Media Activity Log (Initial scope complete)
See ADR-141 through ADR-143. Optional automatic lifecycle producers remain deferred.

- [x] Explore persistence and action semantics; validate a disposable synthetic UI prototype without changing production data
- [x] Append-only activity persistence with actor, action, event-time scope, and timestamp, separate from cumulative requester attribution and current monitoring
- [x] Accurate monitoring enables/disables, automatic queued grabs, changed-metadata diffs, and direct manual media actions
- [x] Transactional mutation/history boundaries, safe external-operation outcomes, and global/per-user watched visibility
- [x] Details/Activity tabs: keep media controls and cumulative requesters on Details; place the toggleable saved auto-download check list and activity log on Activity
- [x] Lazy diagnostic/history loading only for the active tab's expanded panels, with cursor pagination, live invalidation, and bounded history rendering
- [x] Migration, service, API, frontend, and disposable-harness regression coverage
- [ ] Optional follow-up: automatic payload/import completion and terminal failure history, plus automatic subtitle outcomes

## Phase 10.1: Episode Targeting and Import Coverage Hardening ✅
→ See ADR-144

- [x] Preserve an explicitly selected episode for single-video, unnumbered releases; keep samples, multi-video packs/ranges, foreign targets, and conflicting filename numbering outside the fallback
- [x] Preserve known file episode assignments through re-sync when parsing is ambiguous, while allowing explicit filename information to correct stale values
- [x] Retain episode IDs and download references on same-provider re-match; update metadata in place, delete only removed keys, and preserve transaction rollback and in-flight download ownership
- [x] Distinguish unnumbered specials from season packs in automatic selection, activity targets, and episode download status
- [x] Use actual imported-file coverage for finished series downloads, including compatible numbered file ranges; skip previously imported candidates while retaining release URL deduplication
- [x] Recheck wanted-episode file presence inside the final automatic-grab transaction to avoid queuing a duplicate after a concurrent import
- [x] Regression coverage for episode/pack/range imports, re-sync, provider changes, rollback, missing-episode recovery, and search races; verify both the special-episode flow and ordinary download/import flow with disposable fake integrations

## Phase 10.2: Live Library Title and Genre Filters ✅
→ See ADR-145

- [x] Live, case-insensitive substring filtering of library titles, including partial-word matches and trimmed input
- [x] Genre popup populated from all items in the current library, with sorted case-insensitive deduplication and multi-select OR matching combined with title search
- [x] Neutral, visually secondary search styling; desktop placement between title and path/actions, mobile placement below the title, and safe long-title truncation
- [x] Filtered/total counts, separate no-match messaging, title/genre clearing, reset on library changes, and pruning of selections no longer represented after refresh
- [x] Keyboard-operable genre checkboxes, Escape/outside dismissal with trigger focus restoration, and dismissal when focus leaves the controls
- [x] Shared-helper regression tests plus desktop/mobile fixture-based browser verification in the disposable harness

## Phase 10.3: Actor Filmography Discovery ✅
→ See ADR-146

- [x] Persist TMDB/TVDB person IDs in new cast metadata while retaining compatibility with existing credit JSON
- [x] Clickable, keyboard-focusable cast entries on saved-media and preview details, including a mobile horizontal cast strip
- [x] TMDB combined acting credits split into popularity-ordered Movies and Series lists with duplicate and adult-title filtering
- [x] Counted, keyboard-operable Movies and Series tabs with independent bounded load-more state
- [x] Reuse Discover cards, watched/in-library badges, preview navigation, and the shared Hide in library preference
- [x] Resolve TVDB people through exact TMDB remote identities and legacy TMDB credits through exact name/profile matches without ambiguous name guessing
- [x] Provider, mapping, contract, type-check, lint, test, and production-build coverage

## Phase 10.4: Indexer Diagnostic Logging Hardening ✅
→ See ADR-147

- [x] Remove raw search-response previews so provider HTML/JSON and embedded account keys are not dumped to DEBUG logs
- [x] Add response status/timing, redacted final URL, content metadata, and `Retry-After` diagnostics
- [x] Consolidate body-size and parsing diagnostics into `indexer search parsed`, with result counts for HTML/JSON and candidate row counts for HTML
- [x] Redact URL userinfo, query strings, and fragments in indexer request failures and FlareSolverr error messages, including quoted relative URLs inside malformed-redirect errors
- [x] Preserve enclosing error context and original cause traversal for cancellation, deadlines, and typed timeout checks
- [x] Regression coverage for body-content exclusion, malformed absolute/relative redirects, escaped quotes, text/JSON warning logs, and nested error-chain preservation

## Phase 10.5: Forced Release Selection ✅
→ See ADR-148

- [x] Per-item, default-on **Only matching releases** switch reuses the existing comma-separated keywords; require any case-insensitive title-substring match after profile filtering/ranking, or wait when no release matches
- [x] Disabling force mode restores the original soft preference; empty/whitespace/comma-only lists remain unrestricted, and manual searches/downloads remain explicit overrides
- [x] Migration `0011` enables force mode for new and existing media without changing saved keyword lists; persist explicit false values across updates and restarts
- [x] OpenAPI `forceRelease` read/update contract: PATCH omission preserves the saved mode, responses include false, and settings/history commit together
- [x] Carry release mode through the series season-selection step in one PATCH; retain final input-version checks so concurrent settings changes cannot authorize stale automatic grabs
- [x] Keep the settings body scrollable and header/footer visible on short screens without changing the shared modal; verify desktop, sidebar-visible tablet, portrait mobile, and 667×375 / 568×320 landscape layouts with and without quality profiles
- [x] Backend filter/selection/freshness/API/history/migration regression tests, frontend settings/series-flow/layout coverage, and fake-backed monitor plus built-binary smoke verification

## Phase 10.6: Personal Release Keyword Suggestions ✅
→ See ADR-149; suggestion matching and popup layout are extended by ADR-150 / Phase 10.7

- [x] Hide force/preferred controls for empty, whitespace-only, or comma-only input without resetting the saved force mode
- [x] Lowercase input immediately and canonicalize saved keyword lists by trimming and case-insensitive deduplication
- [x] Share the backend keyword parser between persistence, forced filtering, soft preference, and manual-search annotations; test every `Ethel` / `ETHEL` / `EtHeL` combination
- [x] Migration `0012` stores per-user keyword history with case-insensitive uniqueness and user-deletion cascade, independent of media-item lifetime
- [x] Authenticated, bounded `GET /release-keywords?prefix=...` returns only that user's saved names with literal, case-insensitive prefix matching
- [x] Caret-aware comma-token suggestions support keyboard, pointer, and touch selection, skip already selected names, preserve the caret, and cancel/reject stale requests
- [x] Fit multi-result dropdowns to the actual scroll-body height while retaining a visible input on short screens; keep the active token stable when arrows are pressed before results arrive
- [x] Remember names only in successful settings transactions; failed saves and cancelled dialogs do not add history, and request failure never blocks manual input
- [x] Canonicalization, user-isolation, literal-prefix, transaction-rollback, migration/restart, caret, request-cancellation, resize, and observer-cleanup regression coverage; verify real delayed-request keyboard behavior and multi-result dropdowns in the disposable browser harness

## Phase 10.7: Stable Floating Fuzzy Release Suggestions ✅
→ See ADR-150

- [x] Teleport a fixed, viewport-aware dropdown outside modal layout, with up to four fixed-height rows and scrolling for additional matches
- [x] Keep existing options visible but non-selectable during debounce/fetch, render status outside normal layout, and reserve the hidden mode section's space to prevent first-character jumps
- [x] Remove automatic modal/input scrolling; only keyboard navigation inside the popup changes its own scroll position
- [x] Rank private saved names by exact/prefix/substring, ordered subsequence, and a single typo or adjacent transposition; scan before limiting so useful fuzzy matches are not lost
- [x] Keep fuzzy behavior strictly in autocomplete; automatic download eligibility and manual match annotations retain their case-insensitive substring rules
- [x] Uncached backend and frontend regression suites, both linters, type-checking, and the generated-API/embedded-frontend production build

## Phase 10.8: Frontend Dependency Security Refresh ✅

- [x] Raise direct dependency minimums to Vue `3.5.44` and Vite `7.3.7`, retaining the existing major versions
- [x] Update vulnerable transitive dependencies, including `shell-quote`, Babel, Redocly/JS-YAML, PostCSS, esbuild, and source-map tooling, without forced upgrades or overrides
- [x] Preserve cross-platform optional dependency entries and verify reproducible `npm ci`; full `npm audit`, including development dependencies, reports zero findings as checked on 2026-10-19 (previously 14, including one critical)
- [x] Verify backend/frontend regression suites, both linters, type-checking, full production build, fake-only local and built-binary harness smoke flows, and desktop/tablet/mobile browser interactions
- [x] Document full-tree dependency auditing; no application behavior, API, configuration, or database changes

## Phase 10.9: Backend Pull-Request Regression Checks ✅
→ See ADR-151 and [harness CI coverage](HARNESS.md#backend-pull-request-checks)

- [x] Add a separate, non-publishing Linux PR/manual workflow with Go from `backend/go.mod` and Node.js 24
- [x] Also run automatically on pushes to `main` for safe direct-main work; retain PR/manual triggers without checking other branch pushes or tag pushes by themselves
- [x] Prepare generated contracts and embedded assets through the existing build sequence before running uncached backend tests and separately pinned backend lint
- [x] Reuse the built binary and existing fake tracker/qBittorrent smoke flow with unique instances, bounded execution, read-only permissions, and always-run teardown
- [x] Verify clean-copy build/tests/lint/smoke locally, controlled failure/SIGINT cleanup locally, and the normal hosted PR flow
- [x] Document triggers, coverage, safety boundaries, and readiness requirements; keep frontend test/lint gates, branch protection, sanitized artifact export, release gating, and exact hosted cancellation testing outside this batch

## Phase 10.10: Worker Loop Lifecycle Characterization ✅
→ See ADR-078, ADR-109, and ADR-115 verification notes

- [x] Add tests for existing blocking stop/subscription cleanup, stop during startup delay, non-blocking/coalescing manual triggers, and non-overlapping process invocations
- [x] Cover interval defaults/configuration, matching versus unrelated settings notifications, and consistent status/callbacks during concurrent reads
- [x] Use standard-library `testing/synctest` for deterministic channel synchronization and virtual time without production hooks or new dependencies
- [x] Bound blocking-stop failure cleanup and verify missing shutdown/completion signals and an early stop return through isolated source-overlay faults without changing production files
- [x] Verify focused tests, repeated focused race checks (including scheduler-parallelism variants and shuffled order), the full uncached backend suite (1,310 tests across 46 packages), backend lint, and documentation
- [x] Keep production behavior and queue lifecycle unchanged; queue draining/backpressure/snapshot decisions and whole-application shutdown verification remain separate work

## Phase 10.11: Safe Library Queue Lifecycle ✅
→ See ADR-152

- [x] Close admission at server shutdown, discard waiting jobs, and wait only for active work/history/events before closing shared resources
- [x] Reject full/stopping queues without blocking on capacity or leaking jobs/ID reservations; keep serial work and duplicate prevention
- [x] Return independent job/progress/timestamp snapshots from enqueue and listing
- [x] Document/regenerate sync/match HTTP 503 rejection contracts while preserving success, missing-library, and duplicate responses
- [x] Surface Sync/Match admission errors in the existing library-page banner, preserve accepted jobs across status-refresh failures, and guard retries/navigation against stale errors
- [x] Add focused lifecycle/admission/snapshot/concurrency tests, API response tables, and real SQLite shutdown/history coverage
- [x] Complete repeated race checks, full backend/frontend regressions (1,331/96), both linters, generated/embedded build, six regression-fault checks, and fake-backed smoke
- [x] Verify queue-error propagation, network fallback and accepted retry in browser at desktop/tablet/mobile/short landscape sizes, plus 20 actual-composable/view regression tests
- [x] Verify active-job shutdown with one identity-checked SIGTERM: finish all 1,000 synthetic items and active history, but no waiting/follow-up jobs; retain the separate failed session-teardown evidence and document its signaling limitation below

## Phase 10.12: Media Mutation Service Extraction ✅
→ See ADR-153; staged backend maintainability work, with no API/schema/UI changes

- [x] Move `UpdateMediaItem` settings/bulk-monitoring orchestration into the existing media service with API-independent input
- [x] Preserve actor/profile/deletion checks, fresh transaction reads, keyword history, final-state attribution/activity, timestamps, and post-commit recalculation/publication
- [x] Retain HTTP contract regressions and add direct SQLite-backed service tests for rollback, no-ops, optional input semantics, and best-effort post-commit failures
- [x] Verify the first batch with 1,361 uncached backend tests, 265 affected media/API/sync race tests, backend lint, the generated/embedded build, and fake-backed smoke plus authenticated PATCH/privacy/bulk-monitoring/SSE checks
- [x] Extract standalone season and episode monitoring workflows in the separately approved second batch; preserve override scope, fresh parent touches, no-op history, and post-commit effects
- [x] Verify the second batch with 1,398 uncached backend tests, 456 affected race tests including monitor-freshness integration, backend lint, generated/embedded build, fake-backed smoke and authenticated standalone monitor API/SSE checks; rerun first-batch PATCH checks on the same build

## Phase 10.13: Matching Package File Organization ✅
→ See the [matching package map](ARCHITECTURE.md#matching-package-organization) and ADR-079's organization update; first B04 batch only

- [x] Split the existing matching service into responsibility-based files within the same package, reusing the existing poster and episode files
- [x] Preserve all declarations, public signatures, transaction/cloning boundaries, provider cache/mutex ownership, and poster/event ordering; retain existing regression tests unchanged
- [x] Verify 1,398 uncached backend tests, 464 focused normal/race cases, backend lint, generated/embedded build, fake-backed smoke and documentation references; all 110 package declarations remain byte-identical to the pre-split source
- [x] Repeat the full uncached backend suite and both linters before publication; keep this refactor separate from new features and deeper service-boundary changes
- Deeper responsibility extraction was kept separate from this mechanical batch; see the separately agreed Phase 10.14

## Phase 10.14: Matching Responsibility Boundaries ✅
→ See ADR-079's responsibility-boundary follow-up and the [matching package map](ARCHITECTURE.md#matching-package-organization); completes bounded B04 implementation

- [x] Extract pure TMDB movie/TV and TVDB series metadata, episode and search-candidate mappings; keep fetching, errors, confidence scoring, caches and clocks in the existing service
- [x] Characterize seeded-field retention versus clearing, input immutability, credits/certifications, season counts, natural keys and empty shapes; verify fetch/preview/search composition with local HTTP fixtures
- [x] Share transaction-bound request intent/final-monitor-snapshot/activity recording with named input, while leaving transaction/lock ownership, before-state timing, mutations and post-commit order explicit in the service
- [x] Keep existing pure scope rules and regression tests; add SQLite new/repeat/optional-requester, correlated profile activity and rollback/no-publication coverage
- [x] Verify 1,439 uncached backend tests, 505 focused normal/race cases, both linters, generated/embedded build, fake-backed smoke and four expected-failing source overlays
- [x] Confirm all 41 new characterization cases also pass against pre-extraction service bodies; repeat the full uncached suite and both linters before publication
- [x] Preserve API/schema/frontend behavior and the existing services, Store contract, client/cache/lock ownership and cancellation policy; no speculative framework or B05 dependency-interface work

## Phase 10.15: Lazy Watched Browsing ✅
→ See ADR-155

- [x] Reuse Discover's paging observer, append/deduplication lifecycle and loading/retry/end states for Watched
- [x] Fetch newest-first 30-item cursor pages; retain complete unpaged reads for existing watched badges
- [x] Keep shared/per-user visibility filtering before the limit, and use timestamp/ID cursors that survive deleting the previous page's anchor
- [x] Limit poster recovery to loaded pages, lazy-load poster images, preserve the grid during appends, and retain cards on failed unmark requests
- [x] Cover cursor ties, deleted anchors, legacy undated items, malformed requests, privacy, retries, unmount/late responses and the local-list exemption from TMDB's 500-page cap
- [x] Verify 1,457 uncached backend tests, 131 frontend tests, 251 focused race tests, both linters, generated/embedded build and disposable desktop/tablet/mobile browser flows plus fake-backed smoke

## Phase 10.16: Native New-Tab Links for Media Cards ✅
→ See ADR-158

- [x] Render Discover, category, similar-title, and person-credit cards as real links while keeping library-aware plain-click navigation
- [x] Convert Recently Added, library, watched, download, and global-search media links to anchors so Ctrl/Cmd-click, middle-click, and context-menu actions open new tabs
- [x] Keep watched removal and global-search dismissal independent of modified clicks; add Discover card link and click regressions
- [x] Verify 1,511 uncached backend tests across 49 packages, both linters, 134 frontend tests, type-check, production build, and disposable browser plain/Ctrl/middle-click flows

## Phase 10.17: Browse global search results in a list view ✅

- [x] "Open list view" footer action and the Enter key in the global search overlay open a dedicated `/discover/search` page that renders the full candidate list as a DiscoverCard grid
- [x] Reuse DiscoverCard, DiscoverFilter (Hide in library), useWatchedLibrary badges, and preview navigation; map MatchCandidate → DiscoverItem with the selected media type from the route
- [x] Extract shared `DiscoverCardGrid.vue` (skeleton + card grid) and adopt it across Discover category, similar-title, search-results, and HomeView feed sections
- [x] Verify type-check, frontend lint, production build, and 138 frontend regression tests (4 new search-results cases)

## Known Bugs ⬜
- [x] Deleted library items with legacy local poster filenames appeared without artwork in Watched even though external details had a poster — recover missing/failed artwork through the existing exact-identity detail endpoint, bound lookups, cancel on navigation, and retain a placeholder on failure without altering watched records
- [ ] Harness session-wide teardown can signal the backend twice (directly and through supervisor forwarding), force-quitting active work; use the single-target procedure in [queue shutdown verification](HARNESS.md#queue-shutdown-verification) until the harness signaling is fixed separately
- [ ] Indexer URL diagnostics retain host/path information; credentials embedded in path segments are not masked by the current userinfo/query/fragment redactor — see ADR-147
- [x] Release keyword typing/fetch states repeatedly resized and scrolled the modal — render suggestions in a floating overlay and keep form layout independent of request state; see Phase 10.7
- [x] Multi-result release suggestions scrolled the input out of short landscape viewports — fit the popup to the actual scroll body and reveal the input/list together, including after resize; see Phase 10.6
- [x] Release autocomplete arrows moved the native caret to another comma token while debounce/network work was pending — consume native arrow movement before checking for available options; see Phase 10.6
- [x] Auto-download settings pushed Save/Next/Cancel below short landscape viewports — scroll only the settings body and prevent heading/title/footer shrink; see Phase 10.5
- [x] Media-detail download and library-copy cards squeezed titles, timestamps, and progress behind a fixed action row on mobile — stack content and wrapping controls below 1024px, including tablet layouts with the sidebar, and keep size/speed labels intact
- [x] Unnumbered specials lost their selected episode during import/re-sync and same-provider re-match, while completed incomplete season packs suppressed missing-episode searches — see ADR-144 / Phase 10.1
- [x] Indexer test button tests ALL configured indexers instead of only the one clicked
- [x] BitHU indexer search returns no results despite connection test succeeding
- [x] Cardigann `urlencode` filter missing — text field filters (e.g. API key encoding in download URLs) silently skipped
- [x] Cardigann `search.headers` not applied to download requests — indexers using header-based auth (e.g. Milkie `x-milkie-auth`) fail with 401 on torrent fetch
- [x] Cardigann text field filters not applied after template rendering — filters on `.Text` fields with `.Result` references were never executed
- [x] Monitor `buildDownloadMap` misclassifies single-episode downloads (missing `episode_id`) as season packs — blocks entire season from auto-download
- [x] Cardigann text field rendering order non-deterministic — Go map iteration causes inter-field `.Result` references (e.g. Milkie `_apikey` → `download`) to resolve as raw template literals intermittently
- [x] Duplicate download records created for same media item + URL — no dedup at creation, monitor `buildDownloadMap` ignored NULL `episode_id` single-episode downloads, frontend tracked download state by unstable array index
- [x] Episode download status bleed — single-episode downloads without `episode_id` (created via season search) treated as season packs in `AssembleEpisodes`, causing "seeding" status to propagate to all episodes in the season including unaired ones
- [x] `preferred_release` (and `monitor_new_seasons`) lost on every service restart — glebarez AutoMigrate rebuilds `media_items` and its `parseDDL` treats TAB as a quote char, dropping ALTER-added columns from the copy. Worked around by `normalizeMediaItemsSchema` (ADR-124), then **fixed at the root** by removing AutoMigrate and switching to golang-migrate — see ADR-125 / Phase 9.1
- [x] Download worker same-tick race — a torrent just handed to qBittorrent could be polled before qBittorrent finished registering it, spuriously marking it `failed` and clearing its hash; monitored series self-healed via re-grab (leaving an orphan row), unmonitored movies silently stalled at `requested` until manually retried. Fixed by deferring same-tick sends from the poll pass to the next tick; orphaned rows cleaned up via migration `0002` — see ADR-126
- [x] Poster thumbnails rendered only partially after a full re-match — **not** a TMDB rate limit: `downloadPoster` truncated the live file with `os.Create` and streamed into it while `PosterHandler` served that same path, so a request landing mid-write got a well-formed `200` containing a partial JPEG, which `max-age=86400` then pinned for a day. Every file on disk in production was verified complete (`FF D9`) with zero download failures logged, confirming a read-side defect. Fixed by installing posters atomically (temp file + `os.Rename`) and switching the endpoint to `Cache-Control: no-cache` + `ETag`, so correctness no longer depends on each caller building a cache-busted URL — `WatchedView` had none, making a poisoned entry there permanently unfixable. Poster download also moved ahead of the `updated_at` bump that the frontend uses as its cache key — see ADR-129
- [x] Library view flickered and couldn't be scrolled during a full re-match — every per-item `media.item_matched` SSE event refetched the whole list with `loading = true`, and the `v-if="loading"` branch unmounted the entire poster grid (collapsing page height and resetting scroll) once per matched item. Fixed by making SSE-driven refetches background (grid stays mounted, keyed patch updates only changed items), throttling them to 1/s with a guaranteed trailing call, and dropping out-of-order responses via a fetch sequence guard. Also: poster `@error` `display:none` was permanent across Vue element reuse (symmetric `@load` reset added), and leaving the page mid-match now asks a truthful `confirm()` — the match is a backend job and keeps running either way — see ADR-131
- [x] Series switched to future-seasons-only monitoring (old seasons deleted) stayed `missing` forever — status coverage ignored monitoring entirely, and no monitoring-change endpoint ever recalculated status. Fixed by making the status state machine monitoring-aware and recalculating on every input change (monitoring edits, library sync file changes, monitor cycle) — see ADR-133 / Phase 9.7

*Phases are rough groupings — items may shift between phases as development progresses. Each phase will be broken down into smaller tasks when we get there.*
