# Media Gate — Decision Log

Architecture Decision Records: documenting key choices and their reasoning.

---

## ADR-001: Monorepo with single binary deployment
**Date**: 2026-03-27
**Status**: Accepted

**Context**: Need a simple deployment model for a homelab environment.

**Decision**: Frontend (Vue) and backend (Go) live in one repo. The built Vue SPA is embedded into the Go binary via `//go:embed`. One binary to deploy.

**Rationale**: Minimal operational overhead. No need for separate web server, no CORS headaches, simple upgrades (replace one file).

---

## ADR-002: OpenAPI as single source of truth for API contract
**Date**: 2026-03-27
**Status**: Accepted

**Context**: Need to keep the Go backend API and Vue frontend client in sync.

**Decision**: Write OpenAPI specs in `api/`, generate Go server code with oapi-codegen (strict server mode), and generate TypeScript client for the frontend.

**Rationale**: Eliminates contract drift between frontend and backend. Strict server mode enforces type-safe handler signatures in Go.

---

## ADR-003: GORM with Store interface pattern
**Date**: 2026-03-27
**Status**: Accepted

**Context**: Want to support both SQLite (simple/dev) and Postgres (production) without coupling business logic to a specific database.

**Decision**: Define a Go `Store` interface for data access. Implement it using GORM, which supports both SQLite and Postgres drivers. The active driver is selected via configuration.

**Rationale**: GORM abstracts SQL dialect differences. The Store interface keeps business logic testable and database-agnostic.

---

## ADR-004: Vue 3 + TypeScript for frontend
**Date**: 2026-03-27
**Status**: Accepted

**Context**: Need a modern SPA framework. User has deep React experience but wants to explore Vue.

**Decision**: Vue 3 with TypeScript and Composition API.

**Rationale**: Learning opportunity. TypeScript ensures type safety and pairs well with generated API client.

---

## ADR-005: slog with pluggable handlers for logging
**Date**: 2026-03-27
**Status**: Accepted

**Context**: Need structured logging that can eventually feed into an observability stack (dashboards, alerting).

**Decision**: Use Go's `log/slog` with swappable handlers. Start with text/JSON handler to stdout/file, plan for future integration (Loki, etc.).

**Rationale**: slog is stdlib, zero dependency. Handler interface makes it easy to add new log targets without changing call sites.

---

## ADR-007: koanf for configuration management
**Date**: 2026-03-27
**Status**: Accepted

**Context**: Need a way to load application configuration. Primary source is a `.env` file in development; in deployed environments, configuration comes from environment variables.

**Decision**: Use [koanf](https://github.com/knadh/koanf) for configuration loading. Load from `.env` file (dev) and environment variables (production).

**Rationale**: koanf is lightweight, composable, and handles multiple config sources cleanly — unlike viper, which is overcomplicated for this use case. koanf's provider model makes it trivial to layer `.env` files with env vars.

---

## ADR-006: qBittorrent as download client
**Date**: 2026-03-27
**Status**: Accepted

**Context**: Need a torrent client for downloading media.

**Decision**: Integrate with qBittorrent via its Web API.

**Rationale**: Already running in the homelab, well-known API, stable.

---

## ADR-008: openapi-typescript + openapi-fetch for frontend API client
**Date**: 2026-03-27
**Status**: Accepted

**Context**: Need a type-safe way to call the backend API from the Vue frontend, generated from the same OpenAPI spec used for Go code generation.

**Decision**: Use [openapi-typescript](https://github.com/openapi-ts/openapi-typescript) to generate TypeScript types from the spec, and [openapi-fetch](https://github.com/openapi-ts/openapi-typescript/tree/main/packages/openapi-fetch) as the runtime HTTP client.

**Rationale**: Lightweight, type-safe at compile time (no runtime bloat), actively maintained, and pairs naturally with the OpenAPI-first workflow already established with oapi-codegen on the backend.

---

## ADR-009: Versioned API routes and packages
**Date**: 2026-03-27
**Status**: Accepted

**Context**: As the API evolves, breaking changes may be needed. Need a strategy that allows introducing new API versions without disrupting existing clients.

**Decision**: API routes are versioned under `/api/v1`. On the Go side, generated code and handlers live in `internal/api/v1/` (package `apiv1`). Future versions get their own package (`internal/api/v2/`, package `apiv2`) and are mounted side-by-side on the mux.

**Rationale**: Clean separation at both the URL and code level. Multiple versions can coexist during migration periods.

---

## ADR-010: Modular frontend component architecture
**Date**: 2026-03-27
**Status**: Accepted

**Context**: The frontend will grow significantly as features are added. Early decisions about component organization pay off later.

**Decision**: Frontend components are organized by concern:
- `components/layout/` — app shell pieces (sidebar, topbar, page layout)
- `components/media/` — domain-specific components (media cards, shared types/data)
- `views/` — route-level page components that compose layout + domain components

**Rationale**: Keeps components small and focused. Layout components are reusable across pages. Domain components can be composed freely without coupling to a specific layout.

---

## ADR-011: In-memory job queue for background tasks
**Date**: 2026-03-28
**Status**: Amended by ADR-017; lifecycle and snapshot ownership refined by ADR-152

**Context**: Library sync can take time (reading disk, diffing DB). It shouldn't block the API request. Need a way to enqueue background work and track progress.

**Decision**: In-memory job queue (`internal/jobqueue/`) with a single worker goroutine, buffered channel, and mutex-guarded state. The frontend polls `GET /jobs` to track status.

**Rationale**: Simple and sufficient for a single-instance homelab app. No need for Redis or a message broker. Active/pending jobs live in memory; completed job history is persisted to SQLite (see ADR-017).

---

## ADR-012: Folder-name parsing for media item title and year
**Date**: 2026-03-28
**Status**: Accepted

**Context**: Library directories follow common naming conventions like `Movie Title (2024)` or `Movie.Title.2024`. Need to extract a clean title and optional year from folder names.

**Decision**: The sync service (`internal/sync/`) uses a regex-based `parseFolderName()` helper that extracts a trailing 4-digit year (with optional parens/brackets) and replaces dots with spaces.

**Rationale**: Covers the two most common naming conventions in media libraries. Intentionally kept simple — TMDB matching (Phase 1) will handle fuzzy/ambiguous cases. Avoids pulling in a full media filename parser library for what is a best-effort extraction.

---

## ADR-013: Composable-based job polling with per-library callbacks
**Date**: 2026-03-28
**Status**: Accepted

**Context**: The frontend needs to know when a library sync finishes so it can reload the media list. Multiple components (topbar, library detail view) need access to job state.

**Decision**: A shared `useJobQueue` composable manages global job state with adaptive polling (2s when active, 30s idle). It tracks which library IDs have active jobs and fires `onSyncDone(libraryId)` callbacks when a library's job transitions from active to completed/failed.

**Rationale**: Avoids WebSocket complexity for a single-user app. The per-library callback pattern is more precise than watching a global `hasActiveJob` flag — it correctly handles fast syncs (job completes between polls) and multiple libraries syncing concurrently.

---

## ADR-014: DB-backed settings for API keys
**Date**: 2026-03-28
**Status**: Accepted

**Context**: TMDB and TVDB integrations require API keys. These need to be configurable at runtime from the UI, not baked into `.env` or environment variables.

**Decision**: Store settings as key-value pairs in a `settings` table (GORM model with `Key` as primary key). Sensitive values (API keys) are masked in API responses (`****` + last 4 chars). The settings service auto-detects which keys are sensitive based on a hardcoded set.

**Rationale**: DB storage allows runtime changes from the UI without server restart. Masking prevents API key leakage while still showing enough of the value for the user to identify which key is stored. The `sensitive` flag is server-determined (not user-controlled) to prevent accidental exposure.

---

## ADR-015: Connection test accepts optional API key in request body
**Date**: 2026-03-28
**Status**: Accepted

**Context**: Users need to test TMDB/TVDB API keys before saving them. Initially, the test endpoint read the key from DB, which meant users had to save first — unintuitive UX. But after saving, the stored key (returned masked) also needs to be testable without re-entering it.

**Decision**: The `POST /settings/test-tmdb` and `POST /settings/test-tvdb` endpoints accept an optional `apiKey` in the request body. If provided, the supplied key is tested directly. If omitted, the backend falls back to the saved key from the database.

**Rationale**: Covers both use cases with a single endpoint: testing a freshly pasted key (before save) and re-testing an already saved key (without the frontend sending the masked value).

---

## ADR-016: TMDB/TVDB auto-match with manual override
**Date**: 2026-03-28
**Status**: Accepted

**Context**: MediaItems created by sync have a parsed title and year but no metadata. Need to link them to TMDB/TVDB entries for posters, descriptions, and ratings.

**Decision**: A matching service (`internal/matching/`) auto-matches MediaItems during sync by searching TMDB (movies) or TVDB (series) using the parsed folder name. The best result is stored as `MediaMetadata` linked to the MediaItem. Users can also manually search and pick a match from the UI if auto-match is wrong or missing.

**Rationale**: Auto-match handles the common case (well-named folders). Manual match covers edge cases (ambiguous names, wrong matches). The two-step approach keeps the sync fast while giving users full control.

---

## ADR-017: Persist completed job history to SQLite
**Date**: 2026-03-28
**Status**: Accepted

**Context**: Previously, completed/failed jobs were kept in an in-memory slice (max 20). Job history was lost on server restart, making it impossible to see past sync results.

**Decision**: Completed and failed jobs are now persisted to a `job_records` table in SQLite. The queue reads the max existing ID on startup to continue the sequence. `ListJobs` returns active in-memory jobs plus recent records from DB. Old records are trimmed to keep the last 200.

**Rationale**: Minimal complexity increase for significant UX improvement. Users can see job history across restarts. The 200-record cap prevents unbounded growth.

---

## ADR-018: Dedicated media detail page instead of side panel
**Date**: 2026-03-28
**Status**: Accepted

**Context**: Clicking a media card in the library grid opened a `MatchPanel` side panel — useful for matching, but no room for rich metadata display (poster, overview, genres, ratings, runtime/seasons).

**Decision**: Added a `GET /media/{id}` API endpoint and a dedicated `/media/:id` route (`MediaDetailView.vue`). Library grid cards now navigate to this page. The MatchPanel is rendered on the detail page (triggered by a "Re-match" button) instead of on the library grid.

**Rationale**: A full page provides space for a hero poster, metadata stats grid, genre pills, match source info, and action buttons. The side panel was too constrained for a rich detail view. Moving match/unmatch actions to the detail page keeps the library grid simple (browse-only).

---

## ADR-019: Requested media via MediaItem extension (not separate entity)
**Date**: 2026-03-28
**Status**: Superseded in part by ADR-140

**Context**: Users want to add media to a library before it physically exists on disk (e.g., movies they want to download later). This is the foundation for the future request/download workflow.

**Decision**: Extend the existing `MediaItem` model with a `Source` field (`disk` | `request`) and a `requested` status, rather than creating a separate `Request` entity. Requested items are invisible to the sync service. They get full TMDB/TVDB metadata and posters on creation.

**Rationale**:
- Reuses existing matching, metadata, and poster infrastructure without duplication
- Library views show both existing and requested media in a unified list
- The sync service naturally ignores requested items (filters by `source = "disk"`)
- A future import process (torrent integration) will transition the status — the sync service doesn't need to handle this
- If request-specific features are needed later (priority, approval), they can be added as fields rather than requiring a new entity and migration

---

## ADR-020: Library-scoped media search and requests
**Date**: 2026-03-28
**Status**: Accepted

**Context**: When adding requested media, the system needs to know which library the media belongs to. Multiple libraries of the same type may exist (e.g., "Kids Movies", "Adult Movies").

**Decision**: Media search (`GET /libraries/{id}/search`) and add (`POST /libraries/{id}/media`) are scoped to a specific library. The search automatically uses the library's `mediaType` (movie/series) to filter results. The topbar global search bar triggers the same add-media panel when on a library detail page.

**Rationale**: Library-scoping ensures requested items are tied to the correct library path for future download/import. The search endpoint also annotates results with `existingMediaId` if the candidate already exists in that library, preventing duplicates at the UI level.

---

## ADR-022: PATCH endpoint for partial media item updates
**Date**: 2026-03-28
**Status**: Accepted

**Context**: After adding requested media or syncing from disk, users need to assign quality profiles and configure monitoring preferences per media item. The existing `GET /media/{id}` and `DELETE /media/{id}` endpoints don't support updates.

**Decision**: Add `PATCH /media/{id}` with a `MediaItemUpdate` body containing optional fields (`mediaProfileId`, `monitorNewSeasons`). Only provided fields are updated — omitted fields are left unchanged. The handler validates that the referenced profile exists before assignment.

**Rationale**: PATCH (not PUT) because updates are partial — users typically change one setting at a time from the UI. This avoids requiring the client to send the entire MediaItem back. The frontend wires this to a dropdown and toggle on the media detail page for immediate, per-field saves.

---

## ADR-021: Entity model redesign — MediaFile, QualityProfile, SeasonMonitor
**Date**: 2026-03-28
**Status**: Accepted

**Context**: The original MediaItem model conflated logical media (metadata, requests) with physical files (path, folder name). This prevented supporting multiple file copies per item (different qualities), per-season monitoring for series, and quality profiles for download preferences.

**Decision**: Split the model into separate concerns:
- **MediaItem** — logical media entry (title, year, status, source). No longer holds path/folder info. Gains `QualityProfileID` and `MonitorNewSeasons` fields.
- **MediaFile** — physical file on disk, linked to a MediaItem. Holds path, fileName, size, resolution, sourceType, and optional season/episode numbers. One MediaItem can have many MediaFiles.
- **QualityProfile** — defines download quality preferences (resolutions, sources, exclude tags). Can be assigned to a Library (default) or individual MediaItem (override).
- **SeasonMonitor** — per-season monitoring toggle for series, unique per (MediaItemID, SeasonNumber).

The sync service now creates a MediaFile alongside each MediaItem when scanning disk directories. Removal detection compares MediaFile paths instead of MediaItem paths. Orphaned MediaItems (zero remaining files) are cleaned up.

**Rationale**: Separating logical media from physical files enables: multi-copy support (same movie in 1080p and 4K), episode-level tracking for series, quality-based download decisions, and a clean path for the future download pipeline. The QualityProfile model is CRUD-ready via API; frontend UI is deferred to a later step.

---

## ADR-023: Cast & crew as JSON field on MediaMetadata
**Date**: 2026-03-28
**Status**: Accepted

**Context**: Media detail pages need to show cast and crew. Both TMDB and TVDB provide credits data but in different structures (TMDB: `append_to_response=credits`, TVDB: extended endpoint with `characters` array).

**Decision**: Store credits as a JSON string field (`Credits`) on `MediaMetadata`, same pattern as `Genres`. A unified `CreditPerson` struct (name, role, type, image, order) normalizes both TMDB and TVDB data. TMDB credits are fetched via `append_to_response` (no extra API call). TVDB credits come from the `/series/{id}/extended` endpoint. Credits are capped at 10 cast + 5 key crew per item.

**Rationale**: JSON-in-column avoids a separate credits table and join queries for what is display-only data. The unified struct hides source differences from the API and frontend. The cap keeps storage and UI reasonable — full filmographies aren't useful for a media manager. Using `append_to_response` (TMDB) and switching to the extended endpoint (TVDB) avoids additional API calls per item.

---

## ADR-024: Per-file scanning with filename parsing
**Date**: 2026-03-29
**Status**: Accepted

**Context**: The sync service previously created one MediaFile per top-level folder with no quality/resolution/source parsing and no season/episode extraction. Users need to see individual video files with their quality metadata, and series need episode-level tracking.

**Decision**: A standalone `fileparse` package extracts resolution (2160p/1080p/720p/480p), source type (bluray/webdl/webrip/hdtv/dvdrip), and season/episode numbers from filenames using regex. The sync service now walks media folders for actual video files (`.mkv`, `.mp4`, `.avi`, `.ts`, `.wmv`, `.flv`), creating one MediaFile per video file instead of per folder.

**Rationale**: Regex-based parsing is fast, dependency-free, and covers the most common naming conventions in media libraries (`S01E03`, `1x03`, `1080p`, `BluRay`, etc.). The `fileparse` package has no internal dependencies, making it easy to test and reuse.

---

## ADR-025: Three series folder layouts with split-season grouping
**Date**: 2026-03-29
**Status**: Accepted

**Context**: Series libraries can have three different folder structures: (1) show folder with season subfolders, (2) show folder with flat mixed episodes from multiple seasons, and (3) multiple top-level folders per season (e.g., "Breaking Bad Season 1", "Breaking Bad Season 2"). All three need to produce correct MediaItems with properly tagged MediaFiles.

**Decision**: The sync service detects and handles all three layouts:
- **Standard**: Season subfolders (`Season 01/`, `S1/`) are detected via regex; files inside inherit the subfolder's season number as fallback if the filename lacks S##E## patterns.
- **Flat**: Video files directly in the show folder; season/episode extracted purely from filenames.
- **Split-season**: Top-level folders with season suffixes (e.g., "ShowName Season 2") are grouped by stripping the suffix to produce a canonical name. All folders in a group share one MediaItem.

The grouping logic (`groupFolders`) only activates for series libraries. Movie libraries treat each folder independently.

**Rationale**: All three layouts are common in real media libraries. Grouping split-season folders avoids duplicate MediaItems for the same series, which would break matching, episode tracking, and the user experience.

---

## ADR-026: Episode model as proper table (not JSON)
**Date**: 2026-03-29
**Status**: Accepted

**Context**: Series need episode-level tracking to show which episodes are present on disk and which are missing. Episodes come from TMDB/TVDB and are cross-referenced against MediaFiles.

**Decision**: Episodes are stored in a dedicated `episodes` table with a composite unique index on `(media_item_id, season_number, episode_number)`. The matching service fetches episode lists from TMDB (`GET /tv/{id}/season/{n}`) or TVDB (`GET /series/{id}/episodes/default?season={n}`) and creates Episode records. The `GET /media/{id}/episodes` endpoint groups episodes by season and annotates each with a `hasFile` flag computed by cross-referencing against MediaFiles.

**Rationale**: A proper table (vs JSON-in-column like credits/genres) is necessary because episodes are cross-referenced against MediaFiles, queried per-season, potentially hundreds per series, and updated independently. The `hasFile` flag is computed at query time rather than stored, keeping it always in sync with the actual files on disk.

---

## ADR-027: IMDb ID from existing TMDB/TVDB integrations
**Date**: 2026-03-29
**Status**: Accepted

**Context**: The target tracker for downloads searches most effectively by IMDb ID. IMDb has no free API, but TMDB and TVDB — already integrated — both return IMDb IDs in their responses.

**Decision**: Extract IMDb IDs from existing integrations rather than adding a new service:
- **TMDB movies**: `imdb_id` field already present in `GET /movie/{id}` response — just added to the `MovieDetails` struct.
- **TMDB TV**: `append_to_response=external_ids` added to the existing `GetTV()` call — returns `imdb_id` with zero extra API calls.
- **TVDB series**: `remoteIds` array already present in the `/series/{id}/extended` response — added `RemoteID` struct and helper method to filter by `sourceName == "IMDB"`.

The IMDb ID is stored as a string field on `MediaMetadata`, exposed in the API, and displayed on the media detail page alongside a "View on IMDb" link.

**Rationale**: No new integration, no new API key, no rate limit impact. All three sources were already returning this data — it was being silently discarded during JSON unmarshaling. Adding struct fields and one `append_to_response` parameter was sufficient.

---

## ADR-028: Match mode selection — unmatched only vs full re-match
**Date**: 2026-03-29
**Status**: Accepted

**Context**: The library-level "Match" button only matched items with `status = "new"` (no metadata). Users needed a way to re-match all items in a library — e.g., after switching metadata source, or to pick up IMDb IDs for items matched before that feature existed.

**Decision**: The Match button now opens a modal with two options: "Unmatched only" (default behavior) and "Full re-match" (re-matches all items, replacing existing metadata and episodes). Implemented as a `fullRematch` query parameter on `POST /libraries/{id}/match`, propagated through the job queue to `matching.MatchLibrary()`. Full rematch uses `ListMediaItemsByLibrary` (all items) instead of `ListNewMediaItemsByLibrary` (unmatched only), and clears existing metadata/episodes before re-matching each item.

**Rationale**: A modal is less error-prone than two separate buttons — the destructive option (replacing all metadata) requires an explicit choice. The query parameter approach avoids a new endpoint while keeping the default behavior unchanged for auto-match after sync.

---

## ADR-029: TVDB search type filtering and string ID handling
**Date**: 2026-03-29
**Status**: Accepted

**Context**: Two bugs in the TVDB integration: (1) The TVDB v4 `/search` endpoint returns all entity types (series, movies, people) by default. Selecting a result that was actually a movie and calling `/series/{id}/extended` returned 404. (2) The search response returns `tvdb_id` as a string, but the Go struct had it typed as `int`, causing JSON unmarshal errors.

**Decision**:
- Add `type=series` parameter to `SearchSeries()` so only series results are returned.
- Change `SeriesResult.ID` from `int` field to a `TVDBID string` field with an `ID()` method that converts via `strconv.Atoi`.

**Rationale**: The type filter prevents cross-type ID collisions (a movie and a series can share the same numeric ID). Parsing the string ID with a method keeps the rest of the codebase working with `int` IDs while correctly handling the API's string response.

---

## ADR-030: Poster cache-busting via updatedAt timestamp
**Date**: 2026-03-29
**Status**: Accepted

**Context**: Poster files are stored as `{mediaItemId}.jpg`. After re-matching, the file changes on disk but the browser serves the old image from cache because the URL hasn't changed.

**Decision**: Append `?t={updatedAt timestamp}` to poster URLs on the frontend. When a re-match updates the MediaItem's `updatedAt`, the URL changes and the browser fetches the new image. The backend poster handler ignores the query parameter — `http.ServeContent` uses the file's `ModTime` for ETag/caching.

**Rationale**: Zero backend changes needed. The `updatedAt` field is already present on every MediaItem and naturally changes on re-match. No need for random strings or version counters.

---

## ADR-031: Global search with preview page and Add to Library modal
**Date**: 2026-03-29
**Status**: Accepted (supersedes ADR-020 for search UX)

**Context**: The original search-and-add flow (ADR-020) was tightly coupled to a library: the user could only search from a library detail page, clicking a result immediately added it, and there was no way to preview metadata before committing. Users wanted to: (1) search from any page, (2) toggle between movie/series, (3) preview full metadata before adding, (4) choose which library to add to.

**Decision**: Reworked the search flow into three stages:
- **Global search overlay** (`GlobalSearchOverlay.vue`) — mounted in the app layout, accessible from any page via topbar. Includes a movie/series toggle and calls a new `GET /search` endpoint (not library-scoped). Clicking a result navigates to a preview page instead of immediately adding.
- **Media preview page** (`MediaPreviewView.vue`) — new route `/search/:source/:externalId` that calls `GET /search/{source}/{externalId}` to fetch full external metadata (poster, overview, genres, cast, crew, IMDb ID) without creating any DB records. Mirrors the existing `MediaDetailView` layout.
- **Add to Library modal** (`AddToLibraryModal.vue`) — lists compatible libraries (filtered by mediaType), pre-selects the library if search was initiated from a library page. Calls the existing `POST /libraries/{id}/media` endpoint.

Backend additions:
- `GET /search` — global search endpoint with `query` + `mediaType` params, delegates to existing `matching.SearchCandidates()`
- `GET /search/{source}/{externalId}` — preview endpoint, new `matching.GetExternalDetail()` method reuses existing `fetchTMDBDetails`/`fetchTVDBDetails` without persisting anything
- `ExternalMediaDetail` schema in OpenAPI spec

The `useGlobalSearch` composable was expanded with `activeLibraryId` and `searchMediaType` state. When search is opened from a library page, the library is pre-selected in the Add modal and the media type toggle is pre-set. The old `AddMediaSearch.vue` component was removed.

**Rationale**: Decoupling search from a specific library enables browsing/discovery. The preview page gives users confidence in what they're adding (especially useful when multiple results share similar names). The three-stage flow (search → preview → add) matches the mental model of Sonarr/Radarr. Reusing existing backend methods (`SearchCandidates`, `fetchTMDBDetails`, `fetchTVDBDetails`, `posterURL`) meant the backend changes were minimal — two new thin endpoints and one new struct.

---

## ADR-032: Frontend shared utilities, types, and base components
**Date**: 2026-03-29
**Status**: Accepted

**Context**: The frontend had accumulated duplicated code across views and components: `parseGenres()` and `profileImageUrl()` were copy-pasted between `MediaDetailView` and `MediaPreviewView`, `posterUrl()` between `MediaDetailView` and `LibraryDetailView`, error banners (identical Tailwind markup) in 6 files, modal Teleport+backdrop structures in 4 files, and every component repeated `type X = components['schemas']['X']` aliases.

**Decision**: Introduced four new shared modules:
- **`src/types/api.ts`** — centralized re-exports of all commonly used OpenAPI schema types. Components import from `@/types/api` instead of aliasing `components['schemas']` inline.
- **`src/utils/media.ts`** — pure utility functions (`parseGenres`, `profileImageUrl`, `posterUrl`) extracted from views.
- **`src/components/BaseModal.vue`** — reusable modal wrapper (Teleport to body, backdrop click-to-close, configurable max-width via prop). Replaces inline Teleport+backdrop patterns.
- **`src/components/ErrorBanner.vue`** — takes a `message` prop, renders the standard error banner when non-empty. Replaces 6 identical `v-if="error"` div blocks.

Also removed dead code: the unused `NavItem` interface and `navItems` constant from `dummyData.ts`.

**Rationale**: Reduces duplication, makes the codebase easier to read and maintain. Changes to error styling or modal behavior now happen in one place. The type re-export file eliminates the most common boilerplate line in every component.

---

## ADR-033: Cardigann-compatible indexer engine
**Date**: 2026-03-29
**Status**: Accepted

**Context**: Phase 2 of the roadmap is indexer integration (Prowlarr replacement). The choice is between integrating with Prowlarr as an external dependency or building a native indexer engine. The primary target tracker is ncore (Hungarian private tracker).

**Decision**: Build a native Cardigann engine that can parse and execute Prowlarr's YAML indexer definitions directly. The engine lives in `internal/indexer/cardigann/` and supports:
- YAML definition parsing (same format as Prowlarr's `definitions/v11/*.yml`)
- POST-based login with cookie session management
- HTML scraping with CSS selectors (via `goquery`)
- Go template rendering for dynamic inputs/queries
- Filter pipeline (querystring, replace, dateparse, regexp, append, etc.)
- Category mapping (site categories → Newznab standard)

Built-in definitions are embedded via `go:embed` in `internal/indexer/definitions/`. Dropping a `.yml` file into this directory makes it available. The indexer service (`internal/indexer/service.go`) handles CRUD, engine lifecycle caching, credential masking, and parallel multi-indexer search.

**Rationale**: Building a native engine keeps the "single binary" deployment model — no external Prowlarr instance needed. The Cardigann YAML format is a well-established standard with 700+ definitions maintained by the Prowlarr community. For ncore specifically, the format is simple: POST login + HTML scraping. The engine is ~600 lines of Go and uses only two new dependencies (`yaml.v3`, `goquery`). Future indexers can be added by dropping YAML files — no code changes needed.

---

## ADR-034: Download model and CRUD API
**Date**: 2026-03-29
**Status**: Accepted

**Context**: To track torrent downloads across their lifecycle (pending → downloading → seeding → completed), the system needs a persistent record linking a download to a media item, with optional episode/season scoping. qBittorrent integration is a later phase; this first step establishes the data model and API.

**Decision**: A `Download` table tracks each download request with fields: MediaItemID (required), EpisodeID (optional, for episode-level), SeasonNumber (optional, for season packs), IndexerID/IndexerName (denormalized — indexer may be deleted), Title, DownloadURL, Status (7-state enum: pending/downloading/downloaded/importing/seeding/completed/failed), and future-proofing fields (ClientTorrentHash, SavePath, SeedingRequired, LinkedToLibrary). CRUD endpoints: `POST /downloads`, `GET /downloads` (with mediaItemId/status filters), `GET /downloads/{id}`, `PUT /downloads/{id}` (status update).

**Rationale**: Persisting downloads server-side decouples the UI from the torrent client's state, enables retry/audit, and allows computing episode download status. The denormalized IndexerName survives indexer deletion. Future qBittorrent integration will update status via the existing PUT endpoint.

---

## ADR-035: Per-indexer seeding rules
**Date**: 2026-03-29
**Status**: Accepted

**Context**: Different trackers have different seeding requirements. Some require a minimum ratio, others a minimum seed time. These need to be configurable per indexer rather than globally.

**Decision**: Add `SeedMinRatio` (float64) and `SeedMinTime` (int, minutes) as dedicated fields on the Indexer model. Defaults are 0 (no requirement). These are exposed in the API and the indexer management UI. When a download is created from an indexer, these rules will be enforced during the seeding phase (qBittorrent integration — future).

**Rationale**: Dedicated DB fields (not JSON settings) enable querying and make the rules visible in the UI. Per-indexer granularity matches how trackers actually work — a ratio of 1.0 on one tracker and 0.5 on another.

---

## ADR-036: IndexerSearchModal on media detail page
**Date**: 2026-03-29
**Status**: Accepted

**Context**: Users need to search for torrents from the media detail page at three levels: entire item (movie or series), a specific season, or a specific episode. The existing IndexerTryModal was designed for the indexer settings page (single indexer, two-step meta search flow) and doesn't fit this use case.

**Decision**: A new `IndexerSearchModal` component with a single-step flow (no meta search needed — IMDb ID is already known from metadata). Features: indexer dropdown (all enabled indexers or a specific one), editable season/episode filter inputs (pre-filled from the search level), results table with Indexer column (multi-indexer results), and a Download button that calls `POST /downloads`. Search buttons are added at three levels: action bar on the media detail page (item-level), season headers in EpisodeGrid (season-level, `@click.stop`), and episode rows in EpisodeGrid (episode-level).

**Rationale**: Separate component from IndexerTryModal avoids conditional complexity — the two modals serve fundamentally different flows (known IMDb ID vs. discovery). The three-level search hierarchy matches how users think about missing content: "I need this whole series", "I need season 3", "I need S03E07".

---

## ADR-037: Computed episode download status
**Date**: 2026-03-29
**Status**: Accepted

**Context**: After adding a download, the episode list should reflect that a download is in progress — not just show "missing". The Episode model has no status field in the DB; status is computed from `hasFile` and `airDate`.

**Decision**: The `ListMediaEpisodes` handler now also fetches Download records for the media item and computes a per-episode `downloadStatus` field (added to the Episode API schema as an optional enum). The resolution order: episode-level download (by EpisodeID) takes precedence, then season-level download (by SeasonNumber, applied to all episodes in that season), then item-level download (applied to all episodes). When multiple downloads target the same episode, the highest-priority active status wins (downloading > pending > downloaded > importing > seeding). Completed and failed downloads are excluded from the computation (they don't override the "missing" state).

**Rationale**: Computing status at query time rather than storing it keeps the Episode table clean and avoids sync issues between Download and Episode records. The cascade logic (episode → season → item) correctly handles the three download scopes. The frontend EpisodeGrid shows download statuses with a distinct sky-blue color scheme to differentiate from file-based states.

---

## ADR-038: qBittorrent client adapter with cookie-based auth
**Date**: 2026-03-30
**Status**: Accepted

**Context**: Phase 3 requires sending torrents to a download client and tracking their progress. qBittorrent is already running in the homelab (ADR-006). The Web API v2 uses cookie-based authentication (SID cookie from POST `/api/v2/auth/login`).

**Decision**: Build a native Go client in `internal/integration/qbittorrent/` following the TVDB client pattern — mutex-guarded session, lazy authentication, auto-retry on 403 (session expiry). The SID cookie is managed as a plain string field (no `http.CookieJar`). Methods: `TestConnection`, `AddTorrent` (magnet/URL via multipart POST), `GetTorrent`/`GetTorrents` (status polling), and `MapState` (maps qBit's 17+ states to simplified categories). Settings stored as `qbit_url`, `qbit_username`, `qbit_password` with connection test endpoint `POST /settings/test-qbittorrent`.

**Rationale**: Manual SID management keeps the pattern identical to TVDB's bearer token handling — one string field, one mutex, clear invalidation. A separate `QbittorrentTestRequest` schema (url + username + password) avoids overloading the existing `ConnectionTestRequest` (which only has apiKey). The `MapState` helper is included in the client package for immediate use by the download worker.

---

## ADR-039: Download path setting with mutual exclusion from library paths
**Date**: 2026-03-30
**Status**: Accepted

**Context**: qBittorrent needs a directory to save downloaded files. This directory must be within `LIBRARY_BASEPATH` (same filesystem boundary as libraries) but cannot overlap with any library path — otherwise the sync service would pick up incomplete downloads.

**Decision**: A `qbit_download_path` setting selectable via the existing FolderBrowser component on the Settings page. Two-way validation enforces mutual exclusion:
1. **Settings side**: When saving `qbit_download_path`, the settings service validates the path is within `basePath` and does not match any existing library path (`store.ListLibraries()`).
2. **Library side**: When creating or updating a library, the library service reads `qbit_download_path` from settings and rejects if the library path matches.

The library service accepts a `SettingsGetter` interface (just `Get(key) (string, error)`) to avoid circular imports with the settings package.

**Rationale**: Two-way validation is bombproof — neither side can create a conflict regardless of operation order. The interface-based dependency keeps the packages decoupled. Using the existing FolderBrowser component means zero new frontend components.

---

## ADR-040: Download queue worker with ticker-based polling
**Date**: 2026-03-30
**Status**: Accepted

**Context**: Download records are created with status "pending" when users click Download in the IndexerSearchModal. Something needs to pick these up, send them to qBittorrent, and track their progress through the download lifecycle.

**Decision**: A `download.Service` runs a background goroutine with a 30-second ticker. On each tick it:
1. **Sends pending**: Queries downloads with status "pending", calls `qbittorrent.AddTorrent` for each, updates status to "downloading" and stores the torrent hash and save path.
2. **Polls active**: Queries downloads with status "downloading" or "seeding", calls `qbittorrent.GetTorrent` for each by hash, maps qBit state via `MapState`, and updates status accordingly.
3. **Enforces seeding rules**: When a torrent enters the "seeding" state, looks up the indexer's `SeedMinRatio` and `SeedMinTime`. Transitions to "completed" only when both thresholds are met (or if both are 0). If the indexer has been deleted, seeding is considered complete.

The qBittorrent client is lazily created from settings on first use — if settings aren't configured yet, the tick is silently skipped.

**Rationale**: Ticker-based polling is simple and sufficient for a single-user homelab app. 30 seconds balances responsiveness with qBittorrent API load. Lazy client creation means the server starts without errors even if qBittorrent isn't configured yet. Failed torrents are marked immediately so users see the error in the UI.

---

## ADR-041: GORM FK CASCADE constraints replace manual cascade deletes
**Date**: 2026-03-30
**Status**: Accepted

**Context**: Deleting a Library or MediaItem required explicit handler code to cascade-delete all child records (MediaFiles, MediaMetadata, Episodes, SeasonMonitors, Downloads). This was error-prone — the Downloads table was missed initially, leaving orphaned records.

**Decision**: Use GORM's `constraint:OnDelete:CASCADE` tag on all foreign key fields that reference a parent entity:
- `MediaItem.LibraryID` → CASCADE (Library deletion cascades to all its MediaItems)
- `MediaMetadata.MediaItemID` → CASCADE
- `MediaFile.MediaItemID` → CASCADE
- `SeasonMonitor.MediaItemID` → CASCADE
- `Episode.MediaItemID` → CASCADE
- `Download.MediaItemID` → CASCADE
- `Download.EpisodeID` → SET NULL (nullable FK — preserve download record when episode is deleted)

SQLite requires `PRAGMA foreign_keys = ON` to enforce FK constraints, enabled at connection time. Manual cascade delete code removed from handlers; unused `DeleteXxxByMediaItem` methods removed from the Store interface (except those still used by matching/sync services).

**Rationale**: Database-level constraints are more reliable than application-level cascade logic — they can't be forgotten when new child tables are added. Simplifies handler code and reduces the Store interface surface. The DB can be safely deleted and recreated since AutoMigrate rebuilds the schema.

---

## ADR-042: Authenticated torrent fetch via indexer engine + two-step download resolution
**Date**: 2026-03-30
**Status**: Accepted

**Context**: Private trackers require authentication (cookies) to download .torrent files. Passing the download URL directly to qBittorrent's `urls` field fails silently because qBit has no session cookies. Additionally, some trackers (e.g., nCore) return an HTML page at the download URL containing the real .torrent link — a standard Cardigann `download.selectors` pattern.

**Decision**: Fetch .torrent files through the Cardigann engine's authenticated HTTP client (`FetchDownload` on Engine, `FetchTorrent` on indexer.Service), then upload the raw bytes to qBittorrent via multipart file upload (`AddTorrentFile`). If the response is HTML instead of bencode, parse it with the definition's `download.selectors` to extract the real download link and fetch again. Compute info hash locally from the .torrent bytes using a minimal bencode parser + SHA1.

**Rationale**: This is the standard Cardigann flow — `download.selectors` exist exactly for two-step resolution. Fetching through the engine reuses the existing authenticated session. Local hash computation avoids the unreliable `extractHash` (magnet-only) approach.

---

## ADR-043: Downloads section on media detail page with server-side qBit enrichment
**Date**: 2026-03-30
**Status**: Accepted

**Context**: Users had no visibility into download status from the media detail page, and no way to retry, delete, or replace downloads.

**Decision**: Add a `DownloadList` component on the media detail page showing all downloads for the media item. The backend enriches `GET /downloads?mediaItemId=X` with real-time progress/speed from qBittorrent. Added `DELETE /downloads/{id}` (with optional `deleteFiles` query param) and `GET /downloads/{id}/files` (proxies qBit's torrent file listing). The frontend polls every 5s while active downloads exist, supports retry (set status back to pending), delete (removes from DB + qBit), and replace (delete old after new download created via IndexerSearchModal).

**Rationale**: Server-side enrichment avoids exposing qBit credentials to the frontend and reduces round-trips. The replace flow deletes the old download only after the user picks a new one (not immediately), preventing accidental data loss. Torrent file listing is on-demand (user clicks a button) rather than auto-polled.

---

## ADR-044: Release folder isolation and companion file import
**Date**: 2026-03-30
**Status**: Accepted

**Context**: The importer only imported video files, placing them flat in the target directory. Companion files (subtitles, NFO, images) were ignored and lost when the torrent was deleted from qBittorrent. When two releases of the same movie/episode were downloaded, their files mixed in the same folder — making it impossible to cleanly delete one release without affecting the other.

**Decision**: Each import creates a release subfolder named after the torrent title inside the target directory (e.g., `Title (Year)/ReleaseName/video.mkv`). All non-junk torrent files are hardlinked/copied into the release folder — video files get `MediaFile` DB records as before, companion files (subtitles, NFO, images, subtitle subdirectories) are imported alongside but not tracked in the database. On delete, tracked video files are removed first, then release folders containing only companion files (no remaining video files) are cleaned up with `os.RemoveAll`. Known junk files (`.exe`, `.bat`, `.msi`, torrent spam like `RARBG.txt`, `WWW.*.txt`) are skipped during import.

No DB schema changes are required — companion files are isolated by the filesystem structure. The sync service already descends into non-season subdirectories (release folders), so it continues to discover video files inside release subfolders without modification. The delete handler is backward-compatible with the old flat layout: `onlyCompanionsLeft` returns false when other items' video files are present, preventing accidental `RemoveAll`.

**Rationale**: Filesystem isolation via release subfolders is the simplest approach — no new DB tables, no migration, no companion file lifecycle management. Each release is self-contained: its video + companion files live together and are cleaned up together. This matches how Plex/Jellyfin resolve sidecar subtitles (by filename adjacency within the same folder).

---

## ADR-045: Path traversal protection across all filesystem operations
**Date**: 2026-04-01
**Status**: Accepted

**Context**: The application creates directories and writes files based on user input (library paths, download paths) and external data (torrent file names from qBittorrent API, media titles from TMDB/TVDB). Without validation, a malicious torrent with `../../etc/cron.d/evil` in its file names could cause the importer to read or write files outside the intended directories.

**Decision**: Three layers of path traversal defense:

1. **Library service** (`internal/library/service.go`): `validatePath()` uses `filepath.Clean` + `strings.HasPrefix` to ensure all library paths (Create, Update, Browse) stay within `LIBRARY_BASEPATH`. Rejects prefix tricks (e.g., `basePath + "evil"`), relative paths, and empty/whitespace input.

2. **Settings service** (`internal/settings/service.go`): `validateDownloadPath()` applies the same `filepath.Clean` + `HasPrefix` check to the `qbit_download_path` setting, plus mutual exclusion with existing library paths.

3. **Importer** (`internal/importer/path.go`): `safePath()` validates that both source (download dir) and destination (library dir) paths stay within their respective base directories during the import loop. Torrent file names from the qBittorrent API are validated before any filesystem operation (hardlink, copy, mkdir). Files that fail validation are skipped with a warning log.

Additionally, `sanitizePath()` in the importer strips `/`, `\`, and other illegal characters from media titles (TMDB/TVDB) and release folder names before using them in `filepath.Join`, preventing title-based traversal.

**Known limitation**: Symlinks inside allowed directories that point outside are not detected by the string-prefix check. The OS-level path stays within the base, but the resolved target may not. This is documented in test suite (`TestSymlinkTraversal_DocumentedLimitation`). In practice, symlink creation requires existing filesystem access within the base path, and Docker bind-mounts provide an additional boundary.

**Rationale**: Defense in depth — user-facing inputs (library paths, download paths) are validated at the API boundary, and external data (torrent file names) is validated at the import boundary. The `filepath.Clean` + `HasPrefix` pattern is simple, stdlib-only, and proven effective against all standard traversal vectors on Linux. Comprehensive test coverage (69 test cases across 3 packages) exercises adversarial paths including `../`, prefix tricks, empty strings, unicode look-alike slashes, null bytes, and basePath parent escapes.

---

## ADR-046: Monitor worker with auto-grab and season pack preference
**Date**: 2026-04-01
**Status**: Accepted

**Context**: Users want to subscribe to movies and series so that new releases are automatically downloaded when they become available — the core Sonarr/Radarr auto-grab feature.

**Decision**: A background monitor worker (`internal/monitor/`) polls every 15 minutes:

1. **Movies**: Checks release date (from TMDB/TVDB metadata), searches indexers by IMDb ID, filters by quality profile, and creates a download for the best match.
2. **Series**: Builds a list of "wanted" episodes (aired, in a monitored season, no file, no active download), groups by season, searches indexers per-season, and matches results to episodes.

Season pack vs. individual episode preference is controlled by a global setting (`monitor_season_pack_preference`) with three modes:
- `prefer_packs` (default): Season pack preferred when >= 70% of aired episodes in a season are missing; individual episodes for smaller gaps.
- `prefer_episodes`: Always prefers individual episode torrents; season packs only as fallback.
- `packs_only`: Only downloads season packs, never individual episodes.

Per-season monitoring via `SeasonMonitor` model (default: all seasons monitored). `MonitorSearchStartedAt` tracks first unsuccessful search attempt for UI indicators.

**Removed**: `MonitorNewSeasons` field — superseded by planned periodic metadata refresh worker that will detect new seasons automatically.

**Deduplication**: Three-layer protection — wanted list filters out items with active downloads, fresh DB re-check before each `createAutoDownload` call (race condition guard), and active status map covering the full download lifecycle (pending → completed).

**Rationale**: Polling-based approach (vs. webhook/push) is simpler and sufficient for the use case — release dates don't change frequently. The configurable season pack preference addresses the tension between download efficiency (fewer torrents, consistent quality) and bandwidth efficiency (don't re-download episodes you already have).

---

## ADR-047: Atomic Add-to-Library with external episode prefetch
**Date**: 2026-04-01
**Status**: Accepted

**Context**: The Add to Library flow for series required choosing a library, monitor settings, quality profile, and per-season monitoring. The original implementation created the media item in the DB immediately, then applied settings in subsequent requests. This left partial records on failure and allowed the monitor worker to pick up items before the user finalized season choices.

**Decision**: Three changes to make the flow atomic:

1. **External episodes endpoint** (`GET /search/{source}/{externalId}/episodes`): Returns episode data from TMDB/TVDB without touching the DB. The frontend prefetches this on the media preview page so it's ready when the modal opens. Reuses `matching.Service.FetchExternalEpisodes` (new public wrapper around existing `fetchEpisodesFromSource`).

2. **Extended `AddMediaRequest`**: The `POST /libraries/{id}/media` body now accepts optional `monitored`, `mediaProfileId`, and `seasonMonitors[]` fields. Everything is sent in a single request.

3. **DB transaction**: The handler wraps the entire create flow in `Store.WithTx` — a new method on the Store interface that runs a callback inside a GORM transaction. The matching service is given a transactional store via `matching.Service.WithStore(txStore)`. If any step fails (item creation, metadata fetch, season monitor creation), the entire transaction rolls back — no partial records. Poster download runs after the transaction commits to minimize lock duration (network I/O outside the transaction).

The `WithTx` implementation creates a `SQLiteStore` backed by the transactional `*gorm.DB`, so all existing store methods automatically participate in the transaction.

**Frontend flow**: The modal is fully client-side until the final "Add" button. Step 1: library + monitor + quality profile. Step 2 (series): season/episode toggles using prefetched external data. Final click sends one POST with all choices.

**Rationale**: Atomic create prevents partial records and race conditions with the monitor worker. External episode prefetch eliminates wait time in the modal. `WithTx` on the Store interface is a general-purpose pattern reusable for any future multi-step write operations.

---

## ADR-048: Store.WithTx for transactional operations
**Date**: 2026-04-01
**Status**: Accepted

**Context**: The Store interface had no transaction support. Multi-step operations (e.g., create item + metadata + season monitors) were individual DB calls — if one failed mid-way, partial records remained.

**Decision**: Add `WithTx(fn func(Store) error) error` to the Store interface. The SQLite implementation uses GORM's `db.Transaction()` which handles begin/commit/rollback automatically. The callback receives a new `SQLiteStore` instance backed by the transactional `*gorm.DB` — all existing methods work without modification because they use `s.db` internally.

For services that need to participate in a caller's transaction, a `WithStore(store.Store) *Service` pattern creates a shallow clone of the service using the transactional store. Currently implemented on `matching.Service`.

**Rationale**: Adding transaction support at the Store interface level means any handler or service can wrap multi-step writes atomically. The `SQLiteStore{db: tx}` approach requires zero changes to existing CRUD methods. The `WithStore` pattern keeps services unaware of transaction management — the caller controls the transaction scope. Poster download is extracted from `applyMatch` into a separate `DownloadPoster` method called after transaction commit — all callers (`matchSingleItem`, `ManualMatch`, `AddMediaToLibrary` handler) follow this pattern to avoid holding DB write locks during network I/O.

---

## ADR-049: Configurable worker poll intervals via DB settings
**Date**: 2026-04-01
**Status**: Accepted

**Context**: The three background workers (monitor, download, importer) had hardcoded poll intervals. Tuning required code changes and redeployment.

**Decision**: Store worker poll intervals as DB settings (`worker_monitor_interval`, `worker_download_interval`, `worker_importer_interval`), values in seconds. Each worker reads its interval on startup via `settings.GetDurationWithDefault()`, falling back to the previous hardcoded default (monitor: 900s, download: 5s, importer: 10s). Workers subscribe to a settings change notification channel (`settings.Subscribe()`) and dynamically reset their ticker when their interval key changes — no restart required. The settings service gains a pub/sub mechanism: `Subscribe()` returns a `<-chan string` that receives the key name on each `Update()` call. Frontend Settings page exposes the three intervals in a "Workers" section with number inputs.

**Rationale**: DB-backed settings with live notification avoids the need for config file changes or process restarts. The channel-based notification pattern is lightweight and reusable for any future setting that needs to trigger runtime behavior changes. Storing values as seconds (string) is consistent with existing rate limit settings.

---

## ADR-050: Typed Settings API replacing generic key-value array
**Date**: 2026-04-01
**Status**: Accepted

**Context**: The settings API used a generic `{key: string, value: string}[]` array for both GET and PUT. All values were strings — numeric fields like worker intervals and rate limits required string conversion on the frontend. HTML `<input type="number">` naturally produces JavaScript numbers, causing JSON unmarshal errors (`cannot unmarshal number into string`) when the backend received them. Workarounds (frontend `String()` wrappers, backend `interface{}` coercion) were fragile.

**Decision**: Replace the generic `Setting` and `SettingsUpdate` schemas with a single typed `Settings` object where each setting is a named field with its correct type (string, integer, or string enum). The same schema is used for both GET response and PUT request body — all fields are optional so PUT sends only changed fields. The DB layer remains a string key-value store; type conversion (string ↔ int) lives in the API handler layer via `settingsToAPI` and `settingsFromAPI` converter functions. The `sensitive` boolean field is removed from the API — the backend still masks sensitive values in GET responses, and the frontend knows which fields are sensitive by convention.

**Rationale**: An explicit typed schema eliminates stringly-typed bugs, provides IDE autocompletion on both frontend and backend, and lets the OpenAPI code generators produce correct types (`*int` in Go, `number` in TypeScript). The settings key set is closed and known — there's no reason for a generic array. Keeping the DB layer as key-value strings avoids a migration and keeps the settings service (used by workers via `Get`/`GetWithDefault`) unchanged.

---

## ADR-051: Library Copies — completed downloads as file management UI
**Date**: 2026-04-02
**Status**: Accepted

**Context**: When torrents finish seeding, the download worker marks them `completed` and removes them from qBittorrent, but the `Download` DB records persist. Meanwhile, imported files live in release-isolated folders in the library. Users had no way to manage individual release copies (e.g., delete a 480p copy while keeping a 720p one) without deleting the entire media item or using the filesystem directly.

**Decision**: Split the DownloadList component into two visual sections: "Downloads" (active torrents: pending through seeding) and "Library Copies" (completed downloads with `linkedToLibrary=true`). Library copies show simplified cards (no progress/speed/torrent actions) with an inline delete confirmation. Deleting a library copy calls the existing `DELETE /downloads/{id}?deleteFiles=true` endpoint, which already runs `cleanupImportedFiles` — removing the release folder from disk, deleting matching `MediaFile` DB records, cleaning up empty parent directories, and recalculating the media item status.

**Rationale**: No backend changes needed — the `DeleteDownload` handler with `deleteFiles=true` already performs full release folder cleanup via `cleanupImportedFiles` (reconstructs release path from `BuildTargetDir` + `BuildReleaseFolderName`, removes disk files, deletes `MediaFile` records by path prefix, companion file check, empty parent removal, status recalc). The release folder isolation pattern (ADR established in Phase 3) ensures each torrent's files are self-contained in their own subfolder, making per-release deletion safe and clean. Frontend-only change keeps the scope minimal.

---

## ADR-052: Indexer settings merge and password masking safety
**Date**: 2026-04-02
**Status**: Accepted

**Context**: Editing an indexer and saving without changing the password caused the password to be lost. The backend masked password fields (replacing the value with `****...`) before sending to the frontend. On save, the frontend omitted masked values, but still sent a `settings: {}` object — the backend treated any non-nil settings as a full replacement, overwriting the stored JSON with an empty map. Additionally, `<input type="password">` hid the masked `****` prefix from users, making it impossible to tell whether the field contained a masked value or a real password.

**Decision**: Three-layer fix: (1) Backend `Update` now uses `mergeSettings` instead of replacing the entire settings JSON — incoming keys overwrite, missing keys are preserved. (2) `mergeSettings` skips values starting with `****` to prevent masked placeholders from overwriting real credentials. (3) Frontend clears masked fields to empty on edit open, with a placeholder "Unchanged — leave empty to keep current"; empty password fields are excluded from the update request.

**Rationale**: The merge approach matches how other optional fields (name, enabled, priority) already work in `Update` — only provided values change. The three layers provide defense in depth: frontend omits unchanged passwords, backend merge preserves missing keys, and the `****` prefix check catches any masked values that slip through.

---

## ADR-053: Login pre-GET for session cookie establishment
**Date**: 2026-04-02
**Status**: Accepted

**Context**: The Cardigann login engine sent a direct POST to the tracker login page. Some trackers (e.g. nCore) require a session cookie set by a GET request to the login page before accepting the POST — without it, the login fails even with correct credentials.

**Decision**: Add a GET request to the login URL before the POST in `Engine.Login`. The HTTP client's cookie jar captures the session cookie from the GET response, which is then automatically included in the subsequent POST.

**Rationale**: This matches the behavior of Prowlarr/Jackett's Cardigann implementation. The pre-GET is lightweight (single extra request) and harmless for trackers that don't require it. The cookie jar handles propagation automatically.

---

## ADR-054: Environment variable fallback for TMDB/TVDB API keys
**Date**: 2026-04-02
**Status**: Accepted

**Context**: API keys were only configurable via the UI (DB-backed settings, ADR-014). Container and headless deployments benefit from injecting API keys via environment variables without requiring UI setup.

**Decision**: Add `TMDB_APIKEY` and `TVDB_APIKEY` to the koanf config (also available as `MEDIAGATE_TMDB_APIKEY` / `MEDIAGATE_TVDB_APIKEY`). The settings service accepts an `envFallbacks` map at construction. `Get()` checks the DB first — if no DB entry exists, it falls back to the env value. DB always wins when both are set. The Settings API response includes `tmdbApiKeyFromEnv` / `tvdbApiKeyFromEnv` booleans so the frontend can show a subtle hint ("Configured via environment variable") when an env fallback is present.

**Rationale**: DB-first priority ensures UI-saved keys are never overridden unexpectedly. Env fallback supports infrastructure-as-code workflows (Docker Compose, Kubernetes secrets) where API keys are injected at deploy time. The frontend hint is intentionally subtle — it informs without being intrusive, and the user can still test the connection to verify the env key works.

---

## ADR-055: Season monitor modal when enabling monitoring on detail page
**Date**: 2026-04-02
**Status**: Accepted

**Context**: When a series was added without monitoring and the user later enabled the monitor toggle on the detail page, all seasons defaulted to monitored (because missing SeasonMonitor rows default to `monitored=true`). The user had no opportunity to choose which seasons to monitor. Additionally, the Add-to-Library modal showed the season selection step even when monitor was toggled off, which was redundant.

**Decision**: Three changes: (1) When toggling monitor ON for a series on the detail page, intercept the toggle and show a SeasonMonitorModal with per-season toggles (all on by default). On confirm, send `PATCH /media/{id}` with both `monitored: true` and a new `seasonMonitors` array field for atomic upsert. On cancel, leave the item unmonitored. (2) The `MediaItemUpdate` OpenAPI schema gains a `seasonMonitors` field, and the backend handler upserts season monitor records (create-or-update). (3) The Add-to-Library modal skips the season step when the monitor toggle is off, and omits `seasonMonitors` from the request body. (4) Season monitored/unmonitored badges in the EpisodeGrid are hidden when the media item itself is not monitored.

**Rationale**: Monitoring is a deliberate choice — users should always explicitly pick which seasons to track before the auto-grab worker acts on them. Skipping the season step when unmonitored avoids a confusing extra click. Atomic `seasonMonitors` on PATCH keeps the API consistent with the existing create flow (POST) which already supports the same field.

---

## ADR-056: At-rest encryption for sensitive settings
**Date**: 2026-04-02
**Status**: Accepted

**Context**: Sensitive credentials (API keys, passwords) were stored as plaintext in the SQLite database. While the API layer masks values before returning them to clients, direct database access (backups, DB browsers) exposes secrets in cleartext.

**Decision**: Add AES-256-GCM encryption in the `settings.Service` layer. A master key is derived from `MEDIAGATE_SECRET_KEY` env var via SHA-256. Encrypted values are stored with an `enc:` prefix (`enc:<base64(nonce+ciphertext)>`) so the system can distinguish encrypted from plaintext values. If no key is configured, values are stored in plaintext with a startup warning (dev-friendly). An idempotent `MigrateEncryption()` runs at startup to encrypt any existing plaintext sensitive values. The `internal/crypto` package is stdlib-only (no external dependencies).

**Rationale**: Service-layer encryption keeps the store simple and encryption transparent to all callers (Get/Update/List). The `enc:` prefix enables gradual migration without downtime. SHA-256 key derivation is appropriate because the input is a secret key (not a password), so slow KDF is unnecessary. Plaintext fallback avoids breaking dev workflows.

---

## ADR-057: Unified secrets management — indexer credentials in Settings table
**Date**: 2026-04-02
**Status**: Accepted

**Context**: Indexer credentials were stored as plaintext JSON in `Indexer.Settings` column with separate masking logic (`maskSettings` based on definition metadata). This duplicated the settings service's masking pattern and meant indexer secrets weren't covered by at-rest encryption (ADR-056).

**Decision**: Move password-type indexer fields (identified by `field.Type == "password"` in Cardigann definitions) from `Indexer.Settings` JSON to the shared `Settings` table. Key pattern: `indexer:{id}:{fieldName}` (e.g., `indexer:5:password`). Non-sensitive fields (username, text) remain in the JSON column. The `settings.Service` provides `SetIndexerSecret`, `GetIndexerSecrets`, and `DeleteIndexerSecrets` helpers. On indexer delete, cascade-delete removes related Setting rows via `DeleteSettingsByPrefix`. An idempotent `MigrateCredentials()` runs at startup to move existing credentials. Indexer secret keys are automatically excluded from the settings API (`List` filters out `indexer:*` keys).

**Rationale**: Single canonical location for all secrets enables consistent encryption, masking, and auditing. The `indexer:{id}:{field}` key pattern provides natural namespacing. `DeleteSettingsByPrefix` enables clean cascade without FK constraints between Settings and Indexers. The API contract and frontend behavior are unchanged — indexer settings still appear as a `map[string]string` with masked password fields.

---

## ADR-058: JWT + refresh token authentication architecture
**Date**: 2026-04-02
**Status**: Accepted

**Context**: All API endpoints and frontend routes were publicly accessible. Need email/password auth with session persistence (remember-me) without being overly complex. All users have equal access (no roles).

**Decision**: Short-lived JWT access tokens (15 min, HS256, `Authorization: Bearer` header) + long-lived refresh tokens (24h default, 30d with remember-me, stored in DB + HTTP-only cookie). JWT signing key derived from existing `MEDIAGATE_SECRET_KEY` via `crypto.DeriveKey` (SHA-256). Passwords hashed with bcrypt. Refresh tokens are rotated on each use (old revoked, new issued). Login/Refresh/Logout are manual HTTP handlers (not in OpenAPI spec) because oapi-codegen strict server doesn't expose `http.ResponseWriter` for cookie access. SSE uses `?token=` query param fallback since EventSource can't set custom headers. Auth middleware skips public paths (login, refresh, health, poster images). Default user bootstrapped from `DEFAULTUSER_EMAIL`/`DEFAULTUSER_PASSWORD` env vars if no users exist; app exits if neither env vars nor DB users are found.

**Rationale**: JWT + refresh token is a well-understood pattern that balances security (short access token TTL) with UX (transparent refresh). HTTP-only cookies for refresh tokens prevent XSS token theft. Manual handlers for cookie-dependent endpoints keep the OpenAPI-first approach clean for all other endpoints. Deriving the JWT key from the existing secret key avoids adding another config value. Poster images are public because `<img>` tags cannot set `Authorization` headers — these are non-sensitive cached assets anyway.

---

## ADR-059: Initial setup wizard with dynamic library base path
**Date**: 2026-04-02
**Status**: Accepted

**Context**: A fresh installation with an empty database required manually setting env vars (`DEFAULTUSER_EMAIL`/`DEFAULTUSER_PASSWORD`, `LIBRARY_BASEPATH`, API keys) before the app was usable. No browser-based first-run experience existed.

**Decision**: Add a 6-step setup wizard (`/setup`) that runs on first launch: (1) Create admin account, (2) Set library base path, (3) Configure torrent client, (4) Add indexer (skippable), (5) TMDB API key (required), (6) TVDB API key (optional). Onboarding state tracked in DB via `onboarding_step` and `onboarding_completed` settings. Two new unauthenticated endpoints: `POST /api/v1/auth/setup` (first-user creation, guarded by `CountUsers() == 0`) and `GET /api/v1/setup/status`. `LIBRARY_BASEPATH` moved from env-only config to a DB-backed setting with env fallback (same pattern as TMDB/TVDB keys, ADR-054). Library service refactored to use a `BasePathProvider` interface instead of a static string, with `settings.Service.BasePath()` as the implementation. Server starts successfully with 0 users (`Bootstrap()` returns nil with a log message). Frontend router guard checks setup status on every navigation and redirects to `/setup` when incomplete. Existing installations (users exist, no `onboarding_completed` key) are auto-detected as completed — the wizard never appears.

**Rationale**: Browser-based setup eliminates the need for env var configuration on first run, making the app accessible to non-technical users. The `BasePathProvider` interface allows library path to be changed at runtime without restart. The two-endpoint approach (status + setup) keeps the auth flow clean — setup returns the same `LoginResponse` as login, and the wizard steps use the normal authenticated settings API after auto-login. Skippable steps (indexer, TVDB) allow users to get started quickly and configure optional features later.

---

## ADR-060: Status recalculation after match and resync
**Date**: 2026-04-02
**Status**: Accepted

**Context**: When a series was matched (auto or manual), `applyMatch` set the status to `"available"` before episode lists were fetched and stored. `RecalcMediaItemStatus` — which correctly compares aired episodes against files on disk — was never called after matching. Similarly, `ResyncMediaItem` re-scanned files but did not recalculate status. This caused series with partial episode coverage to show as "available" instead of "partial".

**Decision**: (1) Add a `StatusRecalculator` interface in the `matching` package (implemented by `sync.Service`) and inject it via `SetStatusRecalculator()` to avoid circular imports. Call `RecalcMediaItemStatus` at the end of `applyMatch`, after episodes are stored. (2) Call `RecalcMediaItemStatus` in the `ResyncMediaItem` handler after re-scanning files. (3) Inject `*eventbus.Bus` into the matching service via `SetBus()`. Publish `media.item_matched` from `applyMatch` and `media.resync_completed` from the resync handler so the frontend receives real-time status updates via SSE.

**Rationale**: The existing `RecalcMediaItemStatus` function already had the correct partial/available logic (comparing aired episodes against media files). The bug was that it was never invoked after matching or resync. The `StatusRecalculator` interface avoids a `matching → sync` import cycle. Publishing SSE events ensures the frontend reflects the corrected status without requiring a manual page refresh — the frontend already listened for these event types but the backend never emitted them.

---

## ADR-061: Discover page with TMDB trending/popular and recently added
**Date**: 2026-04-02
**Status**: Accepted

**Context**: The home page (`/`) showed static demo data with hard-coded TMDB poster URLs. Needed real content: recently added items from the user's libraries and trending/popular content from TMDB.

**Decision**: Four separate `GET /discover/*` endpoints instead of a single aggregated endpoint. `recently-added` queries the local DB (cross-library, sorted by createdAt DESC, limit 20, metadata-enriched items only). `trending`, `popular-movies`, `popular-series` call TMDB's `/trending/all/week`, `/movie/popular`, `/tv/popular` respectively. New `DiscoverItem` schema (distinct from `MatchCandidate`) with `mediaType` and `rating` fields. TMDB endpoints return empty arrays (not errors) when API key is not configured. Frontend fetches all 4 sections in parallel on mount with independent loading skeletons.

**Rationale**: Separate endpoints allow each section to load and fail independently — recently-added always works even without TMDB configuration. `DiscoverItem` avoids polluting `MatchCandidate` with fields irrelevant to matching (rating, mediaType) and vice versa (confidence, existingMediaId). `VoteAverage` was added to existing `MovieResult`/`TVResult` structs (zero-value ignored by existing consumers) to avoid duplicating types for popular endpoints.

---

## ADR-062: Remote indexer definitions from Prowlarr/Indexers GitHub repo
**Date**: 2026-04-03
**Status**: Accepted

**Context**: Only the embedded `ncore.yml` definition was available. Users needed access to the full Prowlarr indexer catalog (~550 definitions) when adding indexers, without requiring manual YAML management.

**Decision**: On startup, load definitions from a disk cache (`.cache/definitions/`) if fresh (< 24h), otherwise fall back to the embedded `ncore.yml`. A background `RefreshWorker` (60s startup delay, 24h ticker) downloads the Prowlarr/Indexers GitHub tarball (`GET /repos/Prowlarr/Indexers/tarball/master`), extracts `definitions/v11/*.yml` files, parses them with `cardigann.ParseDefinition`, writes to disk cache, and hot-swaps the in-memory definition map under a `sync.RWMutex`. All cached engines are invalidated on refresh. Unparseable definitions are logged and skipped (never fail startup). The `ErrorBlock.Message` field was changed from `string` to a `StringOrText` type with custom `UnmarshalYAML` to handle both `message: "text"` and `message: {text: "text"}` forms used in v11 definitions. Three definitions with invalid YAML (unescaped regex backslashes) in the upstream repo are skipped.

**Rationale**: The tarball approach downloads all ~550 definitions in a single HTTP call (~2-5MB compressed) instead of 550 individual file fetches. Disk caching ensures fast startup and offline operation. The embedded `ncore.yml` fallback guarantees at least one definition is always available. The `RWMutex` on the definitions map allows concurrent reads during search while still supporting hot-swap on refresh. The 24h refresh interval matches GitHub's unauthenticated rate limit (60 req/hour) with ample margin.

---

## ADR-063: Cardigann engine — cookie login, encoding, and URL fixes
**Date**: 2026-04-03
**Status**: Accepted

**Context**: BitHU indexer returned no search results despite passing connection tests. Investigation revealed three issues: (1) cookie-based login method not implemented, (2) ISO-8859-2 encoded responses parsed as raw bytes producing garbled text, (3) URL `$raw` suffix concatenated without `&` separator.

**Decision**: Added `loginCookie()` method that parses `name=value; name2=value2` cookie strings from definition inputs and injects them into the HTTP client's cookie jar. Added `readBody()` helper that detects the definition's `encoding` field and converts non-UTF-8 responses using `golang.org/x/text/encoding/ianaindex`. Fixed URL building to insert `&` between `params.Encode()` and `rawSuffix` when both are non-empty. Also added `FieldDef.Default` support with template rendering for definitions that use default values referencing `.Result`, and search path template rendering via `RenderTemplate`.

**Rationale**: These are all standard Cardigann features used by many Prowlarr definitions. Cookie login is used by trackers like BitHU that authenticate via browser cookies. Encoding support is needed for Hungarian (ISO-8859-2), Russian (windows-1251), and other non-UTF-8 sites. The `$raw` separator fix prevents malformed query strings.

---

## ADR-064: FlareSolverr integration for Cloudflare-protected indexers
**Date**: 2026-04-03
**Status**: Accepted

**Context**: Public indexers like 1337x are behind Cloudflare protection, returning 403 to direct HTTP requests. FlareSolverr is a widely-used Docker sidecar that solves Cloudflare challenges via headless browser. Prowlarr definitions mark these indexers with `info_flaresolverr` setting type.

**Decision**: Added a global `flaresolverr_url` setting (Settings UI with test connection). The engine's `doRequest()` wrapper checks if the definition has an `info_flaresolverr` setting and a URL is configured, then routes GET requests through FlareSolverr's `POST /v1` API. POST requests (login) always go direct. Cookies from FlareSolverr's solved response are injected into the engine's cookie jar for subsequent requests. The indexer add/edit form shows an amber warning banner when a definition needs FlareSolverr but it's not configured, with a link to Settings.

**Rationale**: Transparent proxy approach — no changes to individual definitions. The `doRequest()` wrapper replaces `httpClient.Do` at all GET call sites (pre-login, verifyLogin, search, fetchURL) while login POST stays direct. FlareSolverr URL is injected into engine config at both `getOrCreateEngine` and `TestConnection` paths.

---

## ADR-065: JSON response parsing for Cardigann engine
**Date**: 2026-04-03
**Status**: Accepted

**Context**: ~97 cached indexer definitions use `response: type: json` in their search paths (Milkie, YTS, HHD/UNIT3D, ABNormal, etc.). The engine only supported HTML parsing via goquery, causing these definitions to silently fail.

**Decision**: Added JSON response detection via `SearchPath.Response.Type` field. When `"json"`, the engine unmarshals the response body and uses `resolveJSONPath()` for dot-path traversal (simple keys, nested paths, `key[N]` array indexing, `$` for root, `..key` for parent traversal). Four JSON patterns supported: flat array behind a key (`rows.selector: torrents`), root array (`$`), attribute sub-object (`rows.attribute: attributes`), and nested arrays with parent access (`rows.attribute: torrents`, `rows.multiple: true`). `jsonValueToString()` handles float64→int formatting (no scientific notation) and bool→`"True"`/`"False"` (matching UNIT3D case map key convention). The existing `parseRow` was refactored: field extraction stays HTML/JSON-specific, but defaults/text-rendering/SearchResult-construction moved to shared `buildSearchResult()`.

**Rationale**: Inline JSON path traversal (~40 lines) instead of external library — the selector syntax used in definitions is simple (dot-separated keys + array indexing + parent reference). The `buildSearchResult` refactor ensures defaults, text templates, filters, and result construction are identical for both HTML and JSON paths, avoiding logic duplication. Case mapping in JSON mode compares extracted string values (not CSS selector presence), with `"*"` as wildcard — matching Prowlarr's behavior.

---

## ADR-066: Search headers support for API-key authenticated indexers
**Date**: 2026-04-03
**Status**: Accepted

**Context**: Milkie and other API-based indexers authenticate via custom HTTP headers (e.g. `x-milkie-auth: {{ .Config.apikey }}`) defined in `search.headers`. The engine ignored this field, causing 401 responses.

**Decision**: Added `Headers map[string][]string` to the `Search` struct. In the `Search()` method, after creating the HTTP request, each header value is rendered as a Go template (with the same `TemplateContext` used for inputs) and set on the request.

**Rationale**: Simple addition — reuses existing `RenderTemplate` infrastructure. Connection tests for these indexers often succeed because they test login (which may have no auth requirement) rather than search, so the 401 only manifested during actual searches.

---

## ADR-067: Media detail search sends title as text query fallback
**Date**: 2026-04-03
**Status**: Accepted

**Context**: The IndexerSearchModal (opened from media detail page via "Search Indexers") only sent the IMDB ID to the search API, without the media title. Indexers that don't support IMDB-based search (e.g. Milkie) received an empty text query and returned no results. The IndexerTryModal (on the indexers page) already sent both title and IMDB ID correctly.

**Decision**: Added `query: props.title` to the IndexerSearchModal's GET `/indexers/search` request, matching IndexerTryModal's behavior. Also fixed the title prop passed from MediaDetailView to use `item.title` (plain title) instead of `item.title (year)` — the year suffix caused poor search results on indexers that match by title text.

**Rationale**: The Cardigann engine renders search URL templates using either `.Keywords` (text query) or `.Query.IMDBID`. When IMDB is not supported by a definition, `.Keywords` is the only fallback — it must be populated. Stripping the year avoids false negatives from indexers that don't include the year in their title format.

---

## ADR-068: Download worker retry with exponential backoff
**Date**: 2026-04-03
**Status**: Accepted

**Context**: When qBittorrent is temporarily unreachable (restart, network blip) or an indexer's torrent download fails transiently (rate limit, Cloudflare), `sendPending` immediately marks downloads as `"failed"`. Users must manually click "Retry" in the UI. The monitor worker's auto-grabs are effectively wasted on the first transient error.

**Decision**: Added automatic retry with exponential backoff to the download worker. Three new fields on `Download`: `RetryCount` (int), `NextRetryAt` (*time.Time), `LastError` (string). Backoff schedule: 30s, 2m, 10m, 30m, 1h (5 retries max). A qBit health check (`TestConnection()`) runs before `sendPending` — if qBit is down, the entire send pass is skipped without consuming retry attempts. Manual retry via UI resets all retry state. Frontend shows last error for failed downloads and retry count/next attempt time for pending downloads in backoff.

**Rationale**: Transient failures (qBit restart, indexer rate limit) are common in homelab environments. Burning downloads to "failed" on the first error forces unnecessary manual intervention. The health check prevents retry exhaustion when qBit is completely offline. The 5-retry/1h-max backoff caps total retry window at ~1.5h before giving up — long enough for typical restarts but short enough to surface real problems.

---

## ADR-069: Pure-Go SQLite and cross-platform prod builds
**Date**: 2026-04-03
**Status**: Accepted

**Context**: The project needed cross-platform release binaries (linux/amd64, darwin/arm64, windows/amd64). The original SQLite driver (`gorm.io/driver/sqlite` wrapping `mattn/go-sqlite3`) requires CGO, which makes cross-compilation significantly harder — each target needs a matching C cross-compiler. macOS targets are especially problematic as they require the macOS SDK, which cannot legally be distributed in Docker images. Zig CC was attempted as a universal C cross-compiler but failed on macOS targets due to missing system libraries (`libresolv`, `CoreFoundation`).

**Decision**: Replaced `gorm.io/driver/sqlite` with `github.com/glebarez/sqlite` (wraps `modernc.org/sqlite`, a pure-Go SQLite implementation). Added `Dockerfile.build` (multi-stage: Node frontend build → Go cross-compile) and Makefile targets (`build-linux-amd64`, `build-darwin-arm64`, `build-windows-amd64`, `build-all`). Binaries output to `dist/` via Docker `--output`. All builds use `CGO_ENABLED=0`.

**Rationale**: The pure-Go SQLite driver eliminates all CGO/C-toolchain complexity. Cross-compilation becomes trivial (`GOOS`/`GOARCH` flags only). The multi-stage Dockerfile handles frontend build + API code generation + Go compilation in one reproducible pipeline. The `glebarez/sqlite` driver is a drop-in replacement — only the import path changes, all GORM code remains identical. The ~10-15% performance difference vs C SQLite is negligible for a self-hosted media manager. Also fixed pre-existing TypeScript errors in setup wizard components (optional `message` field on `ConnectionTestResult`) and layout components (`noUncheckedIndexedAccess` compatibility).

---

## ADR-070: Windows path support in setup wizard
**Date**: 2026-04-04
**Status**: Accepted

**Context**: The setup wizard's Library Base Path step validated absolute paths by checking `startsWith('/')`, which only works for Unix paths. On Windows, absolute paths use drive letters (e.g. `F:\mediagate\dist\media\`), causing the wizard to reject valid paths with "Base path must be an absolute path".

**Decision**: Extended the frontend validation in `SetupBasePath.vue` to accept both Unix (`/...`) and Windows (`X:\...` or `X:/...`) absolute paths using the regex `/^[a-zA-Z]:[/\\]/`. No backend changes needed — Go's `filepath.Clean` and `filepath.Separator` are already platform-aware.

**Rationale**: With cross-platform binaries now available (Phase 5.0), Windows is a supported target. The frontend validation must match what the backend accepts on each platform.

---

## ADR-071: Open browser on startup on Windows
**Date**: 2026-04-04
**Status**: Accepted

**Context**: When users launch the Windows binary, they need to manually open a browser and navigate to `http://localhost:<port>`. This is a friction point for non-technical users who expect a desktop-app-like experience.

**Decision**: On Windows, the server opens the default browser at `http://localhost:<port>` immediately before `ListenAndServe`. Implemented via build-tag-separated files: `browser_windows.go` (calls `rundll32 url.dll,FileProtocolHandler`) and `browser_other.go` (no-op). The command is fire-and-forget (`exec.Command.Start()`).

**Rationale**: Minimal code, zero dependencies. Build tags keep the Windows-specific import (`os/exec`) out of other platforms. `rundll32 url.dll` is the standard Windows API for opening URLs in the default browser.

---

## ADR-072: Profile test-search with shared filter logic
**Date**: 2026-04-04
**Status**: Accepted

**Context**: Users had no way to verify that a media profile (quality profile) would produce the expected filtering results before enabling auto-grab on a library. The only option was to enable monitoring and wait — no dry-run capability existed.

**Decision**: Added a `GET /media-profiles/{id}/test-search` endpoint that searches all enabled indexers for a given title and filters results using the same profile logic as the monitor auto-grab worker. The core filtering logic (`indexer.FilterByProfile` in `internal/indexer/filter.go`) is a single shared function called by both the monitor worker and the test-search handler. Frontend adds a "Test" button to each profile row, opening a 3-step wizard modal (search media → [pick season for series] → view filtered results with auto-grab pick highlighted).

**Rationale**: Extracting `FilterByProfile` into the `indexer` package ensures the test endpoint and the monitor always use identical filtering logic — if the filter changes, both paths update automatically. The `indexer` package is the natural home because it owns `TorrentResult` and already depends on `fileparse` for title parsing. The alternative (duplicating filter code in monitor and handler) would risk silent divergence, defeating the purpose of a test feature.

---

## ADR-073: GitHub Actions release pipeline and Proxmox LXC deployment
**Date**: 2026-04-04
**Status**: Accepted

**Context**: The project had cross-platform build targets (`make build-linux-amd64`, etc.) using Docker, but no CI/CD pipeline for automated releases. Deploying to a Proxmox homelab required manual binary copying and service setup. The repository is private, so release assets need authenticated access.

**Decision**: Added two components:

1. **GitHub Actions release workflow** (`.github/workflows/release.yml`): Triggers on `v*` tag push. Builds frontend (Node 22), runs Go code generation (oapi-codegen), cross-compiles 3 binaries (linux/amd64, darwin/arm64, windows/amd64) with `CGO_ENABLED=0 go build -trimpath`, creates a GitHub Release with auto-generated notes and binary assets. Also syncs `deploy/proxmox-lxc.sh` to a public Gist via `popsiclestick/gist-sync-action` (requires `GIST_TOKEN` secret with `gist` scope).

2. **Proxmox LXC deploy script** (`deploy/proxmox-lxc.sh`): Interactive bash script run on a Proxmox host. Creates an unprivileged Debian 12 LXC container via `pct create`, downloads the binary from GitHub Release API using a fine-grained PAT, sets up a `mediagate` system user, systemd service with security hardening (`ProtectSystem=strict`, `NoNewPrivileges`), and installs an update script (`/usr/local/bin/media-gate-update`). Optional features: CIFS NAS mount (credentials in `/etc/cifs-credentials`, fstab entry), DB migration from existing install (`pct push` + matching secret key). The deploy script is distributed via public Gist to solve the bootstrap problem (private repo, no PAT yet).

**Rationale**: The Actions workflow replicates `Dockerfile.build` logic natively (no Docker-in-Docker), runs in GitHub's free tier (2000 min/month for private repos). Semver tags give explicit control over what becomes a release. The Gist sync solves the chicken-and-egg problem of accessing a private repo's deploy script without a PAT. The LXC script supports DB migration (existing secret key + `pct push`) for moving between Proxmox hosts or rebuilding containers. CIFS mount inside the LXC (rather than host bind mount) keeps containers self-contained and portable across multiple Proxmox hosts.

---

## ADR-074: YAML escape sanitization for Prowlarr indexer definitions
**Date**: 2026-04-05
**Status**: Accepted

**Context**: When syncing indexer definitions from the Prowlarr/Indexers GitHub repo, several YAML files fail to parse with Go's `yaml.v3` because they use escape sequences (`\/`, `\d`) that were valid in YAML 1.1 or tolerated by C# YamlDotNet but are rejected by `yaml.v3` (YAML 1.2 strict). This caused affected definitions (e.g. arabtorrents, btarg, swarmazon-api) to be silently dropped — they never loaded at all.

**Decision**: Two-pronged fix:

1. **Regex fallback for ID extraction** (`internal/indexer/definitions/remote.go`): When `yaml.Unmarshal` fails during header-only parsing (to extract the `id` field), a regex `^id:\s*(\S+)` extracts the ID instead. This ensures the raw YAML bytes still enter the definition map even if the file has invalid escapes.

2. **YAML escape sanitizer** (`internal/indexer/cardigann/sanitize.go`): `SanitizeYAML()` scans through YAML content byte-by-byte, tracks double-quoted string boundaries, and doubles backslashes for any escape sequence that `yaml.v3` would reject. Called in `ParseDefinition()` before `yaml.Unmarshal`. Valid escape set verified from `yaml.v3` source (`scannerc.go`): `0 a b t \t n v f r e ' " \ N _ L P x u U (space)`.

**Rationale**: The regex fallback is a minimal, safe change — `id:` always appears at the top level of Cardigann definitions, so a simple regex is reliable. The sanitizer handles the full parse by converting unknown escapes (e.g. `\d` → `\\d`, `\/` → `\\/`) to their literal equivalents, matching what YamlDotNet does implicitly. This is forward-compatible: any future upstream definitions with non-standard escapes will work automatically.

---

## ADR-075: Backend directory restructuring
**Date**: 2026-04-05
**Status**: Accepted

**Context**: The project root mixed Go backend files (`cmd/`, `internal/`, `go.mod`, `go.sum`, `.air.toml`, `.env.example`) with the Vue frontend (`frontend/`), shared API spec (`api/`), CI/CD configs, and docs. As the project grew, the flat structure made it harder to navigate and reason about boundaries between the Go backend and the rest of the repo.

**Decision**: Moved all Go backend files into a `backend/` subdirectory:

- `cmd/server/` → `backend/cmd/server/`
- `internal/` → `backend/internal/`
- `go.mod`, `go.sum` → `backend/go.mod`, `backend/go.sum`
- `.air.toml` → `backend/.air.toml`
- `.env.example` → `backend/.env.example`
- `frontend/embed.go` → `backend/frontend/embed.go` (must be inside Go module root for the embed directive to work)

The `api/` directory stays at the repo root since both the Go backend (`go:generate` with relative paths) and the Vue frontend (`openapi-typescript ../api/openapi.yaml`) use it. The `frontend/` SPA source also stays at the root. Build artifacts flow: `frontend/dist/` → copied to `backend/frontend/dist/` → embedded into Go binary.

The Go module name (`github.com/sumia01/media-gate`) is unchanged. Since `go.mod` moved into `backend/`, that directory is now the Go module root. All internal package import paths (e.g. `github.com/sumia01/media-gate/internal/store`) continue to work without modification — Go resolves them relative to the `go.mod` location.

Updated files: `Makefile` (all Go commands prefixed with `cd backend &&`), `Dockerfile.build` (builder stage `WORKDIR /app/backend`), `.github/workflows/release.yml` (`go-version-file: backend/go.mod`, working-directory for Go steps), `.air.toml` (removed irrelevant exclude dirs), `.gitignore` (updated paths), `backend/internal/api/v1/generate.go` (one extra `../` level for `api/` spec path).

**Rationale**: Clean separation of concerns at the filesystem level. The Go module root trick (keeping the module name unchanged) avoids touching ~25 Go files with import path updates. The `api/` stays shared to avoid duplication or complex symlink setups. The build pipeline (`make build`, `make dev`, Docker, CI) all verified working after the move.

---

## ADR-076: Dead code removal
**Date**: 2026-04-05
**Status**: Accepted

**Context**: A comprehensive backend review identified 36 dead code items across exported methods, event constants, and struct fields. Cleaning these up reduces cognitive load and prevents accidental use of non-functional code paths.

**Decision**: Removed confirmed dead code:

1. **Unused exported methods** (4): `RevokeAllUserTokens` (auth), `BroadcastJSON` (SSE), `AddTorrent` + `extractHash` + `btihRegexp` + `postMultipart` (qBittorrent), `Caps()` (Cardigann engine).
2. **Unused event constants** (5): `ImportStarted`, `MediaItemSynced`, `MediaItemRemoved`, `MediaItemDeleteReq`, `MediaItemDeletePayload` type.
3. **Dead internal struct field** (1): `SearchResult.Description` — set by Cardigann parser but never propagated to `TorrentResult`.

Intentionally kept items after deeper analysis:
- `TemplateContext.False` — used by 69+ Prowlarr YAML definitions as `{{ .False }}` in Go templates at runtime.
- `SearchQuery.Year` / `SearchQuery.Genre` — referenced by 15+ YAML definitions; unimplemented features, not dead code.
- YAML schema fields (`LegacyLinks`, `Caps.Modes`, `AllowRawSearch`, `CountBlock`, `SearchPath.Categories`) — part of the Prowlarr definition format; removing them would silently drop parsed data. Go's `yaml.v3` ignores unknown fields, so they don't break parsing, but they document the upstream schema.
- External API response fields (16 TMDB/TVDB fields) — standard practice for modeling full API responses; low value removing them.

**Rationale**: Only removed items with zero runtime callers/consumers. Kept YAML-template-consumed fields that the initial review incorrectly flagged — external YAML definitions form part of the runtime codepath even though no Go code references the fields directly.

---

## ADR-077: SSE connect race condition fix
**Date**: 2026-04-05
**Status**: Accepted

**Context**: A single browser tab opening a page (e.g. media detail) created 3 SSE connections instead of 1. Three components call `useEventStream()` during initial render (TopBarA via useJobQueue, MediaDetailView, DownloadList). The `connect()` function in `useEventStream.ts` guards against duplicate connections by checking `eventSource.value`, but `eventSource.value` is only assigned after an async ticket fetch resolves. All three components see `null` and each starts its own fetch → openSSE → EventSource.

**Decision**: Added a synchronous `connecting` flag (module-scoped `let connecting = false`). Set to `true` at the top of `connect()` before the async ticket fetch, reset to `false` in `openSSE` (success), `onerror` (failure), and `disconnect()`. Both `connect()` and `useEventStream()` check the flag alongside `eventSource.value`.

**Rationale**: Minimal fix — one boolean flag, no refactoring needed. The flag is synchronous so it's set before any component yields to the event loop, preventing concurrent `connect()` calls. Reset on all exit paths (success, error, explicit disconnect) ensures reconnect logic still works.

---

## ADR-078: Code duplication cleanup — shared providers, worker loop, helpers
**Date**: 2026-04-05
**Status**: Accepted

**Context**: Backend deep review identified 11 code duplication patterns. qBittorrent client construction was copy-pasted across 4 locations with no settings invalidation. The Start/Stop/run worker loop was identical in 3 services. Profile filter unpacking, discover handlers, TMDB/TVDB client creation, year parsing, and several conversion helpers were all duplicated.

**Decision**: Introduced three new packages and several helper functions:

1. **`qbittorrent.Provider`** (`backend/internal/integration/qbittorrent/provider.go`) — lazy-cached qBit client with `Client()` and `Invalidate()`. Uses `SettingsGetter` interface to avoid circular import with settings package. Created once in `main.go`, shared by download/importer/handlers. A goroutine subscribes to settings changes and invalidates the cache when qBit URL/username/password change.
2. **`worker.Loop`** (`backend/internal/worker/loop.go`) — generic ticker-based worker with settings-driven interval, configurable startup delay, and settings-change subscription. Download, importer, and monitor services now embed `*worker.Loop` and only define their `processOnce()`.
3. **`indexer.FilterByMediaProfile`** — accepts `*store.MediaProfile` directly, unmarshals JSON fields internally. Replaces identical unmarshal+filter code in handlers and monitor.
4. **`dateutil.ParseYear`** (`backend/internal/dateutil/dateutil.go`) — shared year parser with 1900–2099 validation, replacing two divergent implementations.
5. **`cachedTMDB`/`cachedTVDB`** on `matching.Service` — mutex-protected client cache keyed by API key, replaces 6 inline `NewClient` calls. Settings tests and discover handlers intentionally left uncached (test clients need fresh keys, discover is infrequent).
6. **`fetchDiscover` + `toDiscoverItem`** — helper on Handlers struct and unified converter, replacing 3+3 near-identical discover functions.
7. **`applyProfileFields`** — replaces `mediaProfileFromAPI` + `updateMediaProfileFromAPI` (85% identical).
8. **`derefString`** — replaces 4-line optional `*string` deref block duplicated in auth handlers.

Intentionally skipped: fetch-by-ID + 404 pattern (Go generics can't express typed response variants cleanly), external detail vs metadata conversion (different purposes, not true duplication).

**Rationale**: Each abstraction was introduced only where 3+ identical copies existed or where the duplication masked a bug (qBit client was never invalidated on settings change despite a comment claiming it was). New packages are minimal — no frameworks, just functions and small structs. The `SettingsGetter` and `SettingsSubscriber` interfaces avoid circular imports without adding complexity.

**Verification update (2026-10-21)**: The shared loop now has package-local [characterization tests](../backend/internal/worker/loop_test.go) for its existing lifecycle, settings interval, trigger, and status behavior. See the verification notes in ADR-109 and ADR-115; no production infrastructure or scheduling behavior changed.

---

## ADR-079: Domain boundary enforcement — thin handlers, fat services
**Date**: 2026-04-05
**Status**: Accepted

**Context**: Backend deep review identified 25 domain boundary violations where HTTP handlers contained business logic (multi-step orchestration, event publishing, status recalculation, torrent/disk cleanup, qBit client calls). This made handlers hard to test in isolation and blurred the line between HTTP concerns and domain logic.

**Decision**: Moved all business logic out of API handlers into service methods across 6 phases:

1. **`media.Service`** (`backend/internal/media/service.go`) — new service for delete orchestration: `DeleteMediaItem` (torrent removal + disk cleanup + poster delete + DB delete + event publish), `DeleteDownload` (torrent removal + imported file cleanup + status recalc + DB delete), `CleanupImportedFiles` (reconstruct release path + remove files + clean empty dirs), `CleanupPostersForLibrary` (list items + remove poster JPGs before FK cascade).
2. **`download.Service`** expanded — `Create` (URL scheme validation + persist + publish DownloadCreated), `UpdateStatus` (set status + reset retry on "pending"), `ListWithProgress` (store query + qBit progress enrichment), `ListTorrentFiles` (qBit client file listing), `Reconcile` (moved from standalone function in main.go).
3. **`sync.Service`** expanded — `AssembleEpisodes` (130-line episode assembly with file presence, season monitors, and download status priority resolution), `UpsertSeasonMonitors` (create-or-update season monitors), `ResyncMediaItem` now internally calls `RecalcMediaItemStatus` and publishes `ResyncCompleted` event via injected bus (`SetBus` setter).
4. **`matching.Service`** expanded — `ManualMatch` returns `(*store.MediaItem, *store.MediaMetadata, error)` with recalc included, `AddMediaToLibraryFull` wraps the full WithTx flow (add + monitored/profile + season monitors + poster download), `TMDBClient()` exposes cached TMDB client for discover handlers.
5. **`importer` package** gained exported `RemoveEmptyParents` and `OnlyCompanionsLeft` filesystem helpers (used by media.Service delete logic).
6. **`flaresolverr` client** extracted from settings service into `backend/internal/integration/flaresolverr/client.go`.
7. **`safenet` package removed** — SSRF protection (private-IP rejection) was counterproductive for a self-hosted app where qBittorrent, FlareSolverr, and other services are typically on local network IPs. URL scheme validation (http/https only) retained inline in download.Service.
8. **`Handlers` struct cleaned** — removed `bus *eventbus.Bus` and `qbit *qbittorrent.Provider` fields (services now own these dependencies).

Result: handlers are 5-15 line HTTP adapters (validate → call service → map to API type). Net: -308 lines, 371 added → simpler handlers, testable services.

**Organization update (2026-10-22)**: Matching's existing service is organized
into responsibility-based files for matching/activity, requests/scopes, search,
provider metadata/episodes, refresh, posters, client caching, credits and content
ratings. See the [package map](ARCHITECTURE.md#matching-package-organization).
This mechanical split preserves declarations and behavior, including the
transaction-bound `WithStore` clone, explicit top-level store use, cache/mutex
ownership and post-commit effects. It introduces no new service, dependency
interface or architectural boundary; deeper responsibility extraction remains
separate work. Later ADR-140/142/144 still govern attribution, atomic activity,
stale candidates and stable episode identity.

**First-batch verification update (2026-10-22)**: Before publication, the full uncached
backend suite passes 1,398 tests across 46 packages and `scripts/lint-all.sh`
passes both backend and frontend lint. Source comparison confirms all 110
matching-package declarations and import mappings are unchanged. Earlier
implementation/review checks also passed 464 focused race cases, the
generated/embedded production build and deterministic smoke with both fake
integrations. These are local results, not a claim of hosted CI or live-provider
coverage; the existing regression tests remain unchanged.

**Responsibility-boundary follow-up (2026-10-22)**: In separately agreed B04
batches, provider-response mappings are now deterministic private functions,
separate from HTTP fetching, client caching, scoring and clock ownership.
Metadata is mapped by value so existing identity/timestamps and conditionally
unassigned fields survive. New/repeat requests share a transaction-scoped
`recordRequestAttribution` operation with named input for actor, scopes,
before-state/new-item baseline and assigned profile. It records intent, final
monitoring effects and correlated activity using only the supplied transaction
store. The service still owns `WithTx`, locks, mutation/before-snapshot order,
duplicate/race handling and post-commit effects; existing repeat-request history
and nil-requester behavior are unchanged. Pure scope functions remain in place.
These are internal function boundaries, not new services or a transaction,
provider, cache or interface framework.

Direct mapping/wire fixtures and real SQLite caller/failure tests add 41 cases.
The composed local checks pass 1,439 uncached backend tests, 505 focused race
cases, both linters, the generated/embedded build and fake-backed smoke. Four
isolated source-overlay regressions fail as intended for zero-runtime retention,
missing activity hints, a wrong new-item marker and swallowed activity errors,
without changing repository source. The fake smoke does not exercise live
metadata providers or establish request-transaction correctness by itself.

**Completion verification (2026-10-22)**: Read-only review also ran all 41 new
characterization cases against the pre-extraction service bodies through a
throwaway Go source overlay; they pass without repository edits. Before
publication, a fresh `go test -count=1 ./...` passes 1,439 tests across 46 packages
and root `scripts/lint-all.sh` passes both linters. These are local gates; hosted
CI must verify the exact published commit independently.

**Rationale**: Self-hosted media manager where all integration targets (qBit, FlareSolverr, TMDB, TVDB) are admin-configured — no untrusted input reaches URL fetch paths, making SSRF protection more harmful than helpful (blocks legitimate local services). The service layer pattern aligns with the existing architecture (library.Service, auth.Service) and makes business logic independently testable. Setter injection (`SetBus`, `SetStatusRecalculator`) breaks circular imports without adding complexity.

## ADR-080: Mobile responsive UI — first pass
**Date**: 2026-04-05
**Status**: Accepted

**Context**: The app had zero mobile-specific responsive behavior. The sidebar was always visible, detail page hero sections used fixed `w-[300px]` poster widths in row flex layouts, action buttons overflowed on narrow screens, and torrent result tables were unusable on phones.

**Decision**: Added mobile-first responsive layout using `md:` (768px) as the mobile/desktop breakpoint:

1. **Sidebar**: Auto-collapsed (hidden) on mobile, opens as fixed overlay (`z-40`) with backdrop. Hamburger button in TopBarA via provide/inject toggle. Desktop behavior unchanged (w-16/w-56). Nav links auto-close sidebar on mobile.
2. **Library detail**: Header switches to `flex-col` on mobile, buttons `flex-wrap`, library path hidden on mobile.
3. **Media detail page**: Back link on own row, action buttons wrap (Unmatch/Delete hidden on mobile), hero stacks vertically (poster centered at max-w-250px above info), cast/crew/external link cards/files section hidden on mobile. Episodes and downloads remain visible.
4. **Discover/preview page**: Same stacked hero and hidden sections treatment.
5. **Torrent result lists**: All 4 components (IndexerSearchModal, IndexerSearchView, IndexerTryModal, TestProfileModal) show desktop table (`hidden md:table`) and mobile card list (`md:hidden`). Mobile cards use 2-row layout: title on row 1, size/S/L/indexer + icon buttons (external-link, download-arrow) on row 2.
6. **Removed `volumeLabel`**: Freeleech/DL/UL volume badges removed from all 4 torrent list components entirely (both desktop and mobile) — the feature was not functioning as intended.

**Rationale**: `md:` breakpoint (768px) aligns with Tailwind defaults and covers phone/tablet split well. The approach keeps desktop layout completely unchanged while adding mobile-only overrides. Hiding secondary information (cast, crew, external links, files) on mobile reduces scroll depth while keeping actionable elements (episodes, downloads, action buttons) accessible. Card layout for torrent results fits phone widths without horizontal scrolling. SVG icons for Open/Download replace text labels to save horizontal space.

## ADR-081: Metadata refresh worker — automatic new season detection
**Date**: 2026-04-05
**Status**: Accepted

**Context**: When a series is added and matched, episodes are fetched from TMDB/TVDB and stored. The monitor worker then auto-grabs missing episodes from indexers. However, if a new season is added to TMDB/TVDB after the initial match, the system never discovers it — there is no periodic metadata refresh. Users must manually re-match to pick up new seasons.

**Decision**: Added a `metarefresh.Service` (`backend/internal/metarefresh/`) background worker that periodically checks TMDB/TVDB for new seasons on monitored series:

1. **`matching.RefreshSeriesMetadata(item, meta)`** — new public method on matching.Service. Calls `GetTV` (TMDB) or `GetSeries` (TVDB) to get current season count, compares to stored `meta.Seasons`. If increased, fetches episodes only for new seasons via `fetchEpisodesFromSource` + `store.CreateEpisode` (no delete+recreate). Also updates `meta.Status` if changed (e.g. "Returning Series" → "Ended").
2. **`metarefresh.Service`** — uses `worker.Loop` with 6-hour default interval (`KeyWorkerMetadataRefreshInterval`), 2-minute startup delay. Lists all monitored series, skips items without metadata or with "Ended"/"Canceled" status. Calls `RefreshSeriesMetadata`, then `RecalcMediaItemStatus` and publishes `MetadataRefreshed` event on changes. 500ms sleep between items for API courtesy.
3. **`MetadataRefreshed` event** — new event type in eventbus, uses existing `MediaItemPayload`. Pushed to frontend via SSE.
4. **Settings UI** — `workerMetadataRefreshInterval` field in OpenAPI Settings schema, convert.go bidirectional mapping, SettingsView.vue input (min 3600s / 1 hour, default 21600s / 6 hours).

**Rationale**: Centralizing TMDB/TVDB client access in matching.Service (via the existing private `cachedTMDB`/`cachedTVDB` and `fetchEpisodesFromSource`) avoids duplicating API client logic. Only fetching new seasons (not delete-all+recreate) prevents briefly removing episodes from the DB, which could confuse the concurrently running monitor worker. Skipping ended/canceled series avoids wasting API calls on shows that won't get new seasons. The 6-hour default is appropriate since metadata changes infrequently (new seasons appear weeks/months apart). The implicit monitoring behavior (missing SeasonMonitor row = monitored) means newly discovered seasons are automatically eligible for auto-grab without any user intervention.

## ADR-082: Remote download path mapping for different NAS mounts
**Date**: 2026-04-05
**Status**: Accepted

**Context**: When MediaGate and qBittorrent run in separate LXC containers, they may mount the same NAS storage at different paths (e.g. MediaGate sees `/mnt/media/downloads`, qBittorrent sees `/mnt/truenas/downloads`). Previously, `qbit_download_path` was used both as the path sent to qBittorrent's `savepath` and as the local path for import/sync/hardlink operations. This only worked when both hosts used identical mount paths.

**Decision**: Added an optional `qbit_save_path` setting (`KeyQBitSavePath`) that, when non-empty, is sent to qBittorrent as the `savepath` instead of `qbit_download_path`. The download record's `SavePath` field continues to store the local `qbit_download_path` so that importer, sync, and hardlink operations work against the correct local filesystem path.

Changes:
1. **OpenAPI spec** — `qbitSavePath` string field on `Settings` schema
2. **Settings constant** — `KeyQBitSavePath = "qbit_save_path"` (no validation — it's a remote path on the qBit host)
3. **API converter** — bidirectional mapping in `settingsToAPI`/`settingsFromAPI`
4. **Download service** — `sendPending()` reads `qbit_save_path`; if non-empty, uses it as `opts.SavePath` for `AddTorrentFile`; `dl.SavePath` remains the local `qbit_download_path`
5. **Frontend** — optional text input in Settings view and setup wizard below the Download Path folder browser

**Rationale**: Minimal, backwards-compatible change — when `qbit_save_path` is empty (default), behavior is identical to before. No filesystem validation on the remote path since MediaGate cannot verify paths on the qBittorrent host. The local `qbit_download_path` continues to be validated against `LIBRARY_BASEPATH` as before.

---

## ADR-083: Check Indexers & Add-and-Download from media preview page
**Date**: 2026-04-05
**Status**: Accepted

**Context**: When browsing TMDB/TVDB search results on the media preview page (`/search/:source/:externalId`), users had no way to check indexer availability before committing to "Add to Library". The only option was to add the item first, then search indexers from the media detail page. This added unnecessary steps when the user just wanted to see if a release was available.

**Decision**: Added two features to the media preview page:

1. **Check Indexers button** — "Check Indexers" button on the preview page top bar (next to "Add to Library") opens `IndexerSearchModal` in browse-only mode. `mediaItemId` prop is now optional; when absent, Download buttons are hidden (both desktop table and mobile cards). The modal shows search results for browsing without requiring a local media item.

2. **Add & Download button** — Each torrent result row in the browse-only modal shows an "Add & Download" button (desktop: text button, mobile: `+` icon). Clicking it opens an inline library picker overlay within the modal. On confirm: `POST /libraries/{id}/media` (creates media item + fetches metadata) → `POST /downloads` (starts torrent download) → navigates to the new media detail page. 409 duplicate detection preserved.

Changes:
1. **IndexerSearchModal.vue** — `mediaItemId` optional, new `source`/`externalId` optional props, new `added` emit, `canAddAndDownload` computed, library fetch on mount, inline library picker overlay, two-step `confirmAddAndDownload` (add-to-library → create download → emit)
2. **MediaPreviewView.vue** — "Check Indexers" button (visible when `imdbId` present), `IndexerSearchModal` with `source`/`externalId` props, `@added` handler navigates to media detail

**Rationale**: Reuses existing `IndexerSearchModal` and add-to-library API — no new backend endpoints needed. The library picker overlay is inline within the existing modal (no nested modal stack), styled consistently with `AddToLibraryModal`. Browse-only mode (no `mediaItemId`) is backwards-compatible — existing callers from `MediaDetailView` pass `mediaItemId` and see the same Download buttons as before.

---

## ADR-084: Library default quality profile
**Date**: 2026-04-06
**Status**: Accepted

**Context**: The `Library` store model already had a `MediaProfileID` field and the API response exposed `mediaProfileId`, but there was no way to set it — the `LibraryCreate` schema only accepted `name`, `path`, `mediaType`. Users had to manually select a quality profile every time they added monitored media to a library.

**Decision**: Enabled setting a default quality profile per library. Changes:

1. **OpenAPI spec** — added optional `mediaProfileId` to `LibraryCreate` schema, used by both POST and PUT endpoints
2. **Backend handlers** — `CreateLibrary` and `UpdateLibrary` now map `req.Body.MediaProfileId` to `lib.MediaProfileID` (nullable — omitting clears it)
3. **Library management UI** — "Default Quality Profile" dropdown in library add/edit modal, profile name badge shown on library cards in list view
4. **Library detail page** — compact profile `<select>` in header action bar next to the Add button, changes persisted immediately via PUT
5. **AddToLibraryModal** — watcher on `selectedLibraryId` pre-populates `selectedProfileId` from the library's `mediaProfileId`, user can still override

**Rationale**: Zero new backend endpoints — the existing `LibraryCreate` schema and PUT handler were extended. The monitor worker's `resolveProfile` already falls back to `Library.MediaProfileID` when a media item has no explicit profile, so the default propagates to auto-grab without any backend logic changes. Pre-selecting in the modal reduces friction without removing user control.

---

## ADR-085: Watched / Seen Tracking
**Date**: 2026-04-06
**Status**: Accepted

**Context**: Users want to track which media they've already watched, regardless of whether it's in a library. This should work from both the media detail page (library items) and the media preview page (global search results). Multi-user households need the option for shared or per-user watched lists.

**Decision**: Implemented a `WatchedItem` store model with full CRUD API and a configurable `watched_list_mode` setting. Key choices:

1. **WatchedItem model** — stores `Source` + `ExternalID` (TMDB/TVDB numeric ID) as the canonical key, plus `ImdbID`, `Title`, `Year`, `MediaType`, `PosterPath` for standalone display without re-fetching. Composite unique index on `(UserID, Source, ExternalID)` prevents duplicates. `UserID` is always stored (FK to User with CASCADE delete).
2. **Global vs per-user mode** — `watched_list_mode` setting (enum: `global`/`per_user`, default `global`). In global mode, all queries ignore `UserID` — anyone marking media as watched makes it visible to everyone. In per-user mode, queries filter by the authenticated user's ID. The setting is changeable at any time via the Settings UI.
3. **API design** — 4 endpoints: `GET /watched` (list), `POST /watched` (create with 409 on duplicate), `DELETE /watched/{id}` (remove), `GET /watched/check?source=...&externalId=...` (quick boolean lookup). The check endpoint is called on page load to determine toggle state without fetching the full list.
4. **No separate service package** — business logic is simple enough (setting check + store calls) that handlers call the store directly, consistent with the thin-handler pattern for straightforward CRUD.
5. **Frontend** — eye icon toggle on both MediaDetailView and MediaPreviewView action bars, dedicated `/watched` page with poster grid and hover-to-unmark, sidebar nav item.

**Rationale**: Keying by `Source + ExternalID` (not IMDb ID) ensures every TMDB/TVDB item can be tracked even when IMDb ID is unavailable (common for series, anime, non-English content). The `UserID` is always stored to enable seamless switching between global and per-user modes without data migration. The configurable mode satisfies both single-user setups (global is simpler) and multi-user households (per-user for privacy).

---

## ADR-086: Watched "seen" badges on discover & library pages, mediaItemId poster fix
**Date**: 2026-04-06
**Status**: Accepted

**Context**: After implementing watched tracking (ADR-085), there was no visual indication on the discover page or library grid that an item had been watched. Additionally, library items stored a local cached filename (e.g. `"8.jpg"`) as `posterPath` when marked watched from MediaDetailView, which the WatchedView couldn't resolve to a displayable URL.

**Decision**: Two changes:

1. **"Seen" badges on card grids** — HomeView (discover) and LibraryDetailView fetch `GET /watched` on mount, build a `Set<"source:externalId">` for O(1) lookups. Green "seen" tag with eye icon SVG appears next to the movie/series type tag (discover) or next to the status pill (library). Discover cards use `item.source + externalId` directly; library cards use `item.metadata.source + externalId` (only for matched items).
2. **Optional `mediaItemId` on WatchedItem** — nullable FK column added to the `WatchedItem` model. MediaDetailView sends `item.id` as `mediaItemId` when marking watched. WatchedView's `itemPosterUrl()` checks `mediaItemId` first — if present, returns `/api/v1/media/{id}/poster` (cached poster from library); otherwise falls back to TMDB URL from `posterPath`. This cleanly separates library items (cached poster via API) from non-library items (direct TMDB URL).

**Rationale**: Using the full watched list rather than a new batch-check endpoint keeps the API surface minimal — the watched list is small for typical users and fetches in parallel with page data. The `mediaItemId` approach solves the poster problem at its root: the watched item now knows whether it has a corresponding library item, and the display logic picks the correct poster source. No need to preserve the original TMDB path in the metadata (which is overwritten by the poster cache system).

---

## ADR-088: Explicit MonitorNewSeasons flag + fully explicit season monitoring
**Date**: 2026-04-07
**Status**: Accepted

**Context**: Season monitoring relied on an implicit default: if no `SeasonMonitor` row existed for a season, it was treated as monitored. This caused a UX problem — when a user enabled monitoring on a series but unchecked all existing seasons (intending to grab only future seasons), the UI showed every season as "unmonitored" with no indication that new seasons would be auto-grabbed. The behavior was correct but invisible and confusing.

**Decision**: Switch to fully explicit season monitoring:

1. **`MonitorNewSeasons` bool** on `MediaItem` (default `true`) — controls whether the metadata refresh worker creates `SeasonMonitor` rows for newly discovered seasons.
2. **Flipped implicit default**: "no `SeasonMonitor` row" now means "not monitored" (previously meant monitored). Both the monitor worker (`processSeries`) and `AssembleEpisodes` updated.
3. **Metarefresh auto-creation**: When `RefreshSeriesMetadata` discovers new seasons and `MonitorNewSeasons` is true, `processOnce` creates explicit `SeasonMonitor(monitored=true)` rows for seasons that lack one.
4. **Migration v3**: Adds the `monitor_new_seasons` column (default true) and backfills explicit `SeasonMonitor` rows for all monitored series — for every season that has episodes but no existing SeasonMonitor row, inserts `monitored=true`. This preserves pre-migration behavior exactly.
5. **Frontend**: "Monitor future seasons" toggle in `SeasonMonitorModal` and `AddToLibraryModal`. "New seasons auto-monitored" badge in `EpisodeGrid`.

**Rationale**: Coupling correct behavior to the absence of data is fragile and untestable. An explicit flag makes the intent visible to users and verifiable in code. The migration ensures zero behavioral regression for existing installations.

---

## ADR-087: Versioned schema migration system
**Date**: 2026-04-06
**Status**: Accepted

**Context**: SQLite's `GORM AutoMigrate` cannot add foreign key constraints to existing tables — that requires a 12-step ALTER TABLE rebuild (create new table, copy data, drop old, rename). The previous approach used `rebuildTablesWithForeignKeys` with a `tableHasForeignKeys` boolean guard: if the table has *any* FK, skip rebuild. This failed when a table already had one FK (e.g. `watched_items.user_id → users`) but needed a new one (`watched_items.media_item_id → media_items ON DELETE SET NULL`). The check returned true, the rebuild was skipped, and the new FK was never created. This made the app's schema unable to reliably evolve across updates.

**Decision**: Replace the ad-hoc FK rebuild functions with a versioned migration system:

1. **`schema_version`** integer stored in the existing `settings` table, read/written via raw SQL (no ORM dependency at startup).
2. **Ordered migration functions** `[]func(*sql.DB) error` — on startup, after GORM AutoMigrate, run all migrations from `current_version+1` to `latest`. Update `schema_version` after each successful migration.
3. **Version 1** (`migrateV1`): Moves the entire previous `rebuildTablesWithForeignKeys` logic (7 tables) plus `cleanupOrphans` into the first migration. Keeps the per-table `tableHasForeignKeys` guard internally so fresh installs (where AutoMigrate already creates FKs from GORM tags) skip the expensive rebuild.
4. **Version 2** (`migrateV2`): Rebuilds `watched_items` specifically to add the `media_item_id` FK with `ON DELETE SET NULL`. Uses `tableHasFKOnColumn` (checks `PRAGMA foreign_key_list` for a specific column) instead of the boolean guard.
5. **Shared `rebuildTable` helper**: Extracted the common 12-step rebuild pattern (disable FKs → begin tx → create `_new` → copy columns → drop old → rename → re-enable FKs → integrity check) into a reusable function.

6. **Explicit `PRAGMA foreign_keys = ON` after migrations**: Both `glebarez/sqlite`'s AutoMigrate and our `rebuildTable` disable `PRAGMA foreign_keys` during table alterations. The `defer`-based restore targets the raw `*sql.DB` connection, which may differ from the pooled connection GORM actually uses for queries. The DSN `?_foreign_keys=ON` only fires at connection open time and doesn't survive a mid-session `PRAGMA foreign_keys = OFF`. Fix: `NewSQLite` explicitly runs `db.Exec("PRAGMA foreign_keys = ON")` on the GORM handle after all migrations complete.

**Rationale**: The boolean `tableHasForeignKeys` guard is fundamentally incompatible with incremental FK additions. A version number provides a clear, ordered, idempotent migration path. Using the existing `settings` table avoids a new model/table. Raw SQL for version read/write avoids GORM lifecycle issues during early startup. Each migration is self-contained and can use targeted PRAGMA checks for the specific constraint it needs to add. The system is simple (no migration DSL, no rollback) because SQLite schema changes are rare and the app is single-binary.

---

## ADR-089: Episode-level monitoring
**Date**: 2026-04-07
**Status**: Accepted

**Context**: Season-level monitoring was the finest granularity available. Users couldn't unmonitor individual episodes within a monitored season (e.g., skip specials or already-watched episodes). Sonarr supports episode-level monitoring with a clear resolution hierarchy, and our users expected the same control.

**Decision**: Add episode-level monitor overrides with hierarchical resolution:

1. **`EpisodeMonitor` model**: Separate table keyed by `(MediaItemID, SeasonNumber, EpisodeNumber)` composite unique index — NOT by `Episode.ID`, because episodes get deleted and recreated on re-match but season+episode numbers are stable identifiers.
2. **Resolution priority** (like Sonarr): `EpisodeMonitor` (explicit override) → `SeasonMonitor` (season-level) → not monitored. Applied consistently in `AssembleEpisodes`, `processSeries` auto-grab, and frontend status display.
3. **Season cascade**: Toggling a season's monitored state deletes all `EpisodeMonitor` rows for that season — episodes inherit the new season-level setting. Applied in `UpsertSeasonMonitors`, `UpdateSeasonMonitor` handler, and frontend `SeasonMonitorModal`.
4. **Item disable cleanup**: Setting `item.monitored = false` deletes all `EpisodeMonitor` rows to prevent stale overrides when re-enabling monitoring.
5. **Metarefresh**: New episodes inherit from season-level — no `EpisodeMonitor` rows created automatically.
6. **API**: New `PUT /media/{id}/episodes/{seasonNumber}/{episodeNumber}/monitor` endpoint. `episodeMonitors` array added to `MediaItemUpdate` and `AddMediaRequest` schemas. `Episode` schema extended with `monitored` boolean.
7. **Store**: 4 new methods — `ListEpisodeMonitorsByMediaItem`, `UpsertEpisodeMonitor`, `DeleteEpisodeMonitorsBySeason`, `DeleteEpisodeMonitorsByMediaItem`. Migration v4 (no-op — AutoMigrate creates the table).
8. **Frontend**: Per-episode toggle buttons in `EpisodeGrid` and `SeasonMonitorModal`. "Unmonitored" episode status (gray styling) for aired episodes that are explicitly unmonitored. `AddToLibraryModal` sends episode overrides (only diffs from season default).

**Rationale**: A separate table avoids schema changes on the existing `Episode` model, survives episode re-creation during re-match, and keeps the Episode model as pure external metadata. The hierarchical resolution minimizes DB rows (only overrides stored) while giving full granularity. The cascade on season toggle prevents confusing orphaned overrides.

---

## ADR-090: Download settings bar + UI consistency pass
**Date**: 2026-04-07
**Status**: Accepted

**Context**: The media detail page had monitoring controls (auto-download toggle, quality profile dropdown) mixed into the top action bar alongside one-shot actions (Match, Search Indexers, Delete). The "Auto-grab" checkbox didn't match the toggle button styling used elsewhere. Season and episode monitoring used inconsistent controls (text tags vs checkboxes). The "New seasons auto-monitored" label was a passive state badge rather than an actionable toggle.

**Decision**: UI consistency and layout improvements:

1. **Download settings bar**: Moved auto-download toggle, "Monitor new seasons" toggle (series only, visible when auto-download enabled), and quality profile dropdown from the top action bar into a dedicated settings row between the hero section and content sections. Applies to both movies and series. Top bar now contains only Watched toggle and action buttons.
2. **Unified toggle styling**: All monitoring controls use the same toggle pill pattern — season toggles (in `EpisodeGrid` header, right-aligned), episode toggles (in episode rows, right-aligned after status badge), auto-download and monitor-new-seasons (in settings bar). Green = on, gray = off, white pill slides.
3. **Renamed "Auto-grab" to "Auto-download"**: Clearer, less jargon. Applied across `MediaDetailView` and `TestProfileModal`.
4. **Renamed "New seasons auto-monitored" to "Monitor new seasons"**: Imperative action label matching toggle pattern, consistent with `SeasonMonitorModal`'s "Monitor future seasons".
5. **Search icon**: Replaced "Search" text buttons in season headers and episode rows with magnifying glass icon (tooltip preserved).
6. **Season header layout**: Split into left group (chevron + name + episode count) and right group (search icon + monitor toggle). Removed "episodes" suffix from badge text (`3/13` instead of `3/13 episodes`).
7. **Non-flickering refetch**: `EpisodeGrid.fetchEpisodes` only sets `loading=true` on initial load (empty state), not on refetches — prevents list disappearing/reappearing when toggling season monitors.

**Rationale**: Grouping persistent settings separately from one-shot actions reduces cognitive load. Consistent toggle styling across all monitoring levels (item → season → episode) creates a coherent visual language. Right-aligning toggles creates a clean column of controls. The settings bar works for both movies and series without special-casing.

## ADR-091: YouTube trailer button via TMDB videos
**Date**: 2026-04-07
**Status**: Accepted

**Context**: Users wanted a quick way to watch trailers for movies and series without leaving the app or searching YouTube manually. TMDB provides trailer/video data via the existing `append_to_response` mechanism at no extra API cost.

**Decision**: Add a "Watch Trailer" button on media detail and preview pages that opens a YouTube link in a new tab.

1. **TMDB client**: Added `videos` to `append_to_response` on `GetMovie` (`credits,videos`) and `GetTV` (`credits,external_ids,videos`). New `VideoResult`/`VideosResult` types, `Videos` field on `MovieDetails`/`TVDetails`.
2. **Trailer selection**: `BestTrailerURL` helper picks the best YouTube trailer with priority: official English > any English > any language, newest first within each tier.
3. **Storage**: Single `TrailerURL string` field on `MediaMetadata` — stores the resolved YouTube URL. GORM AutoMigrate adds the column, no manual migration needed.
4. **API**: Optional `trailerUrl` string on both `MediaMetadata` and `ExternalMediaDetail` schemas.
5. **Frontend**: Red-themed "Watch Trailer" card (play icon + external link) in the Source/IMDb cards row on both `MediaDetailView` and `MediaPreviewView`. Hidden via `v-if` when no trailer available.
6. **TVDB**: Not supported — TVDB v4 API does not expose trailer data. TVDB-only items show no trailer button.

**Rationale**: Zero extra HTTP requests (piggybacks on existing `append_to_response`). Persisting the URL avoids re-fetching on every page load. English preference matches the target audience. Existing matched items get trailers on re-match; no backfill migration needed.

---

## ADR-092: Explicit watched item detach on media item delete
**Date**: 2026-04-08
**Status**: Accepted

**Context**: When a library media item is deleted, `WatchedItem.MediaItemID` should be set to NULL so the watched list falls back to the external TMDB poster URL via `posterPath`. The DB schema has `ON DELETE SET NULL` on the FK, but SQLite's `PRAGMA foreign_keys` is connection-scoped — in a connection-pooled environment the pragma may not be active on every connection, leaving stale `mediaItemId` references. The watched list then tries to load posters via `/api/v1/media/{id}/poster` which 404s (poster file deleted), and while the frontend `onerror` handler attempts a fallback, the broken image flickers before recovery.

**Decision**: Explicitly clear `mediaItemId` on watched items before deleting the media item, as a belt-and-suspenders approach alongside the FK SET NULL.

1. **Store interface**: Added `ClearWatchedMediaItemID(mediaItemID uint) error` — sets `media_item_id = NULL` on all watched items referencing the given media item.
2. **SQLite implementation**: `UPDATE watched_items SET media_item_id = NULL WHERE media_item_id = ?`.
3. **Delete flow**: `media.Service.DeleteMediaItem` calls `ClearWatchedMediaItemID` after deleting the poster file and before deleting the DB record. Failure is logged but non-fatal (best-effort).

**Rationale**: The FK SET NULL may not fire reliably due to SQLite connection pooling and per-connection PRAGMA state. Explicit cleanup guarantees that watched items always fall back to the TMDB `posterPath` URL when their library item is removed, regardless of driver behavior. The cost is one extra UPDATE query per delete — negligible for a rare operation.

**Legacy poster recovery (2026-11-13)**: Detaching a library link alone does not restore artwork when an older watched snapshot contains a local filename such as `52.jpg`, rather than an external path. Current matching preserves provider poster paths, but those historical snapshots remain. Watched now prefers the cached library poster, then the saved external URL; if neither is usable, it resolves artwork through the existing authenticated external-detail endpoint using `(source, mediaType, externalId)`. Recovery is read-only, shared per exact identity within the view, limited to four concurrent requests, and cancelled on unmount. Each card tries an image URL at most once, and each identity is looked up at most once per view; missing/provider-failed artwork keeps the placeholder. No migration, production data repair, or new endpoint is needed. The older deletion implementation described above is historical; current Store/FK cleanup owns detachment.

**Recovery verification**: Six regression tests cover legacy filenames, cached/external fallbacks, failed-URL loop prevention, exact-identity sharing, provider failures, bounded requests and unmount/late responses. All 122 frontend tests, type-check, both linters (`scripts/lint-all.sh`) and `make build` pass. The full uncached backend suite also passes (`go test -count=1 ./...`, 1,453 tests). A fake-only built-binary harness passes search-to-import smoke; synthetic local browser fixtures verify five recovered/valid images and a failure placeholder at 1440×1000, sidebar-visible 1024×768, 390×844 and 667×375 without horizontal overflow. Delayed recovery preserves exact card bounds, and navigation aborts the request without a late image on the next page. The instance was stopped with artifacts retained. Production inspection was read-only; no deployment is claimed.

---

## ADR-093: Store subpackage split — `store/sqlite/`
**Date**: 2026-04-08
**Status**: Accepted

**Context**: The `store/sqlite.go` file had grown to 1093 lines, containing all SQLite CRUD implementations for 14+ domain entities, plus versioned migrations, table rebuild helpers, and orphan cleanup — all in a single file. While functional, this made the codebase hard for a human to navigate. Additionally, the `SQLiteStore` type lived in the same package as the `Store` interface and models, which would make adding a second database backend (e.g. Postgres) awkward — both implementations would need to coexist in the same package or the interface would need to move.

**Decision**: Split the SQLite implementation into a `store/sqlite/` subpackage with one file per domain entity.

1. **New package**: `backend/internal/store/sqlite/` (package `sqlite`)
2. **`sqlite.go`**: `SQLiteStore` struct, `New()` constructor (renamed from `NewSQLite()`), `Ping()`, `Close()`, `WithTx()`, and generic CRUD helpers (`getByID`, `save`, `deleteByID`)
3. **`migrations.go`**: All versioned migration infrastructure — `migrations` slice, `getSchemaVersion`/`setSchemaVersion`, `runMigrations`, `migrateV1`–`migrateV4`, `rebuildTable`, `tableHasForeignKeys`/`tableHasFKOnColumn`, `cleanupOrphans`
4. **Domain CRUD files** (14 files): `library.go`, `media_item.go`, `media_metadata.go`, `media_profile.go`, `media_file.go`, `season_monitor.go`, `episode_monitor.go`, `episode.go`, `setting.go`, `job_record.go`, `indexer.go`, `download.go`, `user.go`, `watched_item.go`
5. **`store/` retains**: `store.go` (interface + `ErrNotFound`) and `models.go` (all model structs) — unchanged
6. **Consumer impact**: Only `main.go` changed (`store.NewSQLite()` → `sqlite.New()`). All other ~28 files import `store` for the interface and models only.

**Rationale**: Each CRUD file is 20–90 lines — immediately scannable by a human. The subpackage pattern (`store/sqlite/`, future `store/postgres/`) mirrors Go convention for pluggable backend implementations. The `Store` interface and models remain in the parent package, shared by all backends. Constructor rename from `NewSQLite` to `New` follows Go naming convention since the package name already provides context.

---

## ADR-094: "In library" badge on discover page
**Date**: 2026-04-08
**Status**: Accepted

**Context**: The discover page (trending, popular movies/series) shows TMDB items, but there's no way to tell which ones are already in the user's library. Users might click a trending item only to find they already have it. The existing "seen" badge pattern (batch lookup via `Set`) was proven effective for watched items.

**Decision**: Add an "in library" indicator to discover cards using the same batch-lookup pattern as the "seen" badge.

1. **API endpoint**: `GET /api/v1/media/external-ids` returns `{source, externalId, mediaItemId}[]` — all matched media metadata pairs. Lightweight: only 3 columns selected via GORM `Select`.
2. **Store method**: `ListMediaMetadataExternalIDs()` on the `Store` interface, implemented in `store/sqlite/media_metadata.go`.
3. **Frontend**: `HomeView.vue` fetches the endpoint on mount, builds a `Map<string, number>` keyed by `source:externalId` → `mediaItemId`. Sky-blue badge with house icon on trending/popular cards.
4. **Navigation shortcut**: Clicking an "in library" discover item navigates directly to `/media/:id` (library detail page) instead of the TMDB preview page — `goToPreview()` checks `libraryMap` first.

**Rationale**: Mirrors the proven "seen" badge pattern — single API call, client-side `Map` for O(1) lookups, no per-card backend queries. Adding `mediaItemId` to the response enables the navigation shortcut without extra requests. The `Map` (vs `Set` for watched) is the only structural difference since we need the ID for routing.

---

## ADR-095: All Downloads page
**Date**: 2026-04-08
**Status**: Accepted

**Context**: Downloads were only visible within individual media detail pages — there was no way to see a global overview of all downloads across the system. Users had to navigate to each media item to check download progress, failures, or seeding status.

**Decision**: Add a dedicated `/downloads` page listing all downloads system-wide, with a new `mediaItemTitle` field on the `Download` API response.

1. **OpenAPI schema**: Added optional `mediaItemTitle` string field to the `Download` schema.
2. **Store layer**: `ListDownloads()` now uses `LEFT JOIN media_items ON media_items.id = downloads.media_item_id` with `Select("downloads.*, media_items.title AS media_item_title")`. The `Download` model has a `MediaItemTitle string \`gorm:"-"\`` field (not a DB column, populated by the JOIN).
3. **Converter**: `downloadToAPI()` maps `MediaItemTitle` when non-empty.
4. **Frontend**: `DownloadsView.vue` — calls `GET /downloads` with no `mediaItemId` filter. Same row structure as `DownloadList.vue` (status/season/indexer badges, progress bar, speed, error/retry info). Adds media item title as a clickable link and an "open in library" icon button (replaces "Replace"). Status filter dropdown. SSE + polling for live updates.
5. **Navigation**: Route at `/downloads` (lazy-loaded), sidebar item in `staticTop` after "Watched".

**Rationale**: Reuses the existing `GET /downloads` endpoint (already supports unfiltered listing). The `mediaItemTitle` JOIN is cheap (LEFT JOIN on indexed FK) and avoids N+1 frontend queries. The page mirrors the per-media download row styling for consistency, while adding the media context needed for a global view.

---

## ADR-096: Per-connection SQLite foreign key enforcement
**Date**: 2026-04-08
**Status**: Accepted

**Context**: SQLite's `PRAGMA foreign_keys` is per-connection, not per-database. The previous DSN parameter `?_foreign_keys=ON` only set the pragma on the initial connection. With GORM's connection pool, subsequent connections could operate without FK enforcement, causing CASCADE and SET NULL actions to silently not fire — resulting in orphan records (e.g. downloads referencing deleted media items).

**Decision**: Switch from `?_foreign_keys=ON` to `?_pragma=foreign_keys(1)` in the SQLite DSN. This is a `glebarez/sqlite` driver feature that executes the specified PRAGMA on every new connection opened by the pool. The existing `db.Exec("PRAGMA foreign_keys = ON")` after migrations remains as belt-and-suspenders. Startup orphan cleanup (`cleanupOrphans`) also remains to handle legacy data.

**Rationale**: `_pragma=` is the driver's built-in mechanism for per-connection initialization — it guarantees FK enforcement on every pooled connection without requiring custom connection hooks or `SetMaxOpenConns(1)`. Zero performance cost, eliminates the root cause of orphan records.

---

## ADR-097: Discord webhook notifications
**Date**: 2026-04-08
**Status**: Accepted

**Context**: Users had no way to receive push notifications when downloads completed and were imported into their library. The only feedback was in-browser SSE events, requiring the UI to be open.

**Decision**: Add Discord webhook notifications as the first outbound notification channel, triggered by the `ImportCompleted` eventbus event.

1. **Integration client** (`backend/internal/integration/discord/client.go`): Discord webhook HTTP client following the existing integration pattern (alongside `tmdb`, `tvdb`, `qbittorrent`, `flaresolverr`). Builder-pattern `Embed` struct supporting author, title, description, color, thumbnail, fields, footer, and timestamp. `TestConnection()` sends a test embed.
2. **Notification service** (`backend/internal/notification/service.go`): Subscribes to `eventbus.ImportCompleted` before `bus.Start()`. Handler looks up download title and media metadata (overview, poster, rating, genres, TMDB/IMDb IDs) from the store, constructs a Radarr-style rich embed with TMDB poster thumbnail, and posts to the configured webhook. Errors are logged but never block the event bus.
3. **Settings**: `discord_webhook_url` key marked as sensitive (encrypted at rest, masked in API responses). URL validation on save. Clearing the URL deletes the DB row entirely (avoids `maskValue("")` returning `"****"` for an empty value). When no URL is configured, the notification handler returns immediately — feature is implicitly disabled.
4. **API**: `discordWebhookUrl` field on `Settings` schema, `POST /settings/test-discord` endpoint with `DiscordTestRequest` schema. `TestDiscord()` on settings service follows the `TestFlareSolverr` pattern.
5. **Frontend**: "Notifications" section in Settings page with Discord card — webhook URL input with show/hide toggle, "Test Webhook" button, red "Disconnect" button (visible only when URL is configured). Disconnect sends `PUT /settings { discordWebhookUrl: "" }` which triggers row deletion.

**Rationale**: Discord webhooks are simple HTTP POSTs with no authentication handshake — a single `client.go` file covers the entire integration. The notification service is decoupled from both the importer and Discord via the event bus, making it trivial to add future notification channels (Telegram, email, etc.) by subscribing to the same events. Sensitive key treatment ensures webhook tokens (embedded in the URL) are encrypted at rest.

---

## ADR-098: Cardigann download auth and filter fixes
**Date**: 2026-04-09
**Status**: Accepted

**Context**: Indexers like Milkie use API key authentication for both search and download requests. Search worked but torrent downloads failed with 401/400 errors. Three interrelated bugs prevented proper download authentication:

1. `search.headers` (e.g. `x-milkie-auth`) were only applied to search requests, not download requests in `fetchURL`.
2. The `urlencode` filter was missing from the Cardigann filter engine — the `default` switch branch silently returned values unchanged.
3. Text fields with filters (e.g. `_apikey` with `urlencode`) had filters skipped entirely: `extractField` returned the raw template for later rendering, but `buildSearchResult` only rendered the template without applying the field's filters afterward.

**Decision**: Fix all three issues in the Cardigann engine:

1. **Apply `search.headers` to download requests** (`engine.go:fetchURL`): Render `e.def.Search.Headers` with a `TemplateContext` containing `e.config` and set them on the download HTTP request, mirroring what `Search` already does.
2. **Add `urlencode` filter** (`filters.go`): `case "urlencode": return url.QueryEscape(value), nil` — uses Go's `url.QueryEscape` which correctly encodes `+` as `%2B`.
3. **Apply filters after text field rendering** (`engine.go:buildSearchResult`): After `RenderTemplate` for text fields, call `ApplyFilters` with the field's filters on the rendered value.

**Rationale**: These are complementary fixes — any indexer using header-based auth on downloads, URL-encoded credentials in download links, or filtered text fields was silently broken. The fixes are minimal and localized to the Cardigann engine with no API or schema changes.

---

## ADR-099: Discover category pages with infinite scroll
**Date**: 2026-04-09
**Status**: Accepted

**Context**: The discover home page shows 20 items per section (TMDB default page size) with no way to browse deeper. Users wanting to explore more trending or popular content had to leave the app. TMDB's API supports pagination via a `page` query parameter (up to 500 pages of 20 results each).

**Decision**: Add dedicated category sub-pages (`/discover/trending`, `/discover/popular-movies`, `/discover/popular-series`) with infinite scroll, linked from "See more" on the home page:

1. **TMDB client**: `TrendingAll`, `PopularMovies`, `PopularTV` now accept `page int` and return `(results, totalPages, error)`. Uses existing `getWithParams` to pass `page` to TMDB API.
2. **OpenAPI spec**: Optional `page` query param (default 1) + `page`/`totalPages` response fields on the 3 discover endpoints. `recently-added` unchanged (local data, fixed set).
3. **Backend handlers**: Read `page` from request params (default 1), pass to TMDB client, return pagination metadata in response. `fetchDiscover` helper updated to propagate `totalPages`.
4. **`DiscoverCard.vue`**: Reusable card component extracted from HomeView — poster, mediaType/inLibrary/seen badges, rating, title, year. Used by both HomeView and category pages.
5. **`DiscoverCategoryView.vue`**: Single view handling all 3 categories via route prop. `IntersectionObserver` on sentinel element with 200px rootMargin for pre-fetching. Stops when `page >= totalPages`.
6. **Router**: `afterEach` hook scrolls `<main>` to top on navigation (LayoutA uses inner scroll container with `overflow-y-auto`, so Vue Router's `scrollBehavior` doesn't apply).

**Rationale**: One parameterized view component (`category` prop) avoids 3 near-identical files. `IntersectionObserver` is more performant than scroll event listeners and handles edge cases (fast scroll, resize) automatically. The 200px rootMargin pre-fetches before the user reaches the bottom, making scrolling feel seamless. Extracting `DiscoverCard` eliminates ~100 lines of duplicated card markup across HomeView's 3 discover sections.

---

## ADR-100: Subtitle search & download (Bazarr replacement)
**Date**: 2026-04-13
**Status**: Accepted

**Context**: MediaGate relies on external Bazarr for subtitle management. Bazarr is another service to deploy and configure, with its own database and settings. Subtitle search and download is a natural extension of the media management workflow — search by TMDB/IMDB ID, file hash, and release name; score results; download to the correct library folder.

**Decision**: Build subtitle support directly into MediaGate with a provider-based architecture:

1. **OpenSubtitles.com client** (`backend/internal/integration/opensubtitles/`): REST API client with JWT auth (user+password+API key), mutex-protected token, `base_url` capture from login response for download endpoint routing, 401 retry with fresh HTTP request body, file hash computation (first+last 64KB as uint64 LE sum + filesize, 16-digit hex).
2. **Generic Provider interface** (`backend/internal/subtitle/provider.go`): `Search(ctx, SearchRequest) ([]SearchResult, error)` and `Download(ctx, providerFileID) (*DownloadedFile, error)` — enables future providers (e.g. Addic7ed, Subscene) without service changes.
3. **Subtitle service** (`backend/internal/subtitle/service.go`): Coordinates search (multi-provider, rate-limited), download (determines save path using `importer.BuildTargetDir`, writes file, creates DB record, publishes event), list, delete (disk + DB), and auto-search on import completion.
4. **Scoring algorithm** (`score.go`): Hash match (+500), release group exact match (+200), partial token overlap (+100), language priority (50→0), trusted source (+50), download count (capped at 30), HI penalty (-50), foreign-only penalty (-100).
5. **Auto-search**: `HandleImportCompleted` subscribes to `eventbus.ImportCompleted`, checks `subtitle_auto_search` setting, searches all providers, downloads best result per configured language. Uses `DownloadOpts` struct to pass metadata (source, release name, score, flags) through a single `Download()` call — avoids double-create bug (GORM `Create` always inserts).
6. **Frontend**: `SubtitleSearchModal` (follows `IndexerSearchModal` pattern), `SubtitleList` for movies with SSE-driven refresh, EpisodeGrid subtitle search buttons at season/episode level, auto-subtitle toggle in download settings bar, Settings UI for credentials and preferences.

**Rationale**: Provider interface mirrors the indexer pattern — new subtitle sources slot in without touching the service layer. Scoring is simpler than Bazarr's (no ML, no fuzzy FPS matching) but covers the key signals (hash match, release name, language priority). File hash computation follows the OpenSubtitles spec exactly, enabling hash-based matching when media files exist on disk. Auto-search on import completion is the same event-driven pattern used by Discord notifications. The `DownloadOpts` pattern eliminates the double-create issue where `HandleImportCompleted` was calling both `Download()` (which creates a DB record) and then `CreateSubtitle()` again.

## ADR-101: Sample file filtering and subtitle placement improvements
**Date**: 2026-04-14
**Status**: Accepted

**Context**: Torrent releases often contain "sample" video files (short preview clips in `Sample/` directories or with `sample` in the filename). These were being imported as regular `MediaFile` records, causing subtitle auto-download to place subtitles next to the sample file instead of the main video. Additionally, `findMatchingMediaFile` returned the first DB match (non-deterministic ordering) rather than the largest file, and deleting a download did not clean up associated subtitle DB records.

**Decision**: Three-layer fix:

1. **Sample detection** (`fileparse.IsSampleFile`): Regex-based detection matching "sample" as a discrete word-boundary token in file paths and names (`(?i)(?:^|[._\-/\\ ])sample(?:$|[._\-/\\ ])`). Applied in importer (skip sample files entirely — no hardlink, no MediaFile record), and sync scanner (skip sample directories and files in `scanMediaFolder` and `scanVideoDir`).
2. **Subtitle placement** (`subtitle.findMatchingMediaFile`): Changed from "return first match" to "return largest match by Size". When multiple MediaFiles match the same season/episode, the largest file (the actual content, not the sample) is always preferred for subtitle placement and file hash computation.
3. **Subtitle cleanup on download delete** (`media.CleanupImportedFiles`): After deleting MediaFile records, now also deletes Subtitle DB records whose `FilePath` falls under the release folder, and publishes `SubtitleDeleted` events so the frontend updates via SSE without manual refresh.

**Rationale**: Root cause fix (don't import samples) prevents the issue system-wide. The largest-file preference is a defensive layer for edge cases where samples exist on disk (e.g. user-added files). The subtitle cleanup fix addresses a pre-existing gap where `CleanupImportedFiles` removed files and MediaFile records but left orphaned Subtitle DB rows — the FK `OnDelete:SET NULL` on `MediaFileID` kept subtitle rows alive even after their associated MediaFile was deleted.

---

## ADR-102: In-process self-update via GitHub Releases
**Date**: 2026-04-15
**Status**: Accepted

**Context**: Media Gate runs as a single binary on a private GitHub repo. Updates were previously manual via a shell script (`media-gate-update`). Users want one-click updates from the UI without SSH access.

**Decision**: Linux-only in-process self-update gated by four preconditions: `runtime.GOOS == "linux"`, non-dev build (`version != "dev"`), and both `MEDIAGATE_GITHUB_TOKEN` and `MEDIAGATE_GITHUB_REPO` env vars present. When all conditions are met:

1. **Periodic check** via `worker.Loop` (default 6h interval, configurable via `worker_update_check_interval` setting) polls `GET /repos/{owner}/{repo}/releases/latest` on the GitHub API.
2. **SSE notification** — when a newer version is found (semver comparison), publishes `app.update_available` event so the frontend can show an update indicator in the top bar.
3. **Apply** — downloads the release asset (`media-gate-linux-amd64`), writes to a temp file, `chmod 0755`, backs up the current binary (`.bak` suffix), `os.Rename` replaces the running binary, then `syscall.Exec` re-execs the process in-place (PID preserved — systemd sees no restart).
4. **Frontend restart detection** — after triggering apply, the frontend polls `/api/v1/health` every 2s until the server comes back, then reloads the page.

Token source: systemd `EnvironmentFile=-/etc/media-gate/github.conf` loads `MEDIAGATE_GITHUB_TOKEN` and `MEDIAGATE_GITHUB_REPO` into the process environment. The deploy script writes both `GH_*` (for the legacy shell update script) and `MEDIAGATE_*` prefixed vars.

**Rationale**: In-process `syscall.Exec` is the simplest approach for a single-binary app on Linux — no external update agent, no systemd interaction, no privilege escalation. The binary can be replaced while running on Linux (inode semantics). Graceful degradation: when preconditions aren't met, the updater is nil, handlers return `enabled: false`, and the frontend shows "not available". No token in UI — GitHub credentials are infrastructure config, not user settings.

---

## ADR-103: Always-on OTel instrumentation with noop/real TracerProvider hot-swap
**Date**: 2026-04-21
**Status**: Accepted

**Context**: Want OpenTelemetry tracing configurable from the Settings UI at runtime (enable/disable, change endpoint) without restarting the app. Previously OTel was env-var only and required a restart.

**Decision**: All instrumentation is registered unconditionally at startup — `otelhttp.NewTransport` on the shared HTTP client, `otelhttp.NewHandler` on the server mux, GORM tracing plugin, and OTel spans in worker loops. A `telemetry.Manager` controls whether the global `TracerProvider` is a real OTLP exporter or `noop.NewTracerProvider()`. When OTel is disabled, the noop provider makes all instrumentation zero-cost. `Manager.Reconfigure()` hot-swaps the provider by shutting down the old one and calling `otel.SetTracerProvider()` — all existing instrumentation follows automatically.

Configuration is stored in the settings DB (`otel_enabled`, `otel_endpoint`, `otel_service`). The settings change subscriber in main.go calls `Reconfigure()` when any OTel key changes. Env-var fallback was intentionally removed — OTel is purely UI-driven.

A single shared `*http.Client` with `otelhttp.NewTransport` is injected into all integration clients (TMDB, TVDB, qBit, OpenSubtitles, Discord, FlareSolverr) replacing per-client HTTP client creation.

**Rationale**: The noop provider pattern eliminates all conditional `if otelEnabled` logic — instrumentation is always wired up, the provider determines whether spans actually go anywhere. This is the idiomatic OTel Go approach and means zero code paths differ between enabled/disabled states. Shared HTTP client ensures consistent timeouts and tracing across all external calls.

---

## ADR-104: Indexer definition refresh worker migrated to worker.Loop
**Date**: 2026-04-24
**Status**: Accepted

**Context**: The indexer definition refresh worker was the only periodic background worker not using the shared `worker.Loop` abstraction. It had a hand-rolled `time.NewTicker` goroutine with a hardcoded 24h interval, duplicating logic that `worker.Loop` already provides (startup delay, ticker, graceful stop). Unlike all other workers, its interval was not configurable via settings.

**Decision**: Replaced the custom `RefreshWorker` implementation with `worker.Loop` composition. Added `KeyWorkerIndexerDefRefreshInterval` setting key (`worker_indexer_def_refresh_interval`) so the interval is configurable from the DB/UI like all other workers. `NewRefreshWorker` now accepts `*settings.Service` in addition to the existing parameters.

**Rationale**: Consistency — all 6 periodic workers now use the same `worker.Loop` pattern. The migration gains OTel tracing on every tick, dynamic interval hot-reload on settings change, and eliminates ~30 lines of duplicated goroutine management code. The 24h default interval and 60s startup delay are preserved.

---

## ADR-105: Title-based season pack detection in monitor download map
**Date**: 2026-04-28
**Status**: Accepted

**Context**: The monitor worker's `buildDownloadMap` treated any download with `season_number != nil && episode_id == nil` as a season pack, blocking all episodes in that season from auto-download. Downloads created via the UI (manual grab from IndexerSearchModal) set `season_number` but not `episode_id` even for single-episode torrents — the frontend passes the season context but doesn't resolve which episode the torrent maps to. This caused the monitor to permanently skip seasons that had a single completed episode download without an `episode_id` link.

**Decision**: `buildDownloadMap` now parses the download title with `fileparse.ParseTorrentSeasonEpisode` before classifying a download as a season pack. Only downloads whose title has a season number but NO episode number (e.g., `Show.S04.1080p...`) are treated as blocking all episodes in that season. Single-episode downloads with missing `episode_id` (e.g., `Show.S04E01.1080p...`) are no longer misclassified as season packs.

**Rationale**: The title-based check uses the same parsing logic already used elsewhere in the monitor (line 290) to decide between season pack and episode download creation. This makes the detection consistent across create and read paths. The performance cost of parsing titles in `buildDownloadMap` is negligible — downloads per media item are typically single-digit.

---

## ADR-106: Auto-resolve episode_id on download creation
**Date**: 2026-04-28
**Status**: Accepted

**Context**: Downloads created via the UI (IndexerSearchModal) pass `season_number` but not `episode_id` for single-episode torrents because the frontend doesn't resolve which episode the torrent maps to. This caused ADR-105's bug (season pack misclassification) and also incorrect episode download status display in the UI (a single-episode download without `episode_id` cascades status to all episodes in the season via ADR-037's resolution order).

**Decision**: `download.Service.Create` now calls `resolveEpisodeID` before persisting. The method:
1. Skips if `episode_id` is already set, or `media_item_id`/`title` are empty
2. Parses the title with `fileparse.ParseTorrentSeasonEpisode`
3. If both season and episode are detected (i.e., NOT a season pack), looks up the episode via new `Store.GetEpisodeByNumber(mediaItemID, season, episode)`
4. If found, sets `episode_id` on the download record

Added `GetEpisodeByNumber` to the `Store` interface — a single-row lookup by the `(media_item_id, season_number, episode_number)` unique index.

**Rationale**: Prevention over correction. Fixing data at the creation point ensures all downstream consumers (monitor `buildDownloadMap`, episode status computation, UI display) work correctly without needing defensive title-parsing workarounds. The `buildDownloadMap` fix from ADR-105 remains as a safety net for any pre-existing records. The resolution is best-effort (silently skipped on parse failure or missing episode) — it never blocks download creation.

---

## ADR-107: Database export endpoint as manual handler
**Date**: 2026-04-29
**Status**: Accepted

**Context**: Users need a way to download the SQLite database file for backup and debugging (e.g., letting an AI assistant inspect the live DB structure). The endpoint serves a binary file, not JSON.

**Decision**: Add `GET /api/v1/settings/database/export` as a manual HTTP handler (not in OpenAPI spec) — same pattern as the poster and SSE endpoints. The handler opens the DB file by path, serves it via `http.ServeContent` with `Content-Disposition: attachment` and a date-stamped filename (`media-gate-YYYY-MM-DD.db`). The `dbPath` is passed to the `Handlers` struct at construction time from `cfg.DB.Path`. Frontend uses the shared `authFetch` wrapper (Bearer token + auto-refresh) to trigger the download.

**Rationale**: Binary file responses don't fit the strict server interface (which expects typed JSON responses). The manual handler pattern is already established for poster serving. No OpenAPI codegen needed — keeps the change minimal. Standard auth is sufficient since the app is single-user; the DB file contains no secrets that aren't already accessible to the authenticated user. Serving the live file (vs. `VACUUM INTO`) is acceptable for debugging — SQLite WAL mode ensures concurrent read safety.

---

## ADR-108: Plex library refresh integration
**Date**: 2026-05-02
**Status**: Accepted

**Update (2026-10-23)**: ADR-154 supersedes the package locations, single-server UI, and refresh-enable policy below. Current automatic refresh uses saved mappings only; auto-matches are UI suggestions, not an event-time fallback. Existing retry delays are 2s, 4s, and 8s.

**Context**: After Media Gate imports a download into a library, users must manually trigger a Plex library scan to see the new content. This adds friction and delays availability. Media Gate already knows which library a file was imported into and can map libraries to Plex sections.

**Decision**: Added a Plex integration layer with three components:

1. **Plex client** (`integration/plex/client.go`) — HTTP client for Plex Media Server. Authenticates via `X-Plex-Token` header. Exposes `GetSections()` (parses XML `/library/sections`) and `RefreshSection(id)` (triggers `GET /library/sections/{id}/refresh`). Uses the shared instrumented `*http.Client` for OTel tracing.

2. **Lazy-cached provider** (`integration/plex/provider.go`) — Same singleton pattern as `qbittorrent.Provider`. Caches `*Client` instance, invalidated on `plex_url` or `plex_token` settings change. `GetClient()` returns cached or creates new. Provider also exposes `TestConnection()` that creates a fresh client from provided (potentially unsaved) credentials.

3. **Auto-matcher** (`integration/plex/matcher.go`) — Scores each Plex section against a Media Gate library by: type match (movie↔movie, show↔show: +10 required minimum), basename match (+5), full path match (+20). `FindSection(library, sections)` returns the highest-scoring section above threshold, or nil. Used for default mappings; users can override via the API.

4. **Refresh service** (`plexrefresh/service.go`) — Subscribes to `eventbus.ImportCompleted`. On event: resolves the library's mapped Plex section (explicit mapping from settings, or auto-match fallback), then calls `RefreshSection`. Retries 3x with exponential backoff (1s, 2s, 4s) on transient failures. Never blocks the import flow — runs in a goroutine spawned from the event handler.

5. **Library↔Section mappings** stored as settings with key pattern `plex:mapping:{libraryID}` → value is the Plex section ID string. No new DB model needed — consistent with the `indexer:{id}:{field}` pattern. Mappings are CRUD-accessible via `GET/PUT /plex/mappings`.

6. **Frontend** — Libraries page split into two tabs (Libraries / Media Server). The Media Server tab shows Plex connection settings, test button, and a per-library dropdown to select/override the Plex section mapping. A "Refresh" button per library allows manual section scan trigger.

**Rationale**: The provider pattern (lazy-cached, settings-invalidated) is proven by `qbittorrent.Provider` and avoids creating new client instances on every refresh. Settings-based mapping (vs. a new DB model) avoids migrations and is consistent with how indexer credentials are stored. Auto-matching reduces setup friction — most users have 1:1 library↔section correspondence. The retry-with-backoff approach handles transient Plex unavailability without blocking imports. Section-level refresh (not path-level) is sufficient for v1 since Plex performs incremental scans anyway. The architecture is designed for future Jellyfin/Emby support — the "Media Server" tab and provider interface are generic.

---

## ADR-109: Background Workers Panel with SSE-driven status
**Date**: 2026-05-02
**Status**: Accepted

**Context**: The top-bar "Jobs" popup showed a generic job queue (sync/match operations). Background cyclic workers (monitor, metadata-refresh, indexer-def-refresh, update-check) ran silently with no visibility into their state — users couldn't see when they last ran, when they'd run next, or manually trigger them.

**Decision**: Replace the Jobs popup with a "Background Workers" panel exposing cyclic worker status and manual triggers:

1. **`worker.Loop` status tracking** — Added `lastRunAt`, `nextRunAt`, `running` (mutex-protected), `Status() WorkerStatus` method, `RunNow()` channel trigger (non-blocking send to a buffered chan(1)), and `OnStateChange` callback fired on start/finish. The existing `process()` method wraps the user func with state transitions.

2. **`worker.Registry`** — Central registry holding named workers. `Register(name, *Loop)` injects the `OnStateChange` callback. `All()` returns all worker statuses. `RunByName(name)` triggers `RunNow()`. `MakePublisher(eventbus.EventPublisher)` returns an `OnStateChange`-compatible func that publishes `WorkerStarted`/`WorkerFinished` events — this is set as the callback during registration, bridging the worker package to the eventbus without a direct import.

3. **SSE events** — `worker.started` and `worker.finished` events carry `WorkerPayload{Name, LastRunAt, NextRunAt}`. The frontend subscribes to these events and auto-refetches the worker list for live reactivity. No optimistic updates — SSE is the single source of truth.

4. **API** — `GET /workers` lists all registered workers with their status. `POST /workers/{name}/run` triggers `RunNow()` and returns 202 Accepted (the actual execution is async). Both endpoints are in the OpenAPI spec with a `Worker` schema.

5. **Frontend** — `useWorkers.ts` composable handles fetching + SSE subscription. `TopBarA.vue` renders a cycle-arrows icon with "Workers" label, a table-style dropdown (teleported to `<body>` for z-index), running-state dot with CSS glow animation, and "Run Now" / "Running…" disabled button state.

Only 4 workers are exposed — the download and importer workers run every 5-10s and manual trigger doesn't add value.

**Rationale**: SSE-driven reactivity avoids polling and provides instant UI updates. The `EventPublisher` func type (not a direct eventbus import) prevents circular dependencies between the `worker` and `eventbus` packages. The registry pattern centralizes worker management and makes it trivial to add new workers in the future. `RunNow()` uses a buffered channel so triggers are non-blocking and coalesce (multiple rapid clicks don't queue multiple runs).

**Verification update (2026-10-21)**: [Worker-loop characterization tests](../backend/internal/worker/loop_test.go) cover non-blocking/coalescing manual triggers, serialized process invocations, and running/completion status plus start/finish callback payloads while multiple goroutines read status. These are loop-level checks, not new registry, API, SSE-delivery, or browser coverage; existing behavior is unchanged.

---

## ADR-110: Monitor query fallback for non-IMDB indexers
**Date**: 2026-05-02
**Status**: Accepted

**Context**: The monitor worker searched indexers using `params.ImdbID` but left `params.Query` empty for movie searches. Indexers without IMDB support (e.g., Milkie) use `{{ .Keywords }}` in their Cardigann templates — with an empty query, this produced an empty search URL, causing either zero results or wrong results (indexer returns "latest" when no query is provided).

**Decision**: Always set `params.Query = item.Title` alongside `params.ImdbID` in the monitor's `searchIndexers` method (for both movies and series). Indexers with IMDB support use conditional templates like `{{ if .Query.IMDBID }}imdbid={{ .Query.IMDBID }}{{ else }}{{ .Keywords }}{{ end }}` — they ignore the Keywords field when IMDB is available. Indexers without IMDB support fall through to `{{ .Keywords }}` which now contains the title.

**Rationale**: This is a safe change because IMDB-supporting indexers explicitly check `{{ if .Query.IMDBID }}` in their definition templates and ignore Keywords when IMDB is present. The title fallback ensures non-IMDB indexers always receive a meaningful search query. Verified with nCore (IMDB-conditional), Milkie (Keywords-only), and BitHU (IMDB-conditional) definitions.

---

## ADR-111: slog export to OpenTelemetry via otelslog bridge
**Date**: 2026-05-03
**Status**: Accepted

**Context**: OpenTelemetry tracing was already in place (ADR in Phase 5.4), but application logs were only written to stdout. For centralized observability (e.g. SigNoz, Grafana), operators needed log ingestion alongside traces — ideally from the same OTLP endpoint with no additional log shippers.

**Decision**: Export `slog` records to an OTLP backend using the `otelslog` bridge, with the following architecture:

1. **`logging` package** — Refactored `Setup()` to store current format/level and `rebuild()` the global slog handler. New `SetOTelHandler(h, level)` installs a secondary handler via a `teeHandler` that fans every log record to both the primary (stdout) handler and the OTel handler. A `levelFilterHandler` wraps the OTel handler with an independent minimum severity — OTel log level is decoupled from stdout log level (e.g., stdout at debug, OTel at warn).

2. **`telemetry.Manager`** — Extended to manage both `TracerProvider` and `LoggerProvider`. `Reconfigure()` accepts a `logLevel` parameter, creates an `otlploghttp` exporter (with explicit `/v1/logs` URL path), builds a `sdklog.LoggerProvider`, and wires it into the logging package via `SetOTelHandler`. On disable/error, both providers are cleanly shut down and the OTel handler is removed. A hardcoded `mediagate_ingestion_type=mediagate-log` attribute is added to every exported record for backend filtering.

3. **Settings** — New `otel_log_level` key (enum: debug/info/warn/error, default: info). `Reconfigure()` is called on any OTel setting change (enabled, endpoint, service, log level). Frontend Settings UI has a "Log Level" dropdown in the Observability section.

4. **`teeHandler`** — Implements `slog.Handler` by delegating `Enabled()` to the primary (OTel handler uses its own level filter), `Handle()` to both, and `WithAttrs()`/`WithGroup()` to both. This ensures all slog calls (including `slog.With()` loggers) propagate to both destinations.

**Rationale**: The `otelslog` bridge is the official OpenTelemetry Go contrib package for slog integration — no custom log-to-span conversion needed. The tee pattern preserves stdout logging unchanged while adding OTLP export. Independent level control lets operators keep verbose stdout debugging while sending only warnings to the OTLP backend. The `levelFilterHandler` wrapper avoids modifying the `otelslog` handler's level logic. Using `otlploghttp` (not gRPC) is consistent with the existing trace exporter and simplifies deployment (single HTTP endpoint).

---

## ADR-112: Smart profile matching with language filtering and priority ranking
**Date**: 2026-05-06
**Status**: Accepted

**Context**: Media profiles only matched resolution and source type, with no language filtering. Profile matching logic was duplicated between the frontend (`utils/torrent.ts`) and backend (`indexer/filter.go`), leading to divergence risk. There was no priority ranking — all matching results were treated equally regardless of whether the user preferred 1080p over 720p.

**Decision**: Comprehensive profile matching overhaul with three key changes:

1. **Language parser** (`fileparse/language.go`): Tokenizes release titles to extract languages from ~50 aliases (including multi-word names like "Brazilian Portuguese" and special tokens like "multi"/"dual"). Each alias maps to a normalized canonical name. The `multi` token satisfies any language requirement in both AND and OR modes.

2. **Language mode on profiles**: `LanguageMode` field ("and"/"or", default "or") on `MediaProfile` model:
   - **OR mode**: Result matches if ANY profile language is found in the title. Priority scoring based on selection order (first = highest priority).
   - **AND mode**: Result matches only if ALL profile languages are found in the title. Selection order doesn't affect filtering (all must be present).

3. **Priority-based ranking**: `RankResults()` applies multi-dimensional stable sort: resolution score (from profile order) > language score (from profile order, OR mode only) > source score (from profile order). `PriorityScore()` computes per-dimension scores from the user's selection order (first selected = highest score).

4. **Backend-only matching**: `SearchIndexers` handler accepts optional `profileId` query param, loads the profile, calls `MatchesMediaProfile()` on each result, and annotates with a `profileMatch` boolean in the API response. Frontend reads this field directly — all duplicated matching logic (`matchesProfile`, `parseTorrentQuality`, `LANGUAGE_ALIASES`) removed from `utils/torrent.ts`.

5. **Migration v6**: Backfills `language_mode='or'` on all existing profiles to preserve current behavior (no language filtering was equivalent to OR-with-empty-list).

**Rationale**: Single source of truth eliminates frontend/backend divergence — the profile matching contract lives entirely in the backend. Language filtering fills a critical gap (users with multi-language libraries had no way to prefer their language). OR mode with priority ordering is the intuitive default (prefer English, accept French as fallback). AND mode covers the common request for "dual audio" releases requiring multiple languages. The `multi` token special-case handles a ubiquitous release naming convention.

---

## ADR-113: Biome noUnusedImports disabled for Vue SFCs
**Date**: 2026-05-06
**Status**: Accepted

**Context**: The Biome linter's `noUnusedImports` rule removed 45 component imports across 22 `.vue` files during initial Biome adoption. Biome analyzes only the `<script setup>` block and cannot see template references — imports used exclusively in `<template>` (components like `ErrorBanner`, `BaseModal`, `DownloadList`, etc.) appear "unused" to the linter. Without an auto-import plugin (`unplugin-vue-components` is not configured), these components silently fail to render at runtime — no build error, no console warning in production.

**Decision**: Disable `noUnusedImports` for `.vue` files via Biome's `overrides` section. The rule remains active for `.ts` files where it works correctly.

```json
"overrides": [{
  "includes": ["**/*.vue"],
  "linter": { "rules": { "correctness": {
    "noUnusedVariables": "off",
    "noUnusedImports": "off"
  }}}
}]
```

**Rationale**: Biome has no Vue template analysis capability — it cannot determine whether an import is used in a template. The alternative (adding `unplugin-vue-components` for auto-import) adds build complexity and magic behavior. Explicit imports with the rule disabled is safer: imports are visible in code, TypeScript catches typos at build time via `vue-tsc`, and there's no silent rendering failure. The `noUnusedVariables` rule was already disabled for `.vue` files for the same reason.

---

## ADR-114: Lucide Vue icon library adoption
**Date**: 2026-05-07
**Status**: Accepted

**Context**: The frontend used a mix of inline SVGs (copy-pasted from various sources), Unicode characters (`▶`, `←`, `✕`), and HTML entities (`&times;`, `&#9654;`) for icons. This caused inconsistency in sizing, color inheritance, stroke width, and visual weight. Icons didn't respond to parent text color changes (e.g., active/inactive states in the sidebar). The ad-hoc approach made it hard to find and replace icons or maintain visual consistency as the UI grew.

**Decision**: Adopt [Lucide](https://lucide.dev) as the standard icon library via `lucide-vue-next`. Replace all inline SVGs, Unicode characters, and HTML entities with Lucide Vue components across the entire frontend.

1. **Library choice**: Lucide — ISC-licensed, tree-shakeable (only imported icons are bundled), 1500+ icons, consistent 24x24 viewBox with 2px stroke, inherits `currentColor` by default.
2. **Usage pattern**: Import named components (`import { Search, Download, Eye } from 'lucide-vue-next'`), render with Tailwind size classes (`class="w-4 h-4"`). No wrapper component — direct usage keeps it simple and type-safe.
3. **Color inheritance**: All Lucide icons use `stroke="currentColor"` by default. Parent elements control color via Tailwind text utilities (`text-gray-400`, `text-violet-400`). Active/inactive states work automatically.
4. **Sizing**: Standardized on `w-3 h-3` (inline text), `w-4 h-4` (buttons, badges), `w-5 h-5` (topbar actions, sidebar items). No `size` prop — Tailwind classes are more consistent with the rest of the codebase.
5. **Dynamic icons**: Sidebar library-type icons use `<component :is="mediaTypeIcons[lib.mediaType]">` with a `Record<string, Component>` map (`{ movie: Clapperboard, series: Tv }`).
6. **Biome compatibility**: Lucide component imports are only used in `<template>`, so they appear "unused" to Biome's `noUnusedImports` rule. The rule is already disabled for `.vue` files (ADR-113), so no additional configuration needed.

**Rationale**: A dedicated icon library eliminates visual inconsistency, reduces bundle size (tree-shaking vs. full inline SVGs), provides a searchable catalog for developers, and ensures icons scale and colorize uniformly. Lucide was chosen over alternatives (Heroicons, Phosphor, Material) for its ISC license compatibility, active maintenance, comprehensive icon set, and first-class Vue 3 support. The `currentColor` default is critical — it means icons automatically adapt to dark theme, hover states, and active/inactive transitions without per-icon color props.

---

## ADR-115: Backend performance optimization batch (v0.32.3)
**Date**: 2026-05-07
**Status**: Accepted

**Context**: Profiling identified several hot paths in the Go backend that performed redundant allocations, repeated parsing, or used inefficient data structures. Most of these occur during indexer searches (high-frequency, user-facing latency) and library sync (background, memory-heavy). None required logic changes — all are mechanical refactors that preserve identical outputs.

**Decision**: Apply a batch of 10 targeted optimizations:

1. **RankResults O(N) pre-computation** (`indexer/filter.go`): Pre-compute sort scores once and stable-sort by score, replacing the O(N log N) comparator that re-parsed on every comparison.

2. **Compile-once regex** (`cardigann/filters.go`): Hoist `fuzzytimeRe` from function-local `regexp.MustCompile` to a package-level `var`, eliminating per-call compilation.

3. **ProfileCriteria struct** (`indexer/filter.go`, `api/v1/handlers_indexer.go`): `ParseProfileCriteria()` pre-computes resolution/source/language sets once from the profile JSON. `MatchesCriteria()` does O(1) set lookups per result instead of unmarshalling JSON per result.

4. **Lowercase tag pre-computation** (`fileparse/match.go`, `indexer/filter.go`): `LowercaseTags()` lowercases exclude tags once at filter setup. `ContainsExcludedTagLower()` compares pre-lowered values, avoiding per-result `strings.ToLower` on the exclude list.

5. **Slice pre-allocation** (`indexer/service.go`, `indexer/filter.go`, `cardigann/engine.go`, `sync/service.go`): `make([]T, 0, len(source))` on all known-size result slices to avoid repeated grow-and-copy.

6. **sync.Pool for template buffers** (`cardigann/template.go`): `RenderTemplate` (called thousands of times per search across Cardigann indexers) now reuses `bytes.Buffer` from a pool instead of allocating fresh each call.

7. **Map type + index-based loops** (`sync/service.go`, `matching/service.go`): `existingPaths` changed from `map[string]bool` to `map[string]struct{}` (saves 1 byte/entry at scale). Range loops replaced with index-based `&items[i]` to avoid copying large structs.

8. **sync.Pool for Levenshtein buffers** (`matching/confidence.go`): The two `[]int` rows allocated per `levenshtein()` call (called O(N×M) during matching) are now pooled. Pool stores `*[]int` so grown slices return to the pool.

9. **Settings Unsubscribe** (`settings/service.go`): New `Unsubscribe(ch)` method removes a subscriber channel and closes it. Prevents goroutine leaks when workers stop.

10. **Blocking worker Stop** (`worker/loop.go`): `Stop()` now waits for the current `Process()` call to finish via a `doneCh` channel. Prevents use-after-close races during shutdown. `SettingsSubscriber` interface extended with `Unsubscribe()`.

**Rationale**: Each optimization targets a verified hot path with a mechanical, logic-preserving transformation. The batch approach (one commit per change) provides clean bisectability if regressions appear. sync.Pool usage is limited to provably short-lived, high-frequency allocations (template rendering, Levenshtein distance) where the pool overhead is justified. The blocking Stop + Unsubscribe pair close a real shutdown race rather than being speculative — workers that outlive their settings channel would panic on send.

**Verification update (2026-10-21)**: [Worker-loop characterization tests](../backend/internal/worker/loop_test.go) hold an in-flight process and then subscription cleanup behind separate channel gates, verifying that `Stop()` returns only after both finish. They also stop during startup delay without invoking the process, and verify interval defaults/configuration, matching-key updates, unrelated-key isolation, and the updated ticker. Tests use the existing Go toolchain's standard-library `testing/synctest` for quiescence and virtual time, without new dependencies or production hooks. Run `go test -count=1 ./internal/worker` and `go test -race -count=1 ./internal/worker` in `backend/`.

Coverage is limited to the supported single-Start/single-Stop lifecycle. It makes no new guarantees about repeated lifecycle calls, stopping before start, pending-trigger selection during shutdown, or competing timer/select order. `jobqueue.Queue` shutdown, rejection/backpressure, snapshots, and application shutdown composition are outside this worker-loop test batch; see ADR-152 for the later queue policy and its separate verification.

The blocking-stop test's failure cleanup launches `Stop()` only once asynchronously, then waits on its completion channel with a five-second virtual-time deadline. This avoids re-entering a blocking `sync.OnceFunc` if shutdown fails. Isolated source overlays removing completion signaling, removing shutdown signaling, or returning from `Stop()` early each failed promptly without reaching a three-second global test timeout; repository production files were unchanged.

Focused tests, five separate focused race runs on the final test implementation (including `GOMAXPROCS=1/2/8` and shuffled test order), the full uncached backend suite (1,310 tests across 46 packages), and backend lint passed locally. The full backend suite and root `scripts/lint-all.sh` were rerun before publication; both backend and frontend lint passed. Every test invocation used `-count=1`. Production code is unchanged. Local verification did not repeat build, harness, frontend-test, or browser checks for this tests/documentation-only batch; hosted CI runs separately on publication.

---

## ADR-116: Download deduplication — multi-layer guard (v0.32.9)
**Date**: 2026-05-09
**Status**: Accepted

**Context**: Production data for media item 156 ("Éttermek csatája") showed duplicate download records — identical `download_url` + `media_item_id` pairs in active states. Root cause: (1) no uniqueness check existed at download creation time, (2) `buildDownloadMap` in the monitor ignored downloads with NULL `episode_id` that weren't detected as season packs, allowing re-downloads of the same episode, and (3) the frontend `IndexerSearchModal` tracked "already downloading" state by array index, which was unstable across re-searches.

**Decision**: Three-layer deduplication:

1. **Store layer** (`store.HasActiveDownloadByURL`): New method checks whether an active download (pending/downloading/importing/seeding) already exists for a given `(mediaItemID, downloadURL)` pair. A shared `store.ActiveDownloadStatuses` slice is the single source of truth for what constitutes "active", used by both the store query and the monitor's `buildDownloadMap`.

2. **Service layer** (two call sites):
   - `download.Service.Create()` calls `HasActiveDownloadByURL` before inserting; returns `store.ErrDuplicate` if a match exists.
   - `monitor.createAutoDownload()` performs the same check before calling `Create()`, providing defense-in-depth for the automated path.

3. **Frontend layer** (`IndexerSearchModal.vue`): Changed `downloadingUrls`/`downloadedUrls` from `Set<number>` (array index) to `Set<string>` (download URL). Added null-guard (`if (!url) return`) and `v-if="item.result.downloadUrl"` in both desktop and mobile templates.

4. **Monitor `buildDownloadMap`** fix: Downloads with NULL `episode_id` that are NOT season packs (determined by title parsing) now generate a download key using `(seasonNumber, episodeNumber)` extracted from the title. This prevents the monitor from ignoring single-episode downloads that were created without an `episode_id`, which was the root cause of re-downloads.

**Rationale**: The `(mediaItemID, downloadURL)` pair is the natural dedup key — confirmed by prod data showing all duplicates shared the same URL. A DB-level unique constraint was considered but rejected: legitimate re-downloads of the same URL after a previous failure/cancellation must remain possible. The check-then-insert approach (no constraint) allows this while blocking duplicates within the active lifecycle. The shared `ActiveDownloadStatuses` constant eliminates the risk of the store and monitor drifting on what "active" means. The frontend fix is independent — it prevents UI-level double-clicks from queueing duplicates even if the backend guard didn't exist.

---

## ADR-117: Admin role system with centralized middleware (v0.33.0)
**Date**: 2026-05-12
**Status**: Accepted

**Update (2026-10-23)**: ADR-154's review correction distinguishes read-only selection data from management: authenticated users can list quality profiles and enabled indexer IDs/names, while full indexer configuration, profile mutations, and global settings remain admin-only. The media-detail global subtitle toggle is also admin-only.

**Context**: MediaGate had no authorization beyond authentication — any logged-in user could access all settings, manage libraries, delete other users, export the database, etc. For multi-user households, admin operations (settings, library management, indexer configuration, user management) should be restricted to the instance owner while normal users only consume content (browse, search, download, watch).

**Decision**: Implemented a role-based admin system with three layers of enforcement:

1. **Data model**: `IsAdmin bool` field on `store.User` (GORM `not null;default:false`). Migration V7 promotes the first-created user (MIN id) to admin. `Setup` and `Bootstrap` handlers explicitly set `IsAdmin=true` on first user creation.

2. **Backend enforcement** (centralized):
   - `AdminMiddleware` — a `StrictMiddlewareFunc` that intercepts requests based on operationID. A `adminOnlyOps` map (~40 operations) defines which endpoints require admin privileges. Non-admin requests receive HTTP 403 with JSON error body. This runs before the handler, so no handler code needs admin checks.
   - `DatabaseExportHandler` — manual handler (not in OpenAPI) retains inline `IsUserAdmin` check since it bypasses the strict handler chain.
   - `DeleteUser` — self-delete prevention returns 403 (new `DeleteUser403JSONResponse` from updated OpenAPI spec).

3. **Frontend enforcement** (defense-in-depth UX):
   - `useAuth` composable exports `isAdmin` computed property from `currentUser.isAdmin`.
   - Router: admin-only routes (`libraries`, `indexers`, `media-profiles`, `settings`, `users`) have `meta: { admin: true }`. `beforeEach` guard redirects non-admins to home.
   - Sidebar: `staticBottom` items tagged with `admin: true`, filtered via `visibleBottom` computed.
   - UsersView: Add User button and Delete actions hidden for non-admins.
   - SettingsGeneral: DB export section hidden for non-admins.

4. **XSS mitigation**: `sanitizeHtml()` utility (`frontend/src/utils/sanitize.ts`) — DOMParser-based allowlist sanitizer strips all HTML except `a`, `b`, `i`, `em`, `strong`, `br`, `p`, `span`, `code` tags. Applied to indexer definition `setting.default` values rendered via `v-html`.

**Rationale**: Centralized operationID-based middleware eliminates the need to modify ~40 handlers individually and ensures new endpoints are non-admin by default (secure by default). The `StrictMiddlewareFunc` signature provides access to operationID without reflection or path matching. Frontend guards are UX-only — the backend is the security boundary. The `IsAdmin` bool (not role strings/enum) is appropriate for a homelab app with a simple owner/user distinction. Migration V7 uses `MIN(id)` (not hardcoded ID=1) to handle edge cases where user IDs start at a different value.

---

## ADR-118: Four-tier download status resolution and orphan download cleanup
**Date**: 2026-05-12
**Status**: Accepted

**Context**: `AssembleEpisodes` resolved download status at three tiers: episode-level (by `EpisodeID`), season-level (by `SeasonNumber` when `EpisodeID` is NULL), and item-level. Downloads created via season search for single episodes that didn't yet exist in the DB (e.g., metadata provider didn't list the episode yet) had `EpisodeID = NULL` and `SeasonNumber` set. The season-level tier treated these as season packs, causing their "seeding" status to propagate to every episode in the season — including future episodes that had nothing to do with the download. Observed in production: media item 156 ("Ettermek csataja") showed "seeding" for episodes 13-16 (which hadn't even aired yet) because earlier single-episode downloads (E07-E11) lacked `EpisodeID`.

**Decision**: Two changes:

1. **Four-tier status resolution** (`sync/episodes.go`): Extracted `resolveDownloadStatuses()` as a pure function with four tiers. For downloads with `EpisodeID = NULL` and `SeasonNumber` set, the function parses the download title via `fileparse.ParseTorrentSeasonEpisode`. If the title contains a single episode number (and no episode range), the status is scoped to that specific episode via an `episodeKeyStatus` map (keyed by `"S{n}E{n}"`). Only true season packs (season-only title or episode ranges) go to the season tier. Resolution order: `episodeID > episodeKey > season > item`.

2. **Orphan download resolution on metadata refresh** (`metarefresh/service.go`): After a metadata refresh detects changes (new episodes), `resolveOrphanDownloads()` iterates active downloads with `EpisodeID = NULL`, parses their titles, and fills in `EpisodeID` by looking up the now-existing episode via `store.GetEpisodeByNumber`. This converts orphan downloads from the episode-key tier to the episode-id tier, the same logic as `download.Service.resolveEpisodeID` but running retroactively.

**Rationale**: The four-tier approach is backward-compatible: true season packs and episode ranges still apply to the whole season. The title parsing fallback is best-effort — unparseable titles fall to the season tier (same as before). The orphan resolution on metadata refresh is the natural trigger: it runs when new episodes appear, which is exactly when previously-unknown episodes can be matched to existing downloads. The `resolveDownloadStatuses` function is pure (no store dependency) with full test coverage (11 cases), including the exact production scenario that triggered this fix.

---

## ADR-119: Episode backfill for all seasons during metadata refresh
**Date**: 2026-05-15
**Status**: Accepted (supersedes previous last-season-only approach)

**Context**: `RefreshSeriesMetadata` originally only fetched episodes for brand-new seasons (when the season count increased). A first fix added backfill for the last known season only, but production revealed this was insufficient: a TVDB-sourced series ("Éttermek csatája", TVDB 476493) had 21 episodes on season 1 while the DB only had 16 — because `meta.Seasons=3` (inflated by TVDB counting bug) meant only season 3 was backfilled, never season 1.

**Decision**: Three changes:

1. **All-season backfill** (`matching/service.go`): When `seasonsChanged == false`, iterate ALL seasons (`1..oldSeasons`) and call `backfillSeasonEpisodes()` for each. When new seasons ARE detected, also backfill the previous last season before fetching brand-new ones.

2. **Proper not-found error handling** (`store/sqlite/episode.go`): `GetEpisodeByNumber` wraps GORM's `ErrRecordNotFound` into `store.ErrNotFound`, consistent with all other store getters.

3. **Stale season count correction**: When the provider reports fewer seasons than stored (e.g. after TVDB counting fix), `meta.Seasons` is corrected downward.

**Rationale**: The API cost of checking all seasons is acceptable (~50-80 calls per 6h cycle for ~16 monitored items × ~3-5 seasons). Only checking the last season misses episodes added to earlier seasons. Ended/canceled series are still skipped at the `metarefresh` level, limiting the scope to actively-tracked shows.

---

## ADR-120: TVDB season counting uses max(Number) instead of len(Seasons)
**Date**: 2026-05-15
**Status**: Accepted

**Context**: TVDB's `/series/{id}/extended` endpoint returns a `seasons` array that includes season 0 (specials) and potentially duplicate entries from alternative orderings (absolute, DVD). Using `len(details.Seasons)` inflated the season count — e.g. a show with seasons [0, 1] would get `meta.Seasons=2`, causing the backfill to target season 2 (non-existent) instead of season 1 (the actual last season). The initial match loop (`fetchAndStoreEpisodes`) would also try to fetch a phantom season.

**Decision**: Added `SeriesDetails.MaxSeasonNumber()` method that returns the highest `Number` field from the seasons list. Applied in both `fetchTVDBDetails` (initial match) and `RefreshSeriesMetadata` (periodic refresh). TMDB is unaffected — its `NumberOfSeasons` already excludes specials.

**Rationale**: `max(Number)` correctly handles: specials (season 0 doesn't inflate), duplicate ordering types (same number = no inflation), and unordered entries. Edge case: if TVDB returns absolute-order seasons with very high numbers, this could over-count — but in practice TVDB doesn't include those in the standard seasons array. A future improvement could filter by season type if needed.

---

## ADR-121: English fallback for untagged language releases
**Date**: 2026-05-18
**Status**: Accepted

**Context**: When a user's profile included `eng` (with or without other languages, e.g. `["hun","eng"]`) and an indexer returned a release whose title contained no detectable language token (`Movie.2024.1080p.BluRay.x264-RARBG`), the release was dropped by `FilterByProfile`. In practice, many indexers and release groups omit the language tag for English-only releases — English is the implicit default in scene/p2p naming conventions. This caused a frustrating discrepancy: searching with HUN+ENG yielded fewer English results than searching with ENG alone (which would still drop untagged releases too, since the filter required *some* recognized language token).

**Decision**: When `ParseLanguages` returns an empty list AND `"eng"` is in the profile's language list, virtually treat the release as English. Implemented as a single guarded line in both `fileparse/MatchesLanguages` and `fileparse/LanguageScore`:

```go
if len(detected) == 0 && contains(profileLanguages, "eng") {
    detected["eng"] = true
}
```

The fallback applies in BOTH "or" and "and" modes:
- Profile `["eng"]` + AND + untagged → passes (eng is now in detected; AND is satisfied).
- Profile `["hun","eng"]` + AND + untagged → still fails (hun is missing; AND not satisfied).
- Profile `["hun","eng"]` + OR + untagged → passes, scored at eng's position (2nd).
- Profile `["hun"]` + OR + untagged → fails (no eng in profile, no fallback triggers).
- Profile `["hun","eng"]` + OR + `[ger]` → fails (detected is non-empty, fallback skipped).

Centralized in `fileparse/match.go` so all three call sites (`indexer.FilterByProfile`, `indexer.MatchesCriteria`, `indexer.RankResults`) and all consumers (`SearchIndexers` handler, `TestMediaProfileSearch` handler, `monitor.Service.filterByProfile`) get the new behavior automatically. `multi` token short-circuit still takes precedence — it remains the strongest signal.

**Rationale**: A virtual injection into the `detected` set is the smallest possible diff: zero new API surface, zero new profile fields, zero migration. The behavior naturally falls out of the existing AND/OR logic — no special-case branches in either function. The `len(detected) == 0` guard prevents collateral damage: genuinely-detected non-English releases (e.g. `[ger]`) never silently morph into English. Documented in both function docstrings so the AND-mode application is explicit (the reviewer flagged ambiguity as the chief risk). Side effect: in OR mode with `["eng","hun"]`, untagged releases now out-rank explicitly-tagged HUN releases — intentional, since "untagged ≈ English ≈ first preference" is the whole point of the fallback. Per-profile feature flag was considered but rejected as over-engineered for what is, in practice, a near-universal release convention.

## ADR-122: Plex section refresh on deletions, with per-library debounce
**Date**: 2026-06-26
**Status**: Accepted

**Update (2026-10-23)**: ADR-154 moves this consumer to shared `mediarefresh.Service`, retaining these event/debounce semantics independently for Plex and Jellyfin and adding per-server enable checks.

**Context**: The Plex refresh service (ADR-108) only subscribed to `ImportCompleted`, so adding content kept Plex in sync automatically but **removing** content did not. Deleting a media item, a subtitle, or a download's imported files removed the files from disk (and published `MediaItemDeleted` / `SubtitleDeleted` events that nobody refresh-listened to) while leaving the corresponding Plex section stale until Plex's own scheduled scan eventually ran. This was the exact staleness the refresh service exists to prevent, just on the deletion side. A complication: a single download deletion (`deleteFiles=true`) fans out into a burst of events — `CleanupImportedFiles` publishes one `SubtitleDeleted` per companion subtitle plus the download record — all for the same library; naively refreshing per event would fire several redundant section scans.

**Decision**: Subscribe the `plexrefresh.Service` to the deletion events and coalesce per library:
- New handlers `HandleMediaItemDeleted`, `HandleSubtitleDeleted`, `HandleDownloadDeleted` alongside the existing `HandleImportCompleted`, all wired in `main.go`.
- A new `eventbus.DownloadDeleted` event, published by `media.Service.DeleteDownload` **only when `deleteFiles && dl.LinkedToLibrary`** — i.e. only when imported files actually left disk. Dropping just the DB record leaves the library untouched and publishes nothing. No prior event covered "a download's imported files were removed," so this is genuinely new rather than a reused signal.
- `MediaItemDeleted` resolves the library from the **payload's `LibraryID`** (the item is already gone from the DB by the time the handler fires); the other three resolve it via `GetMediaItem(MediaItemID)`. Library resolution stays centralized in the consumer.
- Per-library debounce (3s window): `scheduleRefresh(libraryID)` keeps a `map[uint]*time.Timer` and resets the timer on each event, so a burst for one library collapses into a single `GetSetting` mapping lookup + single Plex scan when the timer fires. The scan (`refreshWithRetry`, which sleeps with exponential backoff) runs in the timer's own goroutine — never on the serial event-dispatch goroutine, and never while holding the mutex. The debounce window is a settable `debounce` field (defaulting to the `debounceWindow` const) so tests run with a 20ms window.

**Rationale**: Subscribing to the events the deletion paths *already* publish (`MediaItemDeleted`, `SubtitleDeleted`) keeps the producers dumb — they announce "this happened," and the consumer owns the "so refresh Plex" policy. A generic `LibraryContentChanged{LibraryID}` event was considered and rejected: it would force every producer to compute `LibraryID` itself (an extra `GetMediaItem` in `DeleteDownload`/`CleanupImportedFiles`) to duplicate work the consumer already does centrally — more coupling, not less. The debounce lives in the consumer because section-scan coalescing is a Plex concern (Plex scans a whole section); pushing it into the generic eventbus would burden every other subscriber. The publish guard (`deleteFiles && LinkedToLibrary`) expresses a fact about disk state, not refresh policy — publishing on a no-op deletion would be a false event. The timer-replacement uses a timer-pointer identity check inside the callback (`s.timers[libraryID] != t → bail`) to stay race-free when a just-fired stale timer races a newer event — verified with `-race`. `DeleteLibrary` deliberately does **not** trigger a refresh: whether a removed Media Gate library should also blank its Plex section is a separate product decision (the Plex section and its `plex:mapping:{id}` may outlive the library), left out of scope intentionally rather than silently.

## ADR-123: Per-series preferred release as a soft, post-ranking front-float
**Date**: 2026-07-11
**Status**: Accepted

**Context**: Release selection is driven entirely by list *order*: the movie path takes `filtered[0]` (`monitor/service.go`), the series path takes the first matching result in `findBestForEpisode`. Ranking happens in one shared place, `RankResults` (`indexer/filter.go`), weighted resolution > language > source, and is reused by the per-profile test-search API via `FilterByMediaProfile`. There was no notion of "prefer this release" for a specific show — a user who knows a given release group is reliable for a series (e.g. `ETHEL` for *Silo*) had no way to bias the auto-grab toward it. `fileparse` parses resolution/source/season/episode/language but never the release group or release name.

**Decision**: Add a per-item `MediaItem.PreferredRelease` string (comma-separated keywords) and honor it as a **soft, post-ranking front-float**:
- New `indexer.PreferReleases(results, preferred)` stably partitions the already-filtered/ranked slice into title-matches and the rest, returning matches first. Matching is case-insensitive substring against the torrent title (via the existing `fileparse.ContainsExcludedTagLower`); an empty preference and a no-match both return the input order unchanged.
- Wired in `monitor.filterByProfile` **after** `FilterByMediaProfile`/`RankResults`, running even when `resolveProfile` returns nil. Because both consumers pick the head of the list, floating matches to the front directly controls the grab without touching the selection logic.
- The chosen semantics are a **soft preference, not a hard filter** (an explicit product decision): when no release matches the keywords, the normal best-ranked release is still grabbed, so a missing episode never stalls indefinitely waiting for a specific group.
- The empty string **clears** the preference (`handlers_media.go`: `if req.Body.PreferredRelease != nil`), and `convert.go` omits the field when empty.
- Migration **V9** re-adds the `preferred_release` column via `ALTER TABLE ADD COLUMN`, mirroring V3's `monitor_new_seasons`: the V1 FK rebuild recreates `media_items` from a fixed DDL that predates the column, so on fresh installs it drops the column AutoMigrate just created. A shared `columnExists` helper replaces both V3's and V9's inline `PRAGMA table_info` scan.
- Frontend: a pencil button in the detail-view download bar opens `MonitorSettingsModal` (BaseModal-based) to edit `monitored` / `mediaProfileId` / `monitorNewSeasons` / `preferredRelease` in one place. Enabling monitoring on a previously-unmonitored series re-routes through the existing season-selection modal, since a series enabled with no season monitors would download nothing.
- Manual indexer-search annotation: the search modal marks results matching the preferred release exactly the way it marks profile matches. `/indexers/search` gained a `preferredRelease` query param and sets a per-result `releaseMatch` flag alongside `profileMatch`, computed by a new `indexer.MatchesPreferredRelease` helper that reuses the same keyword-parse + `fileparse.ContainsExcludedTagLower` substring match as the auto-grab — so the annotation reflects exactly what the monitor would prefer, with no duplicated matching logic on the frontend. Rendered as a violet tag, visually distinct from the amber profile-match star. This keeps the match logic at the backend altitude (a single source of truth) rather than re-implementing it client-side.
- Edit dialog season-selection step: editing monitoring on a series continues to a second step (mirroring the add flow) that **reuses the existing `SeasonMonitorModal`** rather than embedding a duplicate season/episode picker in `MonitorSettingsModal`. A new `respectCurrentState` prop makes the modal seed its toggles from each season/episode's *current* monitored state (edit) instead of defaulting everything on (enable) — the two flows have opposing needs, so one flag distinguishes them cleanly. The edit dialog decides whether a season step follows (`needsSeasonStep` computed → `next` vs `save` emit) rather than the parent re-deriving it. Profile/preferred-release settings chosen in the dialog are carried through a transient parent ref (`pendingMonitorSettings`) and merged into the season-confirm's **single** PATCH — the season modal stays free of settings it doesn't own. Reuse (not a built-in step) keeps the ~200-line picker in one place; the divergent `AddToLibraryModal` inline copy is the pre-existing altitude debt, not this change. Shared `MediaItemUpdate` (re-exported from the generated schema) and the modal-exported `MonitorSettingsPayload` type keep the parent↔child update contracts from silently drifting.

**Rationale**: The boost is deliberately a **separate step in the item-aware `filterByProfile`**, not a new dimension inside `RankResults`. `RankResults` is per-*profile* infrastructure shared with the test-search API (which resolves a `MediaProfile` with no `MediaItem` in scope); threading a per-*item* keyword through it would be a special case layered on shared infra, and would force test-search to call it with empty keywords. Keeping `PreferredRelease` on `MediaItem` and applying it only where an item exists is the correct altitude — the test-search API's omission is inherent to where the data lives, not an inconsistency. Substring matching was chosen over parsing the release group into `fileparse`: group parsing is brittle (inconsistent naming, encoder suffixes) whereas a substring keyword list is both simpler and more flexible (the user can target anything visible in the title — group, encoder, edition). A front-float rather than a scoring dimension matches the intent: the profile filter already removed unacceptable resolutions/sources, so among the survivors the preferred release should simply win; the pack-vs-episode choice remains the `packPref` setting's job, so the preference applies within each category. `PreferredRelease` was added to `MediaItemUpdate` (PATCH) but intentionally **not** to `AddMediaRequest`: the feature's only entry point is the post-add detail-view modal, so plumbing it through the add-to-library flow was left out of scope rather than added speculatively.

## ADR-124: media_items schema normalization to stop AutoMigrate data loss on restart
**Date**: 2026-07-12
**Status**: Accepted

**Context**: Saved `preferred_release` values (ADR-123) were lost on every service restart — not on save. Root cause, reproduced with a restart test (`TestMediaItemFieldsSurviveRestart`): the pure-Go `glebarez/sqlite` driver's AutoMigrate rebuilds `media_items` on each boot (it fails to recognize the `library_id` inline FK that `migrateV1`'s rebuild added, so it issues a `CreateConstraint` → full table recreate). That recreate copies data via `INSERT ... SELECT` whose column list comes from `parseDDL(existing_ddl)`. `parseDDL`'s `sqliteSeparator` is `` `|"|'|\t `` — it treats **TAB as a quote character**, so the project's hand-written, tab-indented, multi-line DDLs (the `migrateV1` fixed `media_items` DDL) parse wrong: the column list drops every other column. The omitted columns (`monitor_new_seasons`, `preferred_release`) reset to their DEFAULT on every restart. `monitor_new_seasons` survived only because its default (`true`) usually matched the stored value; `preferred_release`'s default (`''`) made the loss visible. This had been latent since `migrateV3`.

**Decision**: Add `normalizeMediaItemsSchema`, called in `New()` **before** AutoMigrate (in the pre-migration fixup block, not the versioned migrations — those run *after* AutoMigrate, too late). It rebuilds `media_items` once, via the project's data-preserving `rebuildTable` (explicit column list, not `parseDDL`), into a **single-line, TAB-free** canonical DDL. glebarez's `parseDDL` reads that correctly, so any later AutoMigrate rebuild preserves all columns. Idempotent: gated on `monitor_new_seasons` still being declared `BOOLEAN` (the `migrateV3` ALTER type); after normalization it is `numeric`, so subsequent boots no-op. Also added a `gorm:"not null;default:''"` tag on `MediaItem.PreferredRelease` to match the V9 column.

**Rationale**: `DisableForeignKeyConstraintWhenMigrating: true` was considered and **rejected**: it stops the `library_id` FK recreate that triggers the rebuild, but it disables FK creation for **every** table during migration — silently breaking the `episode_monitors` (V4) and `subtitles` (V5) cascade deletes, whose FKs are created *only* by AutoMigrate (their migrations are no-op placeholders) and are not covered by any test. Normalization alone fixes the data loss without that blast radius; the per-boot AutoMigrate rebuild remains (a pre-existing, data-safe-once-canonical behavior) rather than being suppressed with a flag that regresses unrelated tables. The broader lesson, now enforced in CLAUDE.md: **hand-written SQLite DDL in this glebarez-backed project must be single-line and TAB-free**, or AutoMigrate's rebuild will silently drop columns. Existing installs lose the already-lost value once more on upgrade (it was being lost every restart anyway) and must re-enter it once; from then on it persists.

## ADR-125: Replace GORM AutoMigrate with golang-migrate (supersedes ADR-124)
**Date**: 2026-07-12
**Status**: Accepted (supersedes ADR-124)

**Context**: ADR-124 treated a symptom. The disease was AutoMigrate itself: on **every** boot glebarez's `AutoMigrate` rebuilt `media_items` (`recreateTable` → `parseDDL`), and that rebuild path had repeatedly dropped `ALTER`-added columns and their data. The whole apparatus around it — `migrateV1..V9`, the `parseDDL` TAB-as-quote hazard, `normalizeMediaItemsSchema`, the "keep DDL single-line" rule — existed only to keep a column-dropping rebuild from dropping columns. A schema manager that must be nursed to not lose data is the wrong schema manager. Every other project the maintainer had built used `golang-migrate` (explicit, forward-only SQL migrations, applied once) and never hit this class of bug.

**Decision**: Remove GORM AutoMigrate entirely; manage the schema with **golang-migrate** driven by embedded SQL files under `store/sqlite/migrations/` (`NNNN_name.up.sql` / `.down.sql`), version tracked in `schema_migrations`. `0001_baseline.up.sql` reproduces the exact `schema_version 9` schema (all tables/indexes/FKs), plus `media_metadata.trailer_url` — a model column the old `migrateV1` rebuild dropped and AutoMigrate only re-added on the 2nd+ boot. A new column now needs its struct field **plus** a `000N_*.up.sql` with a plain `ALTER TABLE ADD COLUMN`; because nothing rebuilds tables anymore, the column can never be silently dropped. GORM stays as the query layer. `cleanupOrphans` (now `cleanup.go`) still runs each boot as the cascade mechanism for the historically FK-less `episode_monitors`/`subtitles`.

**Custom driver**: golang-migrate's stock `database/sqlite` driver **cannot** be used — it blank-imports `modernc.org/sqlite`, which registers the same `"sqlite"` `database/sql` name as `glebarez/go-sqlite` (our GORM driver), panicking at init (`sql: Register called twice`). This was verified empirically, as was the same clash for `glebarez/sqlite` + `modernc` together. The CGO `sqlite3` driver is also off the table (no-CGO rule). So `migrator.go` implements a thin golang-migrate `database.Driver` over the **existing** GORM `*sql.DB` (Run in a transaction, `schema_migrations` version table, Force/Up) — no second driver, no CGO. glebarez/modernc runs a whole multi-statement migration file in one `Exec` (verified).

**Zero data loss on adoption**: a pre-golang-migrate DB has the full schema but no `schema_migrations` row. `adoptionDecision()` detects this and, **only if** the old `settings.schema_version >= 9` (which the baseline reproduces), `Force`s the baseline version **without running its SQL** — the on-disk data is never touched. A legacy DB below v9 is **refused with a loud error** (fail with data intact rather than stamp a schema that's missing the removed V1..V9 changes). Fresh DBs run the baseline; already-managed DBs apply pending migrations. Verified end-to-end against a copy of the real production database (145 media_items, 1933 episodes, …): schema_version=9 → force baseline → every row preserved, clean `(1, false)` stamp. Guards: `TestMediaItemFieldsSurviveRestart`, `TestAdoptExistingDatabasePreservesData`, `TestAdoptBelowBaselineRefusesWithoutDataLoss`, `TestFreshInstallSchema`.

**Rationale**: The switch keeps the query layer (GORM) untouched while removing the one component that kept losing data, and it does so with a ~120-line adapter instead of a heavy dependency swap — the pure-Go, no-CGO constraint that forced the custom driver is the same constraint that made glebarez attractive in the first place. Superseded from ADR-124: `normalizeMediaItemsSchema`, `migrateV1..V9`, `rebuildTable`, and the single-line-TAB-free DDL rule are all gone (baseline SQL is space-indented and multi-line, since the `parseDDL` path no longer runs). The adversarial code review's dominant finding — force-stamping any pre-migrate DB regardless of its real version — is closed by the `schema_version >= 9` guard.

## ADR-126: Download-worker same-tick race fix + data-cleanup migration
**Date**: 2026-07-23
**Status**: Accepted

**Context**: A 7-day production log review surfaced 5 occurrences of `download worker: torrent missing from qBittorrent, marking terminal`. Root cause: `download.Service.processOnce()` calls `sendPending()` then `pollActive()` sequentially within one tick. `sendPending` calls `qbittorrent.Client.AddTorrentFile`, which returns a locally-computed info hash immediately after qBit's `/torrents/add` responds `200 OK` — it does not wait for qBit to actually register the torrent. `pollActive`, running later in the *same* tick, lists all `downloading` rows (including the one just added) and calls `GetTorrent(hash)`; qBit's `/torrents/info` can still return `[]` because the just-added torrent isn't indexed yet (empirically a 9-14ms async lag). That reads as `ErrTorrentNotFound`, routing into `handleMissingTorrent`, which sets `status=failed` and clears `ClientTorrentHash` — even though the torrent is fine and downloading normally in qBittorrent. `worker.Loop` runs ticks on a single goroutine (no overlap), so this is a same-tick sequencing bug, not a cross-goroutine data race.

Querying the production DB (`downloads` table) for the exact fingerprint (`status='failed' AND client_torrent_hash='' AND last_error='' AND retry_count=0`) surfaced 5 affected rows, all monitored series episodes. Cross-checking by `episode_id` showed every one has a sibling download row created ~15 minutes later, for the same episode, that completed and linked into the library — the *monitor's* periodic re-grab (which doesn't care why a download failed, only that the episode isn't covered by an active one) had already self-healed these. The original "failed" rows are pure orphan garbage. A second class of 4 affected rows — unmonitored, request-flow movies (*The Rip*, *Whistle*, both *Toy Story* films) — showed the identical failure signature at the time, but the monitor never touches request-flow downloads, so no auto-heal happened for them. Their rows are now `completed`/`linked_to_library=1` **in place** (same row ID, hash populated later, days after the original failure) — the only mechanism that could explain that is a manual "Retry" click in the UI (`download.Service.UpdateStatus` resetting the row to `pending`, hitting `AddTorrentFile`'s "already exists → reuse hash" fallback since the original torrent was never actually gone from qBit). Movies hit by this bug do **not** self-heal automatically and can go silently missing from the library until someone happens to retry them by hand.

**Decision**:
1. **Fix**: `sendPending` now returns a `map[uint]bool` of the download IDs it transitioned to `downloading` this tick. `pollActive` takes that map and skips polling those IDs for the current tick, deferring to the next one (default 5s interval) — ample time for qBittorrent's async registration to catch up. No new timestamp field, no cross-tick state; the map is scoped to a single `processOnce()` call.
2. **Cleanup migration**: `0002_cleanup_race_orphaned_downloads` (the first non-baseline migration) is a one-time `DELETE` removing exactly the orphaned-and-superseded rows: `status='failed' AND client_torrent_hash='' AND last_error='' AND retry_count=0 AND linked_to_library=0 AND episode_id IS NOT NULL AND EXISTS(a completed+linked download for the same episode_id)`. The `EXISTS` clause is deliberately the load-bearing safety condition, not the fingerprint — it only deletes a row when there is positive proof the episode was actually recovered by a different download, regardless of *why* the original one failed. `episode_id IS NOT NULL` scopes it to episodes only; the movie case never matches (no sibling row — the same row was fixed in place), so it's left untouched by construction, consistent with there being no automatic recovery path for movies to prove against.
3. Added `latestMigrationVersion` (`migrator.go`) since this is the first migration after the baseline: `TestFreshInstallSchema` and `TestAdoptExistingDatabasePreservesData` previously asserted the post-`Up()` version equaled `baselineVersion`, true only by coincidence while `0001` was the sole migration. `baselineVersion` must stay pinned at `1` (it's the `Force()` target for adopting legacy DBs); the new constant tracks the real latest version and is what those tests now assert against.
4. Added `TestPollActive_SkipsJustSentThisTick` (passes a `nil` qBittorrent client — skipped IDs must never reach a client call, so a bug here would panic) and `TestCleanupRaceOrphanedDownloads_0002`, which runs the actual embedded migration SQL (not a Go reimplementation of its logic) against a seeded table covering: an orphaned+superseded row (deleted), a failed row with no replacement (kept), a movie row with no `episode_id` (kept), and a genuine failure carrying a real `last_error` (kept).

**Rationale**: Deferring by a full tick rather than adding a grace-period timestamp field keeps the fix minimal — the race is purely about same-tick ordering (9-14ms lag against a 5s tick interval), so "wait for the next tick" is already a 400x+ margin without needing to track *when* a download was sent. The migration's safety design (require proof via `EXISTS`, not fingerprint matching) was chosen after confirming the same failure signature can legitimately arise from other causes (e.g. a user genuinely deleting a torrent from qBit's UI moments after it was added) — since the monitor's self-heal doesn't care about root cause either, "is there a confirmed successful replacement for this episode" is the correct and sufficient question, and is safe to encode as an unconditional migration run on every deployment rather than a manual one-off fix against this one production database.

## ADR-127: Import time on seeding downloads via `updatedAt`, not a new `imported_at` column
**Date**: 2026-08-07
**Status**: Accepted

**Context**: The media-detail Downloads section (`DownloadList.vue` — active + seeding rows) showed no timestamp, while the Library Copies section directly below it renders `Imported <date>` from `download.completedAt`. `completedAt` cannot serve the Downloads section: the importer stamps it only in the **non**-seeding branch (`importer/service.go`), so a row that must seed becomes `status="seeding"` with `completed_at` still NULL and only receives one later, in `completeDownload()`, once the indexer's ratio/time obligations are met. That single Library Copies line is the only `completedAt` consumer in the entire frontend.

Two alternatives were considered and rejected:
- **A new nullable `downloads.imported_at` column** stamped the instant the hardlink import succeeds (migration + model field + OpenAPI/codegen + converter mapping). Fully implemented, then reverted — see Rationale.
- **Deriving from `media_files.addedAt`**, which the importer already sets at hardlink time. Rejected on correctness, not cost: `MediaFile` carries no `DownloadID` (`store/models.go`), so the association would be a heuristic match on `(media_item_id, season_number, episode_number)`. One download maps to N files for a season pack (forcing an arbitrary min/max pick), and a **movie** download has both `season_number` and `episode_number` NULL, so it would match *every* file of the item — including the file left behind by a different, replacing release, i.e. showing the wrong date precisely in the replace case. Files discovered by a library scan have no originating download at all.

**Decision**: Render `download.updatedAt` in the Downloads section, labelled `Updated at:` — frontend-only, no schema change, no codegen. This is sound because for a `seeding` row `updated_at` **is** the import moment. The write sequence for a download that seeds is: create → `pending`; `sendPending` → `downloading`; `updateFromTorrent` → `downloaded`; **`importer.importDownload` → `seeding` (last write)**; `completeDownload` → `completed`. Nothing writes to the row between the import and the end of seeding: `pollActive` lists only `status="downloading"` rows (`download/service.go`), `updateFromTorrent` early-returns when the mapped status is unchanged, `cleanupSeeding` writes only through `completeDownload`, and `progress`/`downloadSpeed`/`uploadSpeed` are read live from qBittorrent per request in `handlers_download.go` and never persisted. Shown on **every** active row rather than gated to `seeding` (the label is accurate for each status: created/retried, download start, import), and formatted date **plus time** unlike Library Copies' date-only, since an active row's last write is usually the same day and a bare date would read "today" for nearly every row.

**Rationale**: The label is what makes this correct rather than merely cheap. `updated_at` *coincides* with the import for a seeding row; it does not *mean* it. "Updated at" states exactly what the column is, so if a future write path does touch a seeding row — the only realistic one today is `metarefresh` backfilling `episode_id` onto an orphan download — the displayed value drifts but remains **truthful**, whereas a field labelled "Imported" would have to be right. That is the whole trade: a dedicated `imported_at` column would be exact and drift-proof, but it persists a fact the row already carries implicitly and spends a migration plus codegen churn on a cosmetic display line. A third option — stamping the existing `CompletedAt` at import time regardless of seeding — was also rejected: it needs no migration, but it makes the column name lie and destroys the only record of when seeding actually finished. If a guaranteed-stable import timestamp is ever needed for something load-bearing (sorting, reporting, retention policy), `imported_at` becomes the right answer at that point; for a display line it is not.

## ADR-128: Content/age ratings — store the full provider list, filter at response time
**Date**: 2026-08-15
**Status**: Accepted

**Context**: The media-detail page showed no age rating. The request asked for "PEGI", but PEGI is a **video-game** rating system and neither provider returns it for film or TV; what TMDB and TVDB actually expose are *regional certifications* — MPAA (`PG-13`, `R`), BBFC (`15`, `18`), FSK, US TV ratings (`TV-MA`), and Hungarian *korhatár* categories (`12`, `16`, `18`). The feature was therefore built as a content/age rating with an explicit country selection, not as PEGI. Nothing rating-related existed anywhere in the codebase beforehand (`MediaMetadata.Rating` is a numeric vote average — and a dead column nothing ever assigns), so this spans fetch → store → API → UI.

Both providers supply the data at **no additional HTTP cost**: TMDB already issues `append_to_response` on `/movie/{id}` and `/tv/{id}`, so `release_dates` (movies) and `content_ratings` (TV) ride along on requests the app already makes; TVDB's `/series/{id}/extended` already returned `contentRatings` in the default payload and merely wasn't decoded into `SeriesDetails`.

**Decision**: Persist the **full** provider certification list in `media_metadata.content_ratings` (migration `0003`, JSON `[{"country","rating"}]`, country normalized to ISO 3166-1 alpha-2 upper case), and treat the user's country selection (`content_rating_countries`) as a **display filter applied when the API response is built** — not as a fetch-time filter.

Supporting choices:
- **Server-side filtering is mandatory, not a preference.** `listSettings` is admin-gated (`middleware_admin.go`) while the media detail page is available to every authenticated user, so a non-admin browser cannot read the country preference. Filtering in the frontend would silently fail for exactly the users most likely to be browsing.
- **Attached only on single-item responses** (`getMediaItem`, `updateMediaItem`, `manualMatch`, `addMediaToLibrary`, `getExternalMediaDetail`) rather than inside `mediaItemToAPI`. Providers return 30+ countries per title; library list endpoints return many items, and none of them render the field. `updateMediaItem`/`manualMatch` are included because `MediaDetailView.vue` assigns the PATCH response straight back into `item`, so omitting them would make the tile vanish on a monitoring toggle.
- **Field presence is three-state**: absent = no countries selected (tile hidden), `[]` = countries selected but none rate this title (renders "No rating data found"), `[…]` = the ratings. This lets the UI distinguish "switched off" from "no data" without reading settings.
- **The persisted format is decoded into a locally-owned struct**, deliberately *not* the codegen'd `apiv1.ContentRating`. Reusing the generated type would let a rename in `api/openapi.yaml` silently redefine how existing rows are read — `json.Unmarshal` would succeed with zero-value fields and every item would quietly report "no rating data", with no compile error and no failing test.
- **TVDB country codes are lower-case alpha-3** (`hun`, `usa`) while TMDB uses alpha-2 (`HU`, `US`). Without the `tvdbAlpha3ToAlpha2` normalization an `HU` filter would match TMDB movies but silently never match a single TVDB series. A test asserts every country offered in the settings picker is mappable.
- **Multiple ratings for one country** (typically a series-level entry alongside an episode-level one) resolve by preferring `contentType == "series"`, then the highest `Order`. TVDB's published schema declares `order` as a bare integer with **no documented meaning**, so the tie-break deliberately does not depend on it being presentation order; where it is observably a severity rank, highest-wins yields the strictest rating.

**Rationale**: Storing the full list and filtering late is what makes the country selection cheap to change. The agreed backfill scope is "new and re-matched items only" — no migration-time backfill, and `RefreshSeriesMetadata` deliberately continues to discard the certification payload it fetches. Had only the selected countries been stored, every settings change would have required re-matching the entire library to take effect, which that scope explicitly rules out; as built, a settings change is reflected on the next page load for items matched long before. The extra rows cost is a few hundred bytes of JSON per item against a self-hosted single-user database.

The strictness tie-break is a **risk-asymmetry** decision rather than a correctness claim: displaying `TV-Y` for a `TV-MA` series is a materially worse failure than the reverse, and since TVDB does not document `order`, the safe direction is the only defensible default. Preferring `contentType` first keeps the common case resting on a documented field.

Naming the tile "Age Rating" (not "PEGI") and labelling each badge with its country code keeps the display honest about what the data is: a regional certification, meaningful only within its own system, and deliberately not normalized onto a common scale.

## ADR-129: Poster serving — atomic install plus validator-based caching
**Date**: 2026-08-15
**Status**: Accepted

**Context**: After a full library re-match, some poster thumbnails rendered only partially — the top slice drawn, the rest blank. A manual re-match fixed some and not others, while the poster shown inside the match-search results was always intact. The suspicion was a TMDB rate limit.

The evidence ruled that out. Every one of the 185 files in the production poster cache ends with the JPEG EOI marker (`FF D9`) — each file on disk is a complete image — and seven days of production logs contain zero `poster download failed` warnings. The downloads were all succeeding. The search preview loads straight from `image.tmdb.org` and never touches the local cache, which is exactly why it always looked right. That combination only fits a **read-side** defect: the server was serving bytes it had not finished writing.

Two defects compounded:
1. **Non-atomic write.** `downloadPoster` wrote straight to the live path: `os.Create` truncates in place, then `io.Copy` streams the body back in ~32KB chunks. `PosterHandler` serves that same path with no coordination, so `http.ServeContent` would size the response from a half-written file and return a well-formed `200` whose body was a partial JPEG. No network error, nothing to log — the browser simply received an incomplete image. The reverse ordering (stat first, truncate second) produces a short response against a declared `Content-Length`, equally broken.
2. **Event ordering.** All three call sites ran `afterMatch` — which publishes `MediaItemMatched` — *before* `DownloadPoster`. `LibraryDetailView` refetches the library on that event and `posterUrl()` cache-busted with `?t=updatedAt`, which had just changed, so the browser re-requested the poster ~10-50ms after the event while the 100-500ms download was still streaming. `Cache-Control: public, max-age=86400` then pinned whatever partial image came back for a day, under a URL that never changes again. `WatchedView` was worse: it built the URL with no `?t=` at all, so a poisoned entry there could not be evicted by re-matching under any circumstances.

**Decision**:
1. **Atomic install.** The body streams into a temp file in the same directory, is validated, `fsync`ed, and only then `os.Rename`d over the destination. A reader observes either the previous complete poster or the new one, never the bytes in between. A failed download now leaves the existing poster untouched, where the truncating `os.Create` had already destroyed it before the first byte arrived.
2. **Validator-based caching replaces cache-busting as the correctness mechanism.** `PosterHandler` sends `Cache-Control: no-cache` plus a strong `ETag` of `"<mtimeUnixNano>-<size>"`. `http.ServeContent` evaluates `If-None-Match` against that header itself and returns `304`, so there is no hand-rolled precondition logic. This is sound precisely because of decision 1: `os.Rename` advances mtime on every successful replacement.
3. **The ordering race is closed at the source, not narrowed.** `persistMatch` bumps `media_items.updated_at`, so downloading merely *before* `afterMatch` still exposed the new timestamp while the old image was on disk. `applyMatch` now calls `downloadPosterFor(item.ID, meta)` with the **in-memory** metadata — before it has been persisted — so the file lands first and `persistMatch`/`afterMatch` follow. `AddMediaToLibraryFull` retains a narrow window because the item ID does not exist until its transaction creates the row, but that is a brand-new item: the endpoint 404s rather than serving stale bytes, and Go's `http.Error` sends no cache headers.
4. **`?t=` survives only as a liveness hint.** Vue does not patch an attribute whose value is unchanged, so with a stable URL a re-match re-renders an identical `:src`, the browser never re-asks, and the old artwork stays on screen until a reload. `posterUrl` therefore still appends `?t=<updatedAt>` when the caller has it, documented as liveness rather than correctness. It costs nothing: `MediaItem.updatedAt` is already in the API. `WatchedView` passes the id alone and is correct without it.
5. **Download validation.** A declared `Content-Length` over the 10 MiB cap is refused before anything is written; the previous `io.LimitReader` truncated silently at the cap and returned success. Payloads are checked against their format trailer (JPEG `EOI`, PNG `IEND`) — **advisory** when `Content-Length` already proved the body arrived whole, **fatal** when it is absent, since for chunked and HTTP/2 responses the trailer is the only completeness signal available.
6. **Housekeeping.** `CleanupPosterTemps` sweeps `.poster-*` scratch files at boot (a SIGKILL mid-download strands one, beyond the reach of the in-process deferred cleanup), and `PosterHandler` treats a zero-byte file as absent rather than returning a cacheable `200` for a broken image.

**Rationale**: The central choice is making cache correctness a property of **the endpoint** rather than of every caller. The first attempt did the opposite — it threaded a new `WatchedItem.mediaItemUpdatedAt` field through `api/openapi.yaml`, a new `Store.ListMediaItemsByIDs` plus its SQLite implementation, two explicit stub stores in unrelated test packages, and the `watchedItemToAPI` signature, purely so one screen could construct a correct URL. That was all reverted: `no-cache` plus an ETag fixes every present and future consumer with no schema, store, or API surface at all, and it cannot be forgotten by the next caller. The buster mechanism was retained *only* where it does something the validator cannot — forcing an open tab to re-ask — which is a UX concern, not a correctness one, and is now labelled as such in the code.

The cost is one conditional request per poster per page load, roughly 185 `304`s on a full library grid instead of zero requests. That is the deliberate trade: on a self-hosted LAN service a 304 is a few hundred bytes and a sub-millisecond round trip, and in exchange it becomes impossible for the browser to pin a stale or partially-served image for a day. If the grid ever warrants it, a short `max-age` alongside the ETag reintroduces bounded caching without giving up invalidation.

The trailer check is deliberately asymmetric rather than uniformly strict. A JPEG carrying padding past its `EOI` is complete but unusual, and rejecting it would permanently discard valid artwork with no retry path — `DownloadPoster` only logs and returns. Where `Content-Length` already proves every announced byte arrived, the trailer adds nothing and is downgraded to a warning; where there is no length to check, it is the only guard there is and must be fatal. A related test-quality trap is recorded in `poster_test.go`: `httptest` sets `Content-Length` automatically, so a truncation test must send `Transfer-Encoding: chunked` or it silently exercises the wrong branch — and Go's transport surfaces `io.ErrUnexpectedEOF` from `io.Copy` before the explicit length comparison is ever reached, making that comparison defensive rather than load-bearing.

## ADR-130: Similar-titles discovery is TMDB-only, with TVDB resolved through /find
**Date**: 2026-09-01
**Status**: Accepted

**Context**: The media detail page needed a "Discover Similar" entry point: from a series, browse similar series; from a movie, similar movies. TMDB v3 offers this natively and paginated for both media types — `/movie/{id}/recommendations` + `/movie/{id}/similar`, and the `/tv/{id}` equivalents. TVDB v4 offers **nothing**: the official swagger has no similar/related/recommendations endpoint of any kind, only filter and search. But TVDB is MediaGate's series matcher, so a large share of series carry only a TVDB id (`MediaMetadata` stores exactly one `(source, externalId)` pair; the `TheMovieDB` remote id TVDB returns is discarded, and TMDB's `external_ids.tvdb_id` likewise).

**Decision**:
1. **One endpoint, TMDB-powered for both sources.** `GET /discover/similar/{source}/{externalId}?mediaType=&page=` returns the same `{items: DiscoverItem[], page, totalPages}` envelope as the other discover endpoints and reuses `fetchDiscover`, so a missing TMDB key or provider failure degrades to an empty `200` like trending/popular.
2. **TVDB ids are resolved via TMDB's `/find/{id}?external_source=tvdb_id`** (`tmdb.Client.FindTVByTVDBID`), memoized per process in `Handlers.tvdbFindCache` because the mapping is immutable and infinite scroll would otherwise re-resolve on every page. Misses and errors are deliberately not cached so a transient TMDB failure cannot pin a resolvable id to "unknown".
3. **`source=tvdb` always takes the TV branch, ignoring `mediaType`.** TMDB movie and TV ids are separate numeric namespaces and `/find` returns a TV-namespace id; feeding it to the movie endpoints returns recommendations for whatever unrelated movie shares the number. The combination is reachable — MatchPanel offers TVDB for any item type and `metadata_primary_source=tvdb` auto-matches movie libraries against TVDB series — so the guard lives in the handler, not in the caller.
4. **Recommendations first, "similar" as fallback, decided by `total_results == 0`.** TMDB's behavior-based recommendations are higher quality but empty for obscure titles; the genre/keyword "similar" list nearly always has content. The fallback lives in the client (`MovieSuggestions`/`TVSuggestions`) and keys on the recommendation list's `total_results` — a property of the whole list, not the requested page — because TMDB answers out-of-range pages with empty `results` while keeping the list's real totals. Keying on `len(results)` would have silently served `/similar` page N past the end of a non-empty recommendations list, mixing two differently-ordered datasets.
5. **The frontend grid machinery is shared, not forked.** The similar view would have been the third verbatim copy of the discover-grid code; instead `usePagedDiscover` (paged fetch + IntersectionObserver infinite scroll) and `useWatchedLibrary` (watched/in-library badge maps + preview navigation) now back SimilarMediaView, DiscoverCategoryView, and HomeView's badges. The composable also fixes defects all copies shared: fetches ran with no try/catch, so one rejected promise froze `loading=true` and killed the page forever; the observer was never re-armed after an append, so tall viewports whose sentinel never left the 200px margin stalled with no scrollbar to recover with (observe() always redelivers the current intersection state, so unobserve/observe after each append is the whole fix); route-param changes mid-flight committed the old title's results (epoch token discards stale responses); repeated titles across TMDB page snapshots produced duplicate v-for keys (seen-set dedup); and a server-swallowed error's `totalPages: 0` latched pagination shut (an empty non-first page now ends pagination at the current page instead).

**Rationale**: Resolving TVDB→TMDB at request time costs one memoized lookup and keeps the single-`(source, externalId)` storage model untouched — the alternative, persisting a second provider id per item, is a schema change and a backfill for a value only this endpoint needs. Placing the fallback in the client makes the policy testable against a fake TMDB (including the past-the-end page case) and keeps the handler a thin mapper. The known gap is accepted: result cards are always `source=tmdb`, so a TVDB-matched library series shows no in-library badge on these grids and its card routes to the external preview rather than the library item; fixing that requires cross-provider identity (or `mediaType`-aware external-id lookups) and is deferred — it pre-exists on trending/popular, this feature just widens the surface where TVDB-matched items appear.

## ADR-131: Library grid stays mounted through SSE-driven refreshes (re-match flicker)
**Date**: 2026-09-01
**Status**: Accepted

**Context**: During a full library re-match the backend publishes one `media.item_matched` SSE event per item. `LibraryDetailView` refetched the whole media list on every one of them, and each refetch set `loading = true` — the template's `v-if="loading"` branch swapped the entire poster grid out for a "Loading..." line and remounted it when the response landed. Repeated once per matched item, the page flickered continuously, and because the loading branch collapses the page height, the browser clamped the scroll position back to the top — the library was effectively unscrollable for the duration of the re-match. The same class of bug had already been fixed once in EpisodeGrid ("only show loading on initial load"), but the library view never got the treatment.

**Decision**:
1. **SSE-driven refetches are background refreshes.** `fetchMedia` takes `{background: true}`; in that mode it never touches `loading`, so the grid stays mounted and Vue's keyed patch updates only the items that actually changed. The blocking loading state remains for initial load and library switches, where a blank-and-spin is correct.
2. **Refetches are throttled to one per second with a guaranteed trailing call.** Per-event refetching also meant N full-list GETs for an N-item re-match. The trailing call matters: the last event of the burst must always produce a refetch or the final state is missed. A plain trailing-reset debounce was rejected — events arriving faster than the window would starve refreshes until the entire job finished.
3. **A monotonic `fetchSeq` drops out-of-order responses.** Concurrent refetches during the event burst could resolve out of order and commit stale data over newer data.
4. **Poster `@error`/`@load` handlers are symmetric.** `@error` set `display:none` directly on the element; Vue reuses the element across keyed patches, so one transient poster failure hid that slot until a full page reload. `@load` now resets the inline style.
5. **Leaving the page mid-match asks for confirmation but tells the truth.** `onBeforeRouteLeave` + native `confirm()` (the codebase's confirm idiom) fires while a match job for this library is pending/running. The match is a backend `jobqueue` job — navigation, or even closing the browser, does not stop it — so the dialog says progress won't be visible, not that the job will die. The guard fires for any match mode: the `Job` API object doesn't expose `fullRematch`, and the situation is identical either way. Param-only changes (switching directly to another library) don't trigger it — the component survives those.

**Rationale**: The alternative — keeping per-event refetches but hiding the loading state — would still hammer `GET /libraries/{id}/media` once per item and churn the DOM. Throttle-plus-background gets one visible progressive update per second with zero unmounts. The truthful dialog wording matters because the obvious wording ("leaving will cancel the re-match") is false and would train users to babysit a page that doesn't need it.

## ADR-132: Match progress reports the current item, before matching it
**Date**: 2026-09-01
**Status**: Accepted

**Context**: The library grid needed a per-card "this item is being re-matched right now" indicator (poster blur + spinner + hover border). The frontend had no way to know which item the matcher was on: `library.match_progress` carried only `current/total`, and `media.item_matched` fires after an item finishes.

**Decision**: `MatchLibrary`'s progress callback gained the current item's ID — `progressFn(current, total int, itemID uint)` — and now fires **before** `matchSingleItem` instead of after it. The jobqueue forwards the ID as a new `mediaItemId` field on `LibraryMatchPayload` (omitempty; progress events only). This flips the meaning of `current` from "N items done" to "working on the Nth of M", which is what both consumers actually want: the button label reads "Matching 3/50" *while* the 3rd item is in flight, and the card indicator lights up when work starts, not when it ends. The view clears the indicator on that item's `media.item_matched` rather than waiting for the next progress event, which lags behind by up to a rate-limiter wait; `match_completed`/`match_failed` and library switches also clear it. In the template, the card's base border color moved into the `:class` ternary — keeping static `border-violet-900/20` alongside a conditional `border-violet-500/30` would be a same-specificity conflict where stylesheet order picks the winner.

**Rationale**: The alternative — a separate "item match started" event — would add an event type and a subscription for information the existing per-item progress event already wants to carry. No API schema change: SSE payloads aren't in the OpenAPI spec, and the `Job.progress` shape (`current/total/message`) is untouched.

## ADR-133: Monitoring-aware media item status state machine
**Date**: 2026-09-01
**Status**: Accepted

**Context**: A series previously on disk, switched to future-seasons-only monitoring with the old seasons deleted, stayed `missing` forever. `sync.RecalcMediaItemStatus` counted coverage of ALL aired episodes, so an item whose unmonitored seasons were intentionally absent could never reach `available` — and no monitoring-change endpoint recalculated status at all, so whether the badge updated depended on some unrelated event (import, resync, metarefresh) happening to fire. A review of the whole status surface found four more holes in the same family: `SyncLibrary` added/removed `MediaFile` rows without recalculating affected items (only single-item `ResyncMediaItem` did); the recalculator ran on unmatched items too, overwriting the `"new"` marker that `ListNewMediaItemsByLibrary` uses as the auto-match queue; `SyncLibrary`'s orphan pass hard-deleted a *monitored* item (with its monitors, metadata, and episodes) when all its files vanished from disk; and "aired" is time-driven, so a fully-covered series stayed `available` after a new episode aired if no other write happened.

**Decision**:
1. **`sync.RecalcMediaItemStatus` is the single authority** for `available`/`partial`/`missing` and documents the full machine in its doc comment. Matching keeps ownership of `new`/`requested` for the unmatched/request lifecycles; the recalculator no-ops on unmatched items (no `MediaMetadata`) so the auto-match-queue marker can never be destroyed.
2. **Series coverage counts only WANTED aired episodes.** When `item.Monitored`, wanted = monitored aired episodes, resolved `EpisodeMonitor > SeasonMonitor > not monitored` — the exact hierarchy the monitor worker uses to build its wanted list, so the badge and the grabber can never disagree about what's missing. Unmonitored items keep the old all-aired disk-completeness semantics, so plain disk libraries are unaffected.
3. **An empty wanted set is vacuously complete.** Files present or item monitored → `available` (the bug scenario: only future seasons monitored, nothing wanted is absent), else `missing`. Zero coverage with stray files present is `partial`, not `missing` — files whose names failed S/E parsing still count as presence, and flipping those libraries to `missing` would be a regression. A requested series with no files stays `requested` regardless of monitoring.
4. **Every input change now triggers a recalc**: the three monitoring endpoints (`UpdateMediaItem` reloads the item so the response carries the fresh status; season/episode monitor updates log-and-continue on recalc failure since the monitor write itself succeeded), `SyncLibrary` for each item whose files were added or removed, and the monitor worker once per monitored item per cycle (via a `SetStatusRecalculator` setter, the matching/metarefresh pattern) to absorb air-date transitions. Recalc early-returns on an unchanged status, so the per-cycle call writes nothing in the steady state.
5. **The orphan pass never hard-deletes monitored items** (alongside the existing request/pending guard). The user asked the app to keep tracking them; they settle to `missing`/`available` via the recalc instead.
6. **Frontend**: `EpisodeGrid` emits `monitorsChanged` after season/episode toggles and `MediaDetailView` refetches the item, so the status badge updates immediately instead of on the next page load.

**Rationale**: Making coverage monitoring-aware, rather than adding a new status value (e.g. `waiting`), keeps the OpenAPI enum, frontend badges, and every existing consumer untouched — `available` already means "everything wanted is present" and the vacuous case is a natural extension. Fully-monitored and unmonitored items compute exactly what they did before; only partially-monitored items (the bug scenario) change. Consumers were audited: the monitor worker never reads `item.Status` (it derives wanted from monitors/files/downloads directly), `isRequestOrPending` still guards request items, and the `"new"` queue dependency is now explicitly protected rather than accidentally intact. The state machine is regression-tested table-style in `sync/status_test.go`, including the exact reported scenario.

## ADR-134: Growing-window download history and exact completion timestamps
**Date**: 2026-09-04
**Status**: Accepted

**Context**: The All Downloads page fetched every record on each load, status change, polling tick, and download SSE event. This grew without bound and made the page increasingly expensive. It also had no trustworthy "downloaded" date: `created_at` is queue time, `updated_at` is the latest row write, and `completed_at` may represent import completion or the much later end of a seeding obligation.

**Decision**: `GET /downloads` accepts an optional positive `limit` and returns `hasMore`. Filtering happens before deterministic newest-first ordering (`created_at DESC, id DESC`) and limiting; the store reads `limit + 1` rows to derive `hasMore` without a count query. The All Downloads page requests 30 records initially and increases the limit by 100 for each Load more action, refetching the visible prefix rather than using offsets. Changing the status filter resets the window to 30. Polling and SSE refreshes retain the current window, serialize background requests, queue one trailing refresh when an event arrives during a fetch, and discard stale responses.

Download completion is stored separately as nullable `downloads.downloaded_at` (SQL migration `0004`) when qBittorrent first reports a completed state. The value comes from qBittorrent's Unix `completion_on` field, with observation time used only when that field is unavailable. Import retries preserve it because the payload has already downloaded. Existing terminal rows remain NULL: neither import/seeding completion nor the last update can reconstruct the original download time reliably. To keep that legacy history useful, finished rows without `downloaded_at` render `Downloaded by` with `completedAt`/`updatedAt` as the closest truthful upper bound, plus a tooltip that the exact time is unavailable; this is a display fallback, not a database backfill. This does not supersede ADR-127, whose `Updated at` display describes row activity on the separate media-detail list.

**Rationale**: A growing prefix is robust while new records and SSE-driven status changes arrive; offset pagination can skip or duplicate rows when the leading page changes between requests. It also keeps every refresh internally consistent without merging mutable pages in the browser. A dedicated timestamp costs one nullable column but preserves the meaning of the existing lifecycle timestamps and gives the UI the exact event the label promises.

## ADR-135: Filter Discover with typed library identities and bounded continuation
**Date**: 2026-09-06
**Status**: Accepted; supersedes ADR-130's provider-error fallback

**Context**: Discover needed to hide titles already in the library without hiding watched-only titles or breaking pagination. Numeric provider IDs alone are ambiguous because TMDB movies and series occupy separate namespaces. Filtering an entire provider page can leave the viewport empty even when later pages contain useful results.

**Decision**:
1. Use `(source, mediaType, externalId)` for membership, card deduplication, and existing-item navigation. `/media/external-ids` includes media type through one joined query; the model field is a read-only projection, not a new metadata column.
2. Share one safely persisted browser preference across Home, category, and similar-title views. Recently Added remains unfiltered. Wait for membership when filtering is enabled, and expose lookup failures with retry instead of claiming the library is empty.
3. Keep raw fetched pages so toggling does not refetch them. Skip fully hidden/duplicate pages, but stop automatic scanning after five pages per batch and offer manual continuation. Preserve abort/epoch guards, reject repeated page numbers, and cap provider pagination at TMDB's 500-page limit.
4. A missing configured metadata client still yields an empty list. Provider failures now propagate as errors and show a retry state, replacing ADR-130's empty-success fallback. No synthetic end-of-catalogue state is inferred from an upstream error.

**Rationale**: This reuses existing membership data and provider pagination without an unbounded lookup or a new server-side catalogue. Cross-provider TVDB/TMDB normalization remains explicitly deferred: a media-type-aware key prevents collisions but cannot manufacture a missing provider alias.

## ADR-136: Browse followed episodes through bounded date windows
**Date**: 2026-09-06
**Status**: Accepted

**Context**: A weekly upcoming list would not support exploring past episodes or future releases. Loading every followed show's history into the browser would make navigation and refresh costs grow with the library.

**Decision**:
1. `GET /media/episode-timeline?from=&to=` queries a half-open calendar interval `[from, to)` with a 31-day maximum. Migration `0006` adds the date index. Date filtering happens in the Store query, with deterministic ordering and no silent row cap.
2. Followed means `MediaType == series` and item monitoring enabled. Dated past/future episodes remain visible even when available or individually unmonitored; episode monitoring resolves override > season > false. Download enrichment reuses the existing four-tier resolver rather than interpreting every NULL episode ID as a season pack.
3. The frontend fetches 14-day windows and renders only the viewport plus overscan on a recentering 70-day rail. Cache eviction bounds retained windows; prepending/recentering preserves the exact visible date and offset. Empty windows are valid, not terminal pages.
4. Calendar-day arithmetic avoids timezone/DST shifts. Native touch scrolling, pointer dragging, keyboard/arrow controls, and Today share the same viewport. Initial load and the Today action derive their scroll offset from the measured rail width so the subtly highlighted current-day column is centered. Relevant SSE events invalidate nearby data and coalesce reloads without recentering; late responses cannot restore evicted data.

**Rationale**: Windowed querying keeps the endpoint proportional to the dates being explored, while bounded cache/DOM prevents years of panning from retaining the full history. Centering Today gives immediate past and future context, while the restrained full-column highlight provides a stable visual anchor. The timeline is informational: provider air dates do not guarantee torrent availability, and unmonitored episodes are labelled rather than silently omitted.

## ADR-137: Persist the latest monitor decision with its evaluated input version
**Date**: 2026-09-06
**Status**: Accepted

**Context**: Existing logs and the search-start marker could not explain why automatic downloading skipped an item. A completion timestamp alone also cannot prove freshness: settings can change while an indexer search is running.

**Decision**:
1. Migration `0005` creates one upserted snapshot per media item, cascading with the parent. Keep up to 50 details, prioritize grabs/errors over routine skips, report truncation, and retain complete aggregate outcome counts. This is neither an unbounded audit log nor a live search endpoint.
2. Capture actual selection/insertion outcomes, profile rejection counts, blocked choices, existing downloads, missing metadata, and unreleased/unmonitored targets. `SearchWithDiagnostics` adds attempted/failed counts while the existing `Search` wrapper preserves manual-search behavior. Diagnostics distinguish no enabled indexers, genuine empty results, and partial/complete search failures without persisting raw credentials or response bodies.
3. Migration `0007` adds nullable `InputUpdatedAt`, copied from the item actually evaluated. `CheckedAt` remains completion time. Existing snapshots keep NULL input freshness; no historical input version is invented.
4. Season/episode monitor mutations transactionally touch a freshly read parent, even if its media status is unchanged. Search-marker bookkeeping uses a narrow Store update that neither overwrites other settings nor advances `UpdatedAt`.
5. The authenticated read endpoint and collapsible detail panel show the saved result. Manual refresh and monitor-worker completion reload it without starting a search. Freshness compares server item/input versions only; browser receipt times would keep later valid snapshots incorrectly stale. Other item changes may conservatively invalidate the result.

**Rationale**: Bounded latest-state diagnostics answer the operational question without becoming a second log system. Keeping evaluated input and completion separate preserves a truthful stale warning across long searches, page reloads, and subsequent fresh results.

## ADR-138: Authorize lifecycle events and cleanup through committed state
**Date**: 2026-09-06
**Status**: Accepted

**Context**: Adding failure notifications exposed ordering races: events could precede failed database writes, intentional deletion could look like a missing torrent, and stale workers could overwrite cancellation. A second cleanup-claim transaction after committing `completed` could also fail and permanently skip import finalization.

**Decision**:
1. `UpdateDownload` is update-only and matches both ID and the supplied `UpdatedAt`. A stale/deleted snapshot returns `ErrNotFound`; success returns the new version to the caller. Legacy NULL timestamps acquire a real version on their next successful update.
2. Persist terminal status and a meaningful `LastError` before publishing failure events. Retries, transient connectivity errors, and cancellation do not produce terminal alerts. The notifier rereads the persisted state, reuses the configured Discord webhook, sends fixed safe reason categories instead of raw errors/private paths, and disables mention parsing.
3. Single-download deletion persists cancellation before external cleanup. Whole-item deletion disables monitoring and cancels children atomically before cleanup; the monitor's final fresh-parent/dedup/blocklist check and insertion are transactional against this boundary. All filesystem/torrent cleanup remains outside database transactions and parent deletion uses the existing foreign-key cascades.
4. The successful import/seeding completion update itself authorizes finalization and best-effort torrent removal. Cancellation committed before that compare-and-swap rejects it; later cancellation cannot revoke already-authorized work. There is no second persistence gate after completion, and qBittorrent failure cannot suppress resync, status recalculation, or the completion event that drives downstream consumers.
5. Episode-ID backfill skips `importing` rows to avoid invalidating the importer's owned snapshot. Later successful metadata refreshes revisit deferred work even if no metadata changed. `DownloadedAt` remains intact through retries and every later transition.

**Rationale**: One committed authorization boundary is smaller and safer than adding a cleanup queue or holding a SQLite write lock across network I/O. Eventbus/webhook delivery remains best-effort, not durable exactly-once delivery; existing startup recovery still handles interrupted imports, and failed torrent removal may require manual cleanup.

## ADR-139: One disposable harness core with HTTP fakes for side-effect integrations
**Date**: 2026-09-06
**Status**: Accepted

**Context**: Media Gate's useful integration paths cross the frontend, authenticated API, SQLite, workers, filesystem, tracker sessions, and qBittorrent. Unit tests cannot validate that composition, while pointing a development instance at real services is unsafe: deleting/importing data can touch a real library or qBittorrent, and fetching a private tracker's `.torrent` may count as a snatch before qBittorrent is called. Development also needed detached Air/Vite output that an agent can inspect, and the same deterministic system test should be reusable as a release gate rather than rebuilt separately for CI.

**Decision**:
1. Use one orchestration core (`harness/harness.sh`) with two adapters: local mode starts Air and Vite with hot reload; CI mode starts the built single binary and its embedded frontend. Both use the same API-driven seed and tracker-to-import smoke flow.
2. Give every named instance an isolated DB, data/cache root, library/download tree, generated credentials, dynamically selected loopback ports, process groups, machine-readable manifest, and separate backend/frontend/fake logs under `tmp/harness/<id>`. Marker files, per-instance/startup `flock`s, PID start identities, and service-aware graceful shutdown protect concurrent lifecycle operations and deletion.
3. Keep the production integration clients in the path. A loopback-only stateful HTTP service implements the qBittorrent endpoints Media Gate uses and serves a deterministic Cardigann tracker definition, search result, and valid torrent. Completion/error/reset controls drive worker states; fake payload writes use a retained `os.Root`, exclusive creation, ownership tracking, path bounds, and resource limits. The fake is a separate `cmd/harness-fakes` binary and is not linked into the production server.
4. Seed through normal login, settings, indexer, library, and sync APIs rather than writing application rows directly. The smoke test also enters through the Vite proxy in local mode, verifies tracker download count and qBittorrent state, completes the fake torrent, waits for the real download/import workers, and requires a newly indexed release-folder file.
5. Real TMDB/TVDB keys are explicit opt-in inputs and are never written to the manifest. Real trackers, qBittorrent, Plex, Discord, OpenSubtitles, and FlareSolverr are absent from deterministic release gates. Live provider checks may run separately but cannot block a release on an external outage or rate limit.
6. Add opt-in runtime controls needed for isolation: configurable API bind host, runtime data root, browser launch, dotenv path, and Vite proxy target. Their defaults reproduce the prior production behavior. Harden the production torrent info-hash helper at the same boundary: parse the actual top-level bencode `info` value with length/depth checks, rejecting malformed or decoy data instead of hashing the wrong span or panicking.

**Rationale**: HTTP fakes were chosen over swapping service interfaces because they exercise the real Cardigann and qBittorrent wire clients, authentication, serialization, worker polling, and importer while guaranteeing no torrent-network side effect. A fake qBittorrent alone is insufficient because Media Gate fetches the `.torrent` from the tracker first; pairing it with a local fake tracker closes that safety gap. Sharing seed/smoke logic between hot-reload and built-binary modes prevents local and CI behavior from drifting, while preserving the single-binary production architecture and requiring no harness branch inside production business logic.

## ADR-140: Persist requester attribution separately from media state
**Date**: 2026-09-07
**Status**: Accepted; partially supersedes ADR-019

**Context**: `MediaItem.Source=request` identifies how a title entered the library, but cannot identify who requested it or preserve whether a series request covered the whole series, a season, or selected episodes. Monitoring settings cannot serve as request history because users edit them after creation and multiple users may request different scopes.

**Decision**: Keep `MediaItem` as the unified library/catalog entity and add scoped `media_requests` attribution rows through migration `0008`. Migration `0009` separates orthogonal `media` (title), `whole_series`, `future_seasons`, `season`, and `episode` intent; existing v0.42 `media` rows remain conservative title attribution because their historical monitoring intent cannot be reconstructed. Each row references a media item, an optional user, and exactly one scope. User deletion sets the reference to NULL while media deletion cascades. Duplicate user/scope rows are idempotent. A repeat add for existing media records attribution and additively enables the requested monitoring scope without disabling another requester's settings. Later monitoring changes compare effective state before and after, attributing only false-to-true transitions to the acting user and compacting complete newly enabled seasons or series. Whole-series normalization uses the metadata season count so a failed provider episode fetch cannot silently omit a known season. Media details return the attribution list, but the frontend shows only a deduplicated cumulative requester summary; detailed scopes are retained as historical data rather than presented as current active monitoring. Legacy requested items remain unattributed rather than inventing a requester.

**Rationale**: Separating immutable request intent from mutable monitoring state preserves truthful attribution and supports multiple requesters without duplicating library items. Scope rows keep whole-series requests compact while retaining exact partial-series intent. Returning only a display name and ID avoids exposing full user profiles on a detail page available to every authenticated user.

## ADR-141: Keep per-media activity separate from current state and requester attribution
**Date**: 2026-09-07
**Status**: Accepted

**Context**: Media details needed a chronological explanation of who changed monitoring, queued a grab, refreshed metadata, or performed another media action. Existing rows cannot provide that history: monitoring and downloads are mutable, `media_requests` is deduplicated cumulative attribution with no disables, the latest monitor decision overwrites its predecessor, and eventbus/SSE delivery is lossy.

**Decision**: Migration `0010` adds append-only `media_activity` as a third independent source of truth beside current domain rows and cumulative `media_requests`. Each entry has immutable ID order, server recording time, explicit user/system actor, optional live user reference, named system component, stable action, operation correlation ID, shared/actor-only visibility, event-time media title, and versioned typed details. Media deletion cascades history; user deletion sets the actor reference to NULL so shared rows render `Deleted user`, while private rows cannot become public. Details are bounded to 32 KiB and 50 collection entries, retain exact totals/truncation, and exclude URLs, hashes, paths, credentials, provider responses, and raw errors. Existing data receives no synthetic backfill.

`GET /media/{id}/activity` reads newest-first by immutable ID with a versioned opaque exclusive cursor. Visibility is filtered in SQL before the `limit + 1` query, so another user's private rows cannot consume a page. Unknown future actions or detail versions return a safe generic row. `media.activity_added` is only a post-commit refresh hint for shared activity; authoritative history is never reconstructed from event delivery.

**Rationale**: Separating history prevents an old action from being mistaken for current monitoring or active requester state and lets committed facts survive deletion of child download/subtitle rows. Typed bounded payloads provide enough event-time context for truthful rendering without turning the application into generic event sourcing or creating a global audit log.

## ADR-142: Commit activity with domain mutations and split external requests from outcomes
**Date**: 2026-09-07
**Status**: Accepted

**Context**: History written after a mutation can be lost, while history written from event subscribers can describe work that rolled back. Network and filesystem effects cannot share SQLite atomicity, and metadata matching/refresh and resync previously mixed external inspection with incremental database writes. Media deletion also needed to prevent new grabs or files while cleanup ran without holding SQLite's single write lock across qBittorrent or filesystem I/O.

**Decision**: Database mutations append their activity through the transaction-bound `Store`; an append failure rolls back both. This covers requests, bidirectional monitoring/configuration changes, queued downloads, manual download status, match/unmatch, semantic metadata diffs, resync apply, library-sync file effects, deletion preparation, subtitle records, and watched state. Monitoring diffs compare fresh final snapshots and preserve parent gating, inheritance, explicit overrides, override removal, effective enables/disables, mixed bulk edits, and bounded natural season/episode targets. Request effects remain in `request.made` rather than creating duplicate monitoring rows.

External operations use short request/apply phases. Match and metadata candidates fetch provider data before a stale-version-checked transaction; incomplete rematches retain the old catalog. Resync scans first, then validates and applies the complete file delta. Download/subtitle removal records requested versus observed database, qBittorrent, and filesystem outcomes without claiming that an accepted external command confirmed physical deletion. A persisted `media_items.deletion_pending` claim is committed with monitor disable, override removal, child cancellation, and preparation activity before cleanup; request, grab, match, import, poster, resync, and subtitle final gates reject claimed items. Failed final deletion retains the claim and preparation history for retry, while successful deletion cascades both.

Migration execution also commits schema SQL and its clean version marker in one SQLite transaction. An incompatible downgrade, such as v10 watched identities that collide under the old v9 key, leaves both schema and version at v10 instead of exposing a half-applied dirty state. Watched identity and uniqueness use `(source, mediaType, externalId)`; global activity is shared and per-user activity is actor-only.

**Rationale**: The authoritative boundary is the committed domain transaction, not notification delivery. Request/result pairs acknowledge that SQLite cannot make qBittorrent or filesystem calls atomic, while the deletion claim closes new-side-effect races without violating the no-network-in-transaction rule.

## ADR-143: Put lazy diagnostics and history on a read-only Activity tab
**Date**: 2026-09-07
**Status**: Accepted

**Context**: The media detail page already contained every operational control plus an eagerly loaded latest-check disclosure. Adding inline history would lengthen the default workflow and hiding the existing component behind a tab would not stop its immediate and worker-driven requests. Long append-only history also needs pagination behavior different from mutable download lists.

**Decision**: Media details use accessible violet-underlined **Details** and **Activity** tabs. Details remains the default and keeps the poster, cumulative requester summary, monitoring/profile settings, manual actions, episodes, downloads, subtitles, and files. Activity is read-only and contains two collapsed disclosures: latest auto-download check and activity log. Each endpoint is gated on both Activity selection and its own expansion. Tab exit, collapse, route change, and unmount abort requests and advance generation guards; successful data, cursors, and expansion state survive tab switches, while a new media route resets to Details.

The saved-check panel reloads on reopen/visible worker completion and preserves the server-version freshness comparison; it has no standalone refresh toolbar or search trigger. History loads 30 newest entries, appends up to 100 older entries by opaque cursor, deduplicates stable IDs without timestamp sorting, and bounds one rendered window at 500. At the cap the user can continue with an older replacement window and return to latest, so history is bounded but never unreachable. SSE, reconnect, focus, and local mutations only mark loaded history dirty; they do not unexpectedly prepend or fetch hidden content. Explicit refresh retains old rows until replacement succeeds. Native tab/disclosure semantics, roving keyboard focus, absolute accessible timestamps, mobile wrapping, and safe unknown-action rendering are required behavior.

**Rationale**: The split keeps routine media management fast and uncluttered while making diagnostics/history available on demand. Active-plus-expanded gates eliminate hidden network work, and abort plus generation checks protect against transports that deliver late responses after navigation. Explicit refresh preserves reading position in an append-only feed where unsolicited live insertion would be disruptive.

## ADR-144: Preserve known episode targets and use imported files for monitor coverage
**Date**: 2026-09-11
**Status**: Accepted; refines ADR-118 and ADR-133

**Context**: An explicitly selected episode with an unnumbered `S02.Special` filename imported successfully but remained absent from episode coverage. Import ignored the download's episode target, resync overwrote a repaired file assignment with NULL, and a same-provider manual rematch deleted/recreated episode rows, clearing download references through `ON DELETE SET NULL`. Separately, an imported S02 pack containing only E01–E03 permanently suppressed the still-missing E04 because the monitor trusted the completed download's title as whole-season coverage.

**Decision**:
1. Import can fall back to a valid episode target belonging to the same media item only for a single unnumbered, non-sample video. Season packs, episode ranges, multiple videos, conflicting filename seasons and explicit filename episode numbers do not inherit this fallback. Failure to read a needed target is retryable, before file writes.
2. Resync retains an existing file's season/episode assignment when parsing has no episode and no conflicting season. Positive parsed episode information still corrects stored values. This also makes a verified, targeted repair of an existing file durable across resync.
3. Within the same provider identity, rematching updates episodes by their natural season/episode key and retains IDs and creation times. Only missing keys are deleted; new keys are inserted. A different source or external ID replaces the catalog as before. Catalog changes and activity remain transactional, and retained download references and worker CAS versions are not rewritten.
4. Season-only titles explicitly marked `Special`/`Specials` are ambiguous, not whole-season packs. They require an explicit episode target to produce episode-scoped activity/status. Ordinary season packs and explicit episode/range parsing keep their existing semantics.
5. After a series download is both linked to the library and `seeding`/`completed`, the monitor uses actual file coverage instead of its advertised title. A compatible explicit range in an imported filename continues to cover its numbered episodes. Imported release URLs remain deduplicated through the unchanged shared active-status list and are skipped during candidate selection, allowing an unused release to satisfy a missing episode. Before queuing either an episode or a pack, the final transaction rechecks the wanted episode's file presence.
6. The existing pack preference/70% priority policy remains intact. Existing lost links are not reconstructed from historical activity or fuzzy title guesses; repairing old data requires a verified target. Duplicate copies are not automatically deleted.

**Rationale**: This separates a release's advertised scope from observed library coverage without changing download lifecycle statuses, adding a migration, or rewriting in-flight download snapshots. Stable episode IDs prevent the loss at its source; conservative import/resync rules preserve explicit intent without assigning every file of a pack to one episode. Regression tests cover the original special, ordinary episodes, packs/ranges, provider changes, transaction rollback, URL deduplication and files appearing during search.

**Verification**: Permanent regression cases under `backend/internal/` include `importer/episode_test.go`, `matching/episodes_test.go`, `sync/episode_assignment_test.go`, `monitor/imported_coverage_test.go`, and `store/sqlite/episode_test.go`, alongside parser and status-scope tests. The explicit-special flow was also verified through the authenticated API, real workers, local fake tracker/qBittorrent, SQLite, and filesystem in a disposable harness; the ordinary search-to-import smoke flow passed separately.

## ADR-145: Filter the complete library snapshot locally by title and genre
**Date**: 2026-09-14
**Status**: Accepted

**Context**: Library grids needed immediate filtering of existing titles and genres. The global search supports finding and adding external media, while `GET /libraries/{id}/media` already returns every item in the selected library with its stored metadata, including genres.

**Decision**: Derive the visible grid and available genres from the existing complete library response using Vue computed state and shared helpers in `frontend/src/utils/media.ts`. Title matching uses a trimmed, case-insensitive substring of the displayed item title, including partial words. Genre options reuse `parseGenres` for JSON-array and comma-separated metadata, are case-insensitively deduplicated and sorted, and come from the entire library rather than the title-filtered subset. When genres are selected, an item must match both the title query and at least one selected genre. With no genres selected, only the title filter applies, including to items without genre metadata. Filtering preserves the original item order.

Filter state belongs to the current view: switching libraries clears the query and selections, and refreshed genre options prune unavailable selections. Counts report the visible subset of the library total, with a distinct clearable no-match state. `LibraryFilters.vue` provides a neutral secondary input and a non-modal checkbox popup between the library title and path/actions on desktop and below the title on mobile. Escape and outside dismissal restore trigger focus; leaving the controls by keyboard dismisses the popup. Existing background library refreshes continue to supply the underlying snapshot.

**Rationale**: Local derivation makes each keystroke immediate and reuses data the grid already needs, without an additional endpoint, request per keystroke, or persisted preference. This depends on the list endpoint remaining complete: any future pagination must preserve library-wide filtering and genre discovery rather than silently searching only the loaded page. The subdued local control keeps external add-media search visually distinct.

**Verification**: `frontend/src/utils/__tests__/media.test.mjs` covers partial-word/case-insensitive matching, genre parsing and deduplication, and combined title/OR-genre filtering. Desktop and mobile browser checks using disposable-harness fixtures covered selection, clearing, empty results, popup bounds, and keyboard interaction.

## ADR-146: Actor discovery uses provider person identities and TMDB combined credits
**Date**: 2026-09-15
**Status**: Accepted

**Context**: Cast entries on saved-media and external-preview details were display-only, and the persisted credit JSON discarded the provider's person ID. Users needed to open a cast member and browse their movies separately from their series without introducing another media catalogue or guessing that two people with the same name were identical.

**Decision**: Credit JSON now retains optional `source` and `personId` fields; the existing JSON column and optional API fields keep older rows readable. Cast entries route to `GET /discover/person/{source}/{personId}`, which fetches TMDB person details with `combined_credits`, keeps cast credits only, excludes adult/invalid entries, deduplicates by `(mediaType, externalId)`, and returns popularity-first Movies and Series lists as existing `DiscoverItem` objects. The view reuses Discover cards, watched/library identity maps, and the shared Hide in library preference. Counted Movies and Series tabs expose one list at a time while retaining independent bounded 35-card rendering increments.

TMDB IDs are used directly. A TVDB person ID is resolved through `/people/{id}/extended` when its remote IDs contain a numeric TMDB identity; otherwise only the name returned by that TVDB record may be used for an exact TMDB lookup, and only when unique. A TVDB failure never falls back to the client-supplied display name. Legacy credit rows without IDs may use their exact name, plus an unchanged TMDB profile path when available, which disambiguates duplicate names; ambiguous or stale identities return 404 rather than selecting by popularity. Missing TMDB configuration retains the other discover endpoints' empty-success behavior. Cast links are keyboard-focusable and visible as a horizontal strip on mobile; crew remains display-only.

**Rationale**: TMDB combined credits provide both media types in one bounded provider request and map directly to the app's established discover identity and preview flow. Persisting provider person IDs prevents future ambiguity without a database migration, while conservative legacy resolution makes existing rows useful without treating a name as a stable identity. TVDB remains an identity bridge rather than a second incomplete filmography implementation.

**Verification**: Provider and handler tests cover combined-credit decoding, exact legacy resolution, TVDB remote-ID extraction, provider-owned fallback names, stale identities, sanitized provider errors, stored credit identities, adult/unsupported filtering, deduplication, and popularity ordering. Frontend tests cover person routes, tab switching, retained bounded rendering, membership-aware navigation, and outgoing-route races; type-check, lint, production build, and isolated desktop/mobile browser checks cover the generated contract and responsive view.

## ADR-147: Indexer diagnostics log metadata and sanitize rendered errors
**Date**: 2026-09-18
**Status**: Accepted

**Context**: Cardigann search-response previews exposed provider HTML containing account/RSS credentials at DEBUG level. Removing the preview still left a need to diagnose slow requests, unexpected responses, and missing results. Redacting only a request URL was insufficient: Go's HTTP client can repeat a credential-bearing `Location` header inside a nested error, including relative redirect references without an HTTP scheme.

**Decision**:
1. Search diagnostics retain metadata rather than response content. `indexer search response` reports `indexer`, `status`, `duration_ms`, `final_url`, `content_type`, `content_encoding`, `content_length`, and `retry_after`. Timing measures the request call, excluding the engine's subsequent body read and parsing. The final URL comes from the response's request after redirects; synthetic FlareSolverr responses currently leave it empty and do not provide the same header metadata as direct HTTP responses.
2. `indexer search parsed` replaces the separate body/row-matching records. It reports `response_type`, `body_length`, and usable `results` for HTML and JSON; HTML also includes `row_selector` and candidate `rows_found`. These counts describe parser output before service-level quality-profile filtering. A successful HTML search normally emits three summary records (request, response, parsed), with additional per-row diagnostics when extraction fails.
3. Logged URLs mask userinfo, query strings, and fragments; malformed URLs become `[invalid-url]`. Error-text sanitization processes complete Go-quoted URL references before matching HTTP URLs, covering root-relative, path-relative, query-only, protocol-relative, and escaped-quote cases. This applies to request construction/execution errors during login, verification, search, and download fetch, plus FlareSolverr request failures and provider error messages.
4. An error wrapper sanitizes the complete rendered message and unwraps to the original cause. It does not rebuild only the outer `url.Error`, which would leave nested error text exposed and could discard enclosing context. `errors.Is` and `errors.As` retain the original cancellation, deadline, and typed-error chain; logging an explicitly unwrapped original error would bypass this protection.

**Rationale**: Status, timing, size, and row/result counts provide useful diagnostics without trying to scrub arbitrary provider response bodies. Rendering-time redaction covers URLs repeated in nested HTTP errors while preserving error identity and surrounding failure context. Decoding whole quoted references prevents escaped quotes from splitting a credential across matches.

**Limits**: This is targeted URL redaction, not a general secret detector. Hosts and path segments remain visible; path-embedded credentials are a tracked follow-up. Quoted diagnostics containing URL delimiters can be conservatively over-redacted. HTTP client decoding can affect observed content headers/length, and synthetic responses may lack them. Existing log archives and provider credentials are not modified.

**Verification**: `backend/internal/indexer/cardigann/engine_logging_test.go` covers response-body exclusion, diagnostic fields, URL redaction, full error-chain preservation, and local `httptest` redirects with absolute, root-relative, path-relative, and escaped-quote locations. The malformed-redirect cases reproduced the leak before the fix and verify both returned errors and text/JSON warning logs afterward.

## ADR-148: Default-on forced release keywords with optional soft preference
**Date**: 2026-10-18
**Status**: Accepted; partially supersedes ADR-123

**Context**: Soft preferred-release ordering can download an unwanted release when no listed keyword matches. Users need an explicit way to wait for one of their listed releases instead.

**Decision**: Keep the existing comma-separated `preferredRelease` keywords and add per-item `forceRelease`. Migration `0011` defaults the mode on for new and existing items without changing saved keywords. After quality-profile filtering/ranking, force mode keeps only releases matching at least one keyword; disabling it retains ADR-123's stable soft preference. Matching remains case-insensitive substring matching shared with manual-search annotations. Empty/whitespace/comma-only lists never restrict selection. Season-pack preference still selects among eligible results, and existing final input-version checks reject selections made before a settings change.

The auto-download settings modal exposes a default-on “Only matching releases” switch, preserves explicitly saved false values, and carries the mode through the series season-selection step. Its settings body can shrink and scroll independently while the heading, media title, and action footer remain visible on short screens; the shared `BaseModal` is unchanged. PATCH omission preserves the saved mode; responses include false explicitly. Mode changes and their settings activity commit together. Manual searches and explicit manual grabs remain unrestricted overrides, as with quality profiles; the mode only controls automatic grabs and never cancels existing downloads.

**Rationale**: A separate mode preserves the useful soft behavior while making strict waiting the default. Reusing the current keyword list and profile-ranked selection pipeline avoids a competing matching or ranking policy.

**Verification**: Regression tests cover hard/soft selection for movies and series, profile-ranked ordering, empty keywords, stale-selection suppression, API false/omitted values, transactional activity rollback, migration defaults/constraints/downgrades, restart persistence, and the series settings flow. A structural frontend regression protects the scroll-body/non-shrinking header-footer layout; disposable browser checks verify actual bounds, scrolling, Save/Next, and Cancel on desktop, tablet, portrait mobile, and 667×375 / 568×320 landscape viewports with and without profiles. Fake tracker/qBittorrent checks verify strict no-match waiting, soft fallback, and the built-binary search-to-import smoke flow.

## ADR-149: Canonical release keywords and private saved-name suggestions
**Date**: 2026-10-19
**Status**: Accepted; extends ADR-148

**Context**: Release filters already match title substrings without regard to case, but repeated manual entry is error-prone and the force switch is irrelevant when its list is empty. Users need previously used keyword suggestions without leaking another account's input or treating unfinished typing as a saved preference.

**Decision**: Canonicalize comma-separated keywords to lowercase, trim entries, and retain only the first occurrence of each name. The shared `fileparse.ParseReleaseKeywords` parser drives persistence, hard/soft filters, and search annotations. The input lowercases text immediately while retaining its selection; the mode switch and explanation are hidden when no non-empty keywords remain, without resetting the saved force mode.

Migration `0012` adds `release_keywords`, keyed by `(user_id, keyword)` with case-insensitive uniqueness and a cascading user foreign key. Successful media-settings PATCH transactions remember the acting user's names together with the settings and required activity; any failure rolls everything back. History survives clearing a list or deleting media, but disappears with the user. No history is inferred from old shared media lists because their personal attribution is unknown; saving a list collects it. Names longer than 256 characters remain valid free-form filters but are not autocomplete entries.

`GET /release-keywords?prefix=...` derives the owner from authentication and returns at most ten lowercase literal-prefix matches. It is available to ordinary authenticated users, never accepts another user's ID, and escapes SQL wildcard characters. `ReleaseKeywordsInput` debounces requests, aborts outdated work, rejects late responses, and keeps manual input usable on failure. Its inline list follows the comma token at the caret, omits names selected elsewhere, and supports keyboard/pointer/touch selection. The modal passes its actual scroll-body element so the list can reserve space for the input and gap, refit on resize, and reveal the input/list together without moving the fixed footer. Arrow keys consume native cursor movement even during debounce or pending requests, preserving the active token.

**Rationale**: Server-backed personal history survives browser changes while avoiding cross-user disclosure. Persisting only committed settings captures actual prior use rather than speculative keystrokes. Keeping suggestions independent of media rows preserves useful vocabulary when a title is removed.

**Verification**: Backend regressions cover mixed-case canonicalization and matching, private bounded literal-prefix queries, constraints and user cascades, settings/activity rollback, migration upgrade/downgrade, and restart persistence. Frontend regressions cover comma-token replacement, immediate lowercase/caret preservation, empty-field mode visibility, debounce/abort/stale responses, popup sizing/resizing, observer cleanup, and arrows before and during requests. Disposable browser checks exercise keyboard, pointer and touch selection, cross-item history, non-admin isolation, cancelled edits, final series confirmation, and desktop/sidebar-visible tablet/mobile layouts. Eight matching suggestions remain navigable with the input and footer visible at 667×375 and 568×320; an intercepted delayed response verifies that native ArrowUp/ArrowDown do not move the active caret or switch tokens. The production build and fake-backed built-binary search-to-import smoke flow also pass.

## ADR-150: Floating fuzzy autocomplete independent of modal layout
**Date**: 2026-10-19
**Status**: Accepted; partially supersedes ADR-149's prefix query and inline popup

**Context**: Inline suggestions, transient loading text, and automatic ancestor scrolling made the centered modal jump during typing and fetch completion. Even a fitted inline list changed the form's size. Prefix-only matching also made previously saved names hard to find from partial or mistyped input.

**Decision**: Render a fixed popup through `Teleport` to `body`, anchored to the input and constrained to the visual viewport. Four fixed-height rows form the normal maximum; additional matches scroll inside the popup, with less height when the viewport requires it. Resize/scroll listeners and observers reposition or hide the overlay without scrolling the modal. Keep stale rows visible but disabled during debounce/fetch, replace results atomically, and put loading/error/empty states inside the overlay rather than the form. The empty field's mode controls remain invisible, inert, and aria-hidden while retaining their layout space, so the first typed character does not resize the modal.

Saved-name queries remain private and bounded to ten returned matches, but rank exact, prefix, substring, ordered-subsequence, and single-edit/adjacent-transposition matches (typo tolerance starts at three characters). Stream the user's vocabulary and maintain only the best ten candidates; a pre-ranking SQL limit would miss fuzzy matches. Keep the existing `prefix` query parameter as the typed-token input. No schema or dependency changes are needed.

Fuzzy matching applies only to suggestions. Force/preferred eligibility still uses the saved case-insensitive title-substring list; typing a typo does not silently authorize another release unless the user explicitly selects its suggested name.

**Rationale**: Overlay geometry and stable form slots separate asynchronous UI state from form layout, eliminating the source of jumping instead of masking it with animations. A small linear-time saved-name scorer supports useful shorthand and common mistakes without changing media identity or download policy.

**Verification**: Regressions cover fuzzy ranking/recall before limiting, private history, and unchanged strict release eligibility; frontend tests protect Teleport/out-of-flow status markup, stable pending rows, disabled stale selection, popup scrolling, viewport placement, and listener cleanup. Browser measurements verify unchanged modal bounds and scroll position across first input, debounce, delayed response, empty/error results, and fuzzy results on desktop, sidebar-visible tablet, portrait mobile, and short landscape layouts. A four-row popup scrolls through eight choices; native keyboard and touch selection still replace the correct comma token and save canonical names. The uncached backend suite, frontend suite, both linters, type-check, and generated-API/embedded-frontend production build pass.

## ADR-151: Separate non-publishing backend pull-request verification
**Date**: 2026-10-21
**Status**: Accepted; extends ADR-139; trigger policy amended 2026-10-21

**Context**: Tag-triggered release packaging does not run the backend regression suite, lint, or full search-to-import flow. Incremental backend refactoring needs feedback before merge without coupling verification to publishing or real media integrations. Generated API code and embedded frontend assets are ignored, so a clean checkout also needs the existing preparation sequence before whole-backend tests can compile.

**Decision**:

1. Run [Backend checks](../.github/workflows/backend-checks.yml) as a separate single-job Linux workflow for pushes filtered to `main`, `pull_request`, and `workflow_dispatch`. Retain PR/manual checks while automatically checking small direct-main changes. Other branch pushes and tag pushes do not trigger it by themselves. Give it read-only repository permissions, disable persisted checkout credentials, and supply no live integration keys. Manual dispatch requires the workflow file on the default branch.
2. Select Go from `backend/go.mod` and Node.js 24. Run root `make tools`, frontend `npm ci`, and root `make build` in order. Install golangci-lint v1.64.8 separately from source with the selected Go toolchain, preserving the current six default linters rather than changing policy or relying on an older prebuilt compiler.
3. Run uncached whole-backend tests and backend lint, then reuse the built application's absolute path with `make harness-ci`, a unique instance ID, and both HTTP fakes from ADR-139. Do not add another client, harness, or application test mode. Bound job/step execution and always attempt final instance teardown.
4. Do not upload raw harness artifacts. Manifests/databases contain disposable credentials; failed instances remain on ephemeral runner storage for diagnosis, not as durable artifacts. Any future export needs an explicitly reviewed, redacted log-only selection.
5. Keep release automation and repository settings unchanged. The job includes frontend type-check/build, not frontend tests/lint, and does not itself require a passing status before merge or a release. A green run does not replace affected documentation updates or targeted race/browser/feature checks.

**Rationale**: Reusing the existing build and fake-backed integration path verifies real application composition while keeping feedback independent from release permissions and live providers. A narrow first gate protects later refactoring without silently changing runtime contracts or lint policy.

**Trigger-policy amendment (2026-10-21)**: Extend the original PR/manual-only policy to automatic main-push checks so small, safe changes do not need a PR solely to obtain CI feedback. Only event selection changes; job commands, permissions, fake integrations, cleanup, and release behavior are unchanged.

**Limitations**: Air's existing `@latest` install remains unpinned. The linter pin is verified with the current Go/project snapshot, not guaranteed to support future Go changes. Normal smoke/teardown does not establish behavior under forced runner termination or an in-flight shutdown. Frontend test/lint automation, branch protection, release gating, and sanitized artifact export require separate work. Operational coverage is documented in [HARNESS.md](HARNESS.md#backend-pull-request-checks).

**Verification**: Clean-copy setup/build, the full uncached backend suite, separately installed lint (including an isolated-cache rerun), and the built-binary smoke passed locally. Controlled smoke failure and a local SIGINT simulation both failed as expected and left no live harness sessions after the workflow cleanup; absent-instance/absent-checkout cleanup and actionlint/shell syntax checks also passed. The [initial hosted PR run](https://github.com/sumia01/media-gate/actions/runs/39606922913) passed setup, generation/build, backend tests/lint, fake-backed smoke, and cleanup for workflow commit `903db5e`. That run is historical evidence for that commit; later commits, including main pushes, must pass their own checks.

**Main-push amendment checks (2026-10-21)**: A fresh `go test -count=1 ./...` passed 1,303 tests across 46 packages, and `scripts/lint-all.sh` passed both backend and frontend lint. Actionlint, shell syntax, event-filter assertions, and before/after structural comparison confirm main-only push selection with PR/manual events and all jobs preserved. Documentation references/anchors and whitespace checks also pass. These local results do not substitute for checking the automatically triggered run on the published commit.

## ADR-152: Active-job-only queue shutdown and owned status snapshots
**Date**: 2026-10-21
**Status**: Accepted; refines ADR-011/017; separate from worker.Loop characterization in ADR-115

**Context**: The library queue's Stop only signaled its worker, despite application shutdown closing the bus/database next. A bounded enqueue send held the same mutex the worker needed to advance, allowing saturation or automatic sync-to-match submission to deadlock. Active job pointers escaped their lock into API conversion. The user chose to finish only active work, reject submissions during shutdown, and keep the solution small rather than introduce durable scheduling or new infrastructure.

**Decision**:

1. Retain one worker, the existing buffered channel (100 waiting jobs in server wiring), mutex, injected services/store, and event bus. Closing admission and claiming a job share the mutex. Receiving a pending job is not a claim; if shutdown wins first, the job must not execute. Lifecycle calls are idempotent; a stopped queue cannot restart.
2. `BeginShutdown` closes admission, signals the worker, and discards all unclaimed waiting jobs. The server calls it before HTTP drain so late in-flight requests and automatic follow-ups are rejected throughout shutdown. The existing later `Stop` waits for active work, its history write attempt, and final event publications before bus/database teardown. It does not cancel active work, drain waiting jobs, add a timeout, or fabricate terminal records for discarded jobs. Pending jobs remain in memory and require resubmission after restart. Existing external forced-termination limits still apply.
3. `Enqueue` attempts a non-blocking capacity send under the admission lock and returns `ErrFull`/`ErrStopped` when rejected. Only accepted jobs enter the map and advance the ID sequence. Duplicate type/library checks remain intact. Automatic matching after sync uses the same admission path: it can be skipped when full/stopping, with existing debug diagnostics, not retried or moved to another queue.
4. Accepted and listed jobs are caller-owned snapshots, including copies of progress and timestamp pointers. Keep active/history collection serialized with completion so this fix does not introduce duplicate/missing transition rows. Completed/failed history retention and ID continuation from SQLite remain unchanged. Persistence failures keep their existing logged best-effort behavior; waiting for an attempt does not guarantee a successful write.
5. Sync/match endpoints return safe HTTP 503 error bodies for temporary full/stopping admission failures. Preserve 202 acceptance, 404 missing libraries, and 409 duplicate jobs. Frontend triggers retain the full API result; the library page checks response status and displays rejection messages in its existing error banner, with generic fallbacks for empty errors/network failures. A new attempt clears the banner, and request/route guards reject late outgoing errors. Status refresh remains best-effort: its failure must not misreport an already accepted submission as rejected. Update authoritative OpenAPI and regenerate both Go/TypeScript contracts; no new endpoint, status enum, schema migration, provider, dependency, UI redesign, or automatic retry infrastructure is required.

**Rationale**: A small admission/completion split fixes the actual application shutdown ordering without holding an application shutdown goroutine on active work before HTTP acceptance closes. A single mutex gives shutdown versus job-start a clear ordering; explicit overload errors avoid hidden waits and growing memory. Small deep copies remove shared mutable ownership without exposing synchronization to API callers. No general task framework or broad dependency-interface refactor is needed.

**Verification**: Focused queue tests cover active/history gates, repeated/concurrent Stop, stopping before start, received-but-unclaimed work, racing admission, full-queue rejection without leaked reservations, normal/saturated automatic matching, nested snapshot independence, concurrent JSON consumers, and real SQLite history before bus drain/database close/reopen. HTTP response tables cover both operations and existing 202/409/404 plus new 503 cases.

Fresh full backend tests (1,331 across 46 packages), frontend tests (96), both linters, regenerated API contracts, frontend type-check, and the embedded production build passed locally. Worker/queue/API race tests passed, with additional worker/queue runs at GOMAXPROCS 1/2/8 and shuffled order. Every Go test invocation used `-count=1`. Six isolated source-overlay faults (early stop return, missing completion signal, execution after shutdown, blocking capacity send, and shared enqueue/list pointers) each failed with the intended diagnostics before a three-second global timeout; production source was not modified by those checks. Failure cleanup releases a capacity-blocked test sender rather than waiting on its mutex.

The built binary passed the fake tracker/qBittorrent smoke. A separate single-SIGTERM harness check observed an active sync and two waiting jobs, then verified all 1,000 synthetic items and the active terminal record completed after shutdown began, while waiting/follow-up jobs did not execute or acquire terminal history. Both instances were stopped and artifacts retained. An initial session-wide teardown attempt force-quit the active job because of pre-existing direct-plus-supervisor signal delivery; it is retained as a failed check, not counted as graceful-shutdown proof. That harness limitation is documented separately and not fixed by this queue change. See [queue shutdown verification](HARNESS.md#queue-shutdown-verification). These local checks do not establish live-provider, deployment, or forced-termination durability coverage; hosted CI is evaluated separately for the published commit.

The frontend review correction adds 20 tests using the actual composable, library view/error banner, Vue lifecycle and API client: full/stopping/duplicate/missing-library errors, empty/network fallbacks, successful/full-rematch submissions, accepted-job refresh failure, retries, superseded requests and route changes. A fresh built-binary fake harness verified visible Sync/Match rejections at desktop, sidebar-visible tablet, mobile and short landscape sizes, with inputs/actions visible and no horizontal overflow or JavaScript exceptions. A network failure followed by a real 202 retry clears the banner; fake-backed search-to-import smoke also passed on that build. The test instance was stopped and artifacts retained.

**Pre-publication recheck (2026-10-21)**: After the review correction, the full `go test -count=1 ./...` suite passed again (1,331 tests across 46 packages). Root `scripts/lint-all.sh` passed both backend and frontend lint, and frontend `npm test` passed all 96 tests. The reviewed scope remains queue lifecycle/API/error-feedback code, regression tests, and affected documentation; no new persistence, migration, dependency, harness signaling, or power-loss recovery changes are included.

## ADR-153: Own media-settings mutations in the media service
**Date**: 2026-10-22
**Status**: Accepted; structural extraction preserving ADR-133/137/140/142/149

**Context**: `UpdateMediaItem` combined generated HTTP types with profile validation, settings and monitoring writes, private keyword history, requester attribution, activity, and post-commit effects. These workflows need direct service tests and reuse without importing the generated API package. The first B03 batch extracted only this operation; the user subsequently approved the remaining standalone season/episode workflows as a second batch.

**Decision**:

1. Extend the existing `media.Service` with `UpdateMediaItem(userID, itemID, UpdateInput)`. Reuse its Store, sync service, and actor validation; do not add another service, client, queue, or dependency-interface layer. The operation accepts domain inputs and returns a store model or the existing errors, with a service-owned missing-profile sentinel for the distinct HTTP 404 mapping.
2. Keep actor validation, a fresh parent/deletion check, profile validation, canonical keyword history, parent settings, bulk seasons then episodes, final-state requester attribution, and bounded correlated activity in one transaction-bound Store. Nil inputs remain omitted; explicit false/empty values retain their effects, including recalculation for present empty monitor lists. No-op saves still validate the actor and retain the existing persistence/timestamp behavior without inventing history.
3. After successful commit, retain best-effort status recalculation and item reload, then publish requester attribution followed by activity invalidation through the existing sync service. A transaction failure publishes nothing. Recalculation/reload failures must not turn a committed save into a rejected mutation; response-enrichment reads keep their existing handler behavior.
4. Keep authentication-context extraction, generated-input conversion, error-to-HTTP mapping, metadata/ratings/requester enrichment, and response conversion in the handler. Preserve OpenAPI, authorization, schema, UI, cancellation, and event contracts. Do not bundle matching decomposition or monitoring-rule consolidation into B03; the first batch left standalone season/episode extraction for separate approval.
5. In the separately approved second batch, add `media.Service.UpdateSeasonMonitor` and `UpdateEpisodeMonitor`, reusing the existing sync input types and actor validator. Each retains its own transaction and fresh parent touch. A same-value season save still clears that season's episode overrides; an episode save only upserts the selected override. Preserve final-state attribution/activity, actor validation for no-ops, parent monitoring gates, and deletion claims. Both retain best-effort post-commit recalculation followed by request/activity hints, using their transaction's parent snapshot without adding the whole-item operation's reload. A shared service-local recalculation helper preserves the existing warning and error policy, not a generic mutation framework.

**Rationale**: One explicit application operation owns the commit boundary and its post-commit effects, while the HTTP layer remains an adapter. Moving the existing sequence without redesigning its rules makes transaction behavior testable independently and limits the risk of a broad media refactor.

**First-batch verification**: Direct SQLite-backed service tests and existing HTTP regressions cover combined mutations, final bulk state, shared activity operation IDs, actor/profile/deletion checks, no-ops, fresh reads, override removal, optional inputs, rollback, and best-effort post-commit failures. Keyword, attribution, first/second activity append, and late transaction-return faults leave domain/history/keyword state unchanged and publish nothing. An initial test-fixture assumption about the default-on future-season setting was corrected explicitly; no production behavior was changed to satisfy it.

Fresh `go test -count=1 ./...` passed 1,361 tests across 46 packages; focused normal and race runs of media/API/sync passed 265 tests. Backend lint and `make build` passed, including generation, frontend type-check/build, embedding, and binary compilation. The built-binary disposable instance passed fake tracker/qBittorrent search-to-import smoke and authenticated admin/ordinary-user checks for saved profile/keywords/explicit false, requester/activity correlation, no-op saves, distinct missing-item/profile 404s, private keyword suggestions, and request/activity SSE hints. An API-seeded series verified final mixed bulk state, season-reset-before-episode-override ordering, omitted/empty inputs, and parent-disable override clearing without erasing request history. The instance was stopped with artifacts retained. A normalized source comparison confirms the extracted transaction matches the original sequence and standalone season/episode handlers are unchanged. The [harness checklist](HARNESS.md#media-settings-mutation-verification) distinguishes these checks from ordinary smoke. No frontend tests/browser checks, hosted CI, live providers, publication, or deployment are claimed for this backend-only batch.

**Second-batch verification (2026-10-22)**: Exported-service SQLite tests cover standalone create/update results, season-only override clearing, sibling preservation, attribution/activity and event ordering, no-op parent touches, changed-status recalculation, live actor/deletion checks, fresh parent reads and parent-off gating, rollback on child/parent/override/attribution/activity/late transaction failures, and best-effort recalculation. Existing HTTP assertions remain; additional handler cases protect deleted-actor/deletion errors and exact missing-item mappings. Normalized comparisons show both extracted transaction sequences and their post-commit effects match the original after input/receiver renaming; the first-batch whole-item HTTP method is unchanged.

The fresh full uncached suite passed 1,398 tests across 46 packages, focused media/API/sync tests passed 302, and race tests including the monitor package passed 456. Backend lint and `make build` passed. The full suite initially exposed a monitor-freshness test fixture passing a nil media service; explicit fixture wiring fixed it without a production fallback or weakened assertion. A fresh built-binary fake-only instance passed search-to-import smoke and standalone ordinary-user season/episode PUT checks for create/update, exact 401/404 responses, same-value season clearing of true/false overrides, sibling preservation, no-op history with fresh parent timestamps, parent-off attribution gating, actor/activity, and SSE hints. First-batch PATCH/privacy/bulk-monitoring checks were also rerun on this build. Final artifacts and stop status are recorded in the plan; no frontend regression/browser, live-provider, hosted-CI, publication, or deployment result is claimed.

**Behavior review and pre-publication recheck (2026-10-22)**: The original handlers, restored only through an external Go source overlay, and the refactored handlers passed the same 305 API/monitor tests, including the new HTTP characterization assertions. All three transaction bodies, helpers, and post-commit sequences match after mechanical input/error/receiver renaming; unrelated media handlers are unchanged. Subsequent read-only review found no actionable introduced bugs. For the authorized publication, a fresh exact `go test -count=1 ./...` passed all 1,398 tests across 46 packages and root `scripts/lint-all.sh` passed both linters (99 frontend files). README/harness commands now include monitor-freshness integration, and AGENTS.md records the service boundary. No user-facing feature, API/schema/UI, dependency, or cancellation change is introduced. Build, targeted race, and fake-harness results above remain the implementation verification; hosted checks must validate the exact pushed commit separately.

## ADR-154: Independent Plex and Jellyfin library refresh
**Date**: 2026-10-23
**Status**: Accepted; extends ADR-108/122

**Context**: Jellyfin should receive the same import/deletion scans as Plex, with equivalent settings and the ability to disable either integration without deleting its configuration.

**Decision**:

1. Add `integration/jellyfin.Client` and a lazy, settings-invalidated `Provider`, using the injected HTTP client. Authenticate with `Authorization: MediaBrowser Token="…"`, list movie/TV virtual folders via `GET /Library/VirtualFolders`, and refresh one folder's item ID via `POST /Items/{id}/Refresh`. Preserve URL base paths, validate UUIDs before constructing refresh paths, request recursive/default scans without replacing all metadata/images, and exclude raw responses/transport URLs from errors. Current Jellyfin recurses automatically; `recursive=true` also supports older releases.
2. Store `jellyfin_url`, encrypted/sensitive `jellyfin_api_key`, and `jellyfin:mapping:{libraryID}` alongside the existing Plex settings. No schema migration is needed. Keep mapping keys out of the general settings response and mask secrets. Share type/path matching in `integration/mediaserver`; accept both `series` and legacy `tv` for TV libraries. Auto-matches are suggestions until saved; an explicitly saved empty mapping remains unmapped.
3. Extract the existing Plex event consumer into `mediarefresh.Service`, with one independently configured instance per server. Preserve import/item/subtitle/download deletion events, per-library 3s debouncing, and three retries after the initial attempt (2s/4s/8s). Do not create another worker/queue or alter import producers. Only saved nonempty mappings trigger automatic scans; whole-library deletion remains outside this policy.
4. Add `plex_refresh_enabled` (unset means true, preserving upgrades) and `jellyfin_refresh_enabled` (unset means false). Explicit false survives settings JSON round trips. Check enablement before scheduling, after debounce, and before every attempt; settings-read errors fail closed. Disabled manual refresh returns 409. Already-issued HTTP requests are not recalled; disabled events are not durably replayed. Re-enabling uses preserved mappings for future events, and a manual scan can catch up.
5. Under Libraries, replace Media Server with **Plex server settings** and **Jellyfin server**. A keyed shared Vue component gives each page the same connection test/save/disconnect, library mapping, and manual scan controls, plus an immediately persisted top-level refresh switch. Toggle saves send only that server's boolean, preserving unsaved connection drafts and the other integration. Display HTTP/network errors, keep failed toggles at their saved value, and persist empty mapping selections. Disconnect clears credentials and disables refresh while retaining mappings.
6. Keep media-server configuration/settings endpoints admin-only. Real generated-router tests exposed a pre-existing capitalization mismatch: strict middleware receives Go names such as `ListSettings`, but `adminOnlyOps` uses spec IDs such as `listSettings`. Normalize the initial character before lookup, keeping ordinary-user media/request operations outside the privileged set.
7. The review found that activating the existing privilege list also blocked data used by ordinary-user request/search controls. Permit authenticated `GET /media-profiles` (non-sensitive selection criteria), and add `GET /indexers/options`, projecting only enabled IDs/names directly from Store without resolving integration credentials through the configuration service. Keep full indexer configuration, profile mutations, and all settings endpoints admin-only. Search dialogs use this options endpoint, and media details retain the saved profile ID when launching searches.
8. Hide the global auto-subtitle toggle from non-admin media-detail views and skip their settings reads. Admin views distinguish unavailable settings from false, disable the control during requests, and update its value only after a successful save. Failed reads offer retry; failed saves preserve the prior displayed value and show an error.
9. Abort and invalidate mapping loads when saving a connection, disconnecting, starting another reload, or unmounting. Guard success, error, and completion against the request generation so late responses cannot restore old-server IDs, erase current errors, or clear a newer loading indicator—even if the transport ignores abort.

**Authentication correction (2026-10-23, v0.50.1)**: v0.50.0 initially sent the legacy `X-Emby-Token` header. A user-authorized, read-only check against a server with `EnableLegacyAuthorization=false` returned 401 for that header and 200 for `Authorization: MediaBrowser Token="…"` using the same valid API key. Switch the shared request method to the supported Authorization header for testing, discovery, and refresh. No server configuration change, fallback to query-string credentials, or key replacement is required. Update fake protocol checks to require Authorization and reject legacy-only authentication, including incorrect keys; no live refresh or configuration mutation is part of diagnosis.

The corrected built binary's unsaved-credential connection test also succeeded against that server using read-only discovery; the live key was not saved in the disposable instance. Focused and full uncached backend tests (1,453 tests across 48 packages), both linters, and `make build` passed. A separate Authorization-only fake verified saved/unsaved key tests, wrong-key rejection, listing, mappings, manual refresh, and a debounced import refresh after fake tracker/qBittorrent smoke. Live checks did not trigger a scan or modify server settings; all refresh tests used the fake.

**Patch-release recheck (2026-10-23, v0.50.1)**: Before publication, a fresh `go test -count=1 ./...` passed all 1,453 backend tests across 48 packages, and root `scripts/lint-all.sh` passed both linters (101 frontend files). Documentation records the upgrade version and the Authorization-only protocol guard. This is an authentication compatibility fix with no API/schema changes; hosted checks and release packaging are verified separately against the pushed commit/tag.

**Review-correction verification**: Real-router SQLite tests verify authenticated profile/option reads, anonymous 401, enabled-only ID/name responses, and retained management/settings 403s. Actual Vue-component tests cover safe indexer selection and retained profile IDs, non-admin settings-request suppression, admin load/save failure recovery, and deferred mapping success/error/completion across both servers, disconnect, and unmount. The full uncached backend suite passed 1,453 tests across 48 packages; the targeted API/mediarefresh/Jellyfin race suite passed 169; all 116 frontend regressions, type-check, both linters, and the generated/embedded build passed. A fresh built-binary fake-backed harness confirmed ordinary-user profile/indexer choices and search profile IDs using a matched-item browser fixture, zero media-detail settings requests for ordinary users, admin unavailable/retry and HTTP/network save-error behavior, and delayed old-server responses followed by saving the new mappings for both Plex and Jellyfin. Subtitle controls remained reachable without horizontal overflow at 1440×1000, sidebar-visible 1024×768, 390×844, and 667×375. The subsequent fake tracker/qBittorrent smoke passed and each newly mapped media server received exactly one import scan.

**Verification**: Protocol tests cover header auth, base paths, movie/TV normalization, invalid IDs, safe failures, and provider invalidation. Settings/API tests cover encryption/masking, draft/saved credentials, upgrade defaults, explicit false, independent flags, mappings/unmapping, blocked scans, and real anonymous/non-admin/admin routing. Shared-consumer tests preserve all four event paths and debouncing and add disabled pending/retry work and Jellyfin import isolation. Frontend tests use the actual SFC setup and API client for independent toggles, drafts, reloads, HTTP/network failure recovery, unmapping, masked credentials, and refresh feedback. See [harness verification](HARNESS.md#media-server-refresh-verification) for fake-backed runtime and responsive browser checks.

**Initial implementation results (before the review corrections above)**: The full uncached backend suite, targeted mediarefresh/Jellyfin/API race suite, all 102 frontend regressions, type-check, both linters, and `make build` passed. A fresh built-binary instance passed fake tracker/qBittorrent search-to-import smoke and sent exactly one import scan to each fake media server. Disabling Jellyfin before imported-file deletion suppressed its scan while Plex refreshed; re-enabling retained its mapping. Real built-binary HTTP checks returned anonymous 401 and ordinary-user 403 for settings/media-server routes while ordinary library reads remained available. Both tabs were checked at 1440×1000, 820×900, 390×844, and 667×375; a 1024×768 sidebar-visible check also verified persisted toggles, masked-key connection testing, disabled manual controls, and network/502 feedback followed by successful retries. Controls remained reachable without horizontal overflow or JavaScript exceptions. An initial Air/Vite smoke was interrupted by a concurrent build/restart; its artifacts were retained and the fresh built-binary run above is the passing smoke. No live homelab server was used.

**Pre-publication recheck (2026-10-23, v0.50.0)**: A fresh `go test -count=1 ./...` passed all 1,453 backend tests across 48 packages. Root `scripts/lint-all.sh` passed both linters, including 101 frontend files. README, roadmap, feature summary, harness guidance, and repository guardrails were reviewed against the final implementation and review corrections. The build, frontend, race, and fake-backed browser/runtime checks above remain the implementation verification; hosted CI and release publication must be checked against the exact pushed commit/tag separately.

## ADR-155: Cursor-paged Watched reuses Discover's infinite scroll
**Date**: 2026-11-13
**Status**: Accepted

**Context**: Watched fetched and rendered the complete visible list at once, including poster-recovery lookups for every legacy entry. Discover already shares an intersection observer, append/deduplication, retry, and unmount/stale-response lifecycle through `usePagedDiscover`. Plain offset pages would skip unseen rows when an already-loaded watched entry is removed.

**Decision**:
1. Add optional `limit` (1–100) and opaque `before` query parameters to `GET /watched`. A paged response supplies `hasMore` and, only when another page exists, `nextCursor`. `before` requires `limit`. No-limit reads retain the complete list and existing response shape for watched badges; this is not a global switch to a truncated badge list.
2. The watched service resolves current shared/per-user mode, and Store applies that scope before SQL limiting. Fetch one extra row to determine continuation; do not load/count the complete list for each page. Cursors contain the exclusive `(watchedAt, id)` position in descending order, so ties are deterministic and deleting the anchor does not break continuation. Undated legacy rows use zero-time ordering with the same ID tie-breaker. Strict bounded cursor decoding rejects malformed, unsupported and incomplete values with HTTP 400. No schema migration or watched mutation is required for paging.
3. Watched adapts cursor pages to the existing `usePagedDiscover` interface, uses 30 records per request, and reuses `DiscoverResultsStatus`. Append keeps existing cards mounted and retains scroll position. The shared status accepts a local-list empty message instead of suggesting a TMDB key. TMDB's default 500-page cap remains; local Watched explicitly opts out through the shared pager's `maxPages` option.
4. Native lazy image loading and poster recovery operate only on loaded pages. Successful unmark hides that exact provider/media-type identity locally without restarting paging; failed HTTP/network removal retains the card and exposes an error. The shared observer rearms after local removals/appends, and late page/removal completions cannot update a departed view.

**Verification**: Focused Store/service/router regressions exercise shared/private scopes, tie order, deleted cursor anchors, undated legacy rows, unchanged unpaged badge reads, anonymous access and invalid parameters. Actual Watched SFC tests use the real shared pager/status/API client for loaded-page-only rendering/repair, observer/manual loading, retry, duplicate-trigger admission, stable cards, removal and unmount. Shared pager regressions preserve Discover's cap and allow local continuation beyond 500 pages. The full uncached backend suite (1,457 tests), frontend suite (131), affected watched/SQLite/API race suite (251), both linters, type-check and generated/embedded build pass; the build retains the existing bundle-size warning.

A fake-only built-binary harness created 85 synthetic watched entries and verified full shared reads, 80/5 private-user scopes, anonymous 401 and invalid-limit 400 through the real API. Browser reads started at 30 cards and deferred the unloaded legacy poster lookup. After removing a visible title and the cursor anchor, subsequent pages rendered all 83 remaining records in exactly the full-list order without duplicates. Injected removal/append/initial failures retained cards or exposed Retry rather than an empty success; retry reused the cursor, preserved a mounted card and a 300px scroll position. Navigation aborted a held real page response with no late cards on Downloads. Manual loading without IntersectionObserver fetched three pages; an underfilled 1440×3500 viewport automatically appended a second page without scrolling. Desktop 1440×1000, sidebar-visible 1024×768, mobile 390×844 and 667×375 checks loaded 30→60 cards without horizontal overflow and kept native lazy images. Fake tracker/qBittorrent smoke passed, the instance was stopped and artifacts retained. An initial tall-viewport check incorrectly expected all 83 records automatically; measured bounds showed that 60 already filled it, so the expectation was corrected without changing application code. See [harness checks](HARNESS.md#watched-lazy-load-verification). No production access, publication or deployment was part of this feature verification.

**Pre-publication recheck (2026-11-13, v0.51.0)**: Review found no verified defect requiring another implementation change. A fresh full `go test -count=1 ./...` passed 1,457 backend tests across 48 packages; all 131 frontend tests, type-check and root `scripts/lint-all.sh` passed again. A separate timestamp-cursor JSON round-trip probe passed for UTC and positive/negative/non-hour timezone offsets. The build, race, smoke and responsive-browser checks above remain the implementation verification; hosted CI/release completion and production deployment are separate from these local results.

## ADR-156: On-demand nCore NFO inspection
**Date**: 2026-12-01
**Status**: Accepted

**Context**: Release titles cannot reliably distinguish audio tracks from bundled subtitles. A live read-only check found that the nCore UI fetches its NFO separately from the torrent and that releases use both MediaInfo and compact, sometimes ASCII-framed text.

**Decision**:

1. Advertise a tracker ID only for results from an enabled nCore indexer whose details link matches its configured tracker. Allow authenticated users to look up the NFO by indexer ID and validated numeric torrent ID.
2. Reuse the Cardigann session for the fixed `ajax.php?action=nfo` metadata GET. Bound the response, extract plain text from the `pre` block, and never follow the metadata response's redirects. An explicit session-expiration response permits one login and retry. Return safe errors without including upstream bodies.
3. Recognize audio, subtitle and explicit forced labels in MediaInfo and compact entries. Ignore sample metadata and prose about separately available subtitles. Preserve explicit episode headings across their MediaInfo `General` section, and keep episode entries separate from release-level or unassigned data. Missing or unrecognized languages remain unknown. The NFO describes what the uploader reported; it does not establish episode coverage for an entire pack.
4. Make the search-result viewer lazy and read-only. Display the summary and expandable plain text together and cancel outstanding reads on dismissal, including requests waiting for the shared indexer session. Move keyboard focus to the persistent Close control during retry. Leave quality profiles, download decisions and the import path independent of the viewer.

**Verification**: The full uncached backend and frontend suites, affected race tests, both linters, and the generated/embedded build passed. A disposable browser instance verified lazy loading, retry, unavailable NFOs, escaped original text, focus return, and dialog bounds at 1440×1000, 1024×768, 390×844 and 667×375. No fake torrent was retrieved during inspection; the separate fake tracker/qBittorrent smoke passed. See [nCore NFO viewer verification](HARNESS.md#ncore-nfo-viewer-verification).

A separate opt-in live read exercised the implemented fetcher and parser: the two sampled Vikings AXIOME S04/S05 NFOs reported English audio and Hungarian subtitles at release scope; the sampled S06 NTb NFO produced 20 explicit episode entries. The live probe did not fetch any torrent files.

**Review regression checks**: Parser tests cover explicit absence, separately available subtitles, non-forced qualifiers, episode headings, and sample files. The indexer cancellation test holds the active session while canceling a waiting NFO read. In Chromium, Escape during a held keyboard retry aborted the NFO request, preserved the search results, and returned focus to the release trigger at all four viewport sizes. The built-binary smoke passed, and the three live NFOs returned the same summaries after the parser corrections.

**Pre-publication recheck (2026-12-01, v0.52.0)**: The full uncached backend suite passed (1,470 tests across 48 packages), and both linters passed through `scripts/lint-all.sh`.

**Parser refinement**: Compact audio lists accept language-first continuation rows and known codec layouts. Normalize decorated English and Hungarian track headings while keeping the returned NFO intact. Read parallel audio language cells only when their headings establish the same track type; associate subtitle type cells with languages only when the columns align. Emit separate full and forced entries when both are stated. A forced qualifier without a clear full entry does not establish a full subtitle. Source-only and ambiguous external references do not establish bundled tracks.

Replaying the same 40 read-only NFO samples (20 movies and 20 series) raised summaries containing both audio and subtitles from 16 to 23 and reduced completely unparsed summaries from 15 to 5. This is coverage on the development sample, not a population-wide accuracy estimate. Regression tests use synthetic track layouts and negatives for prose, mixed columns, and unavailable tracks; no live NFO payloads are committed.

**Dated-sample refinement**: Ignore unmarked subtitle cells and resolve checked cells by their explicit track labels or aligned table headers. Recognize Dolby TrueHD within declared audio fields. An extensionless, filename-style heading can scope the adjacent `General` block when it identifies exactly one episode; ranges, prose, and detached names do not establish episode scope.

An offline replay of 160 separate NFOs from three upload-age groups corrected both observed unchecked English forced entries, retained checked neighbors in the affected tables, and recovered English Dolby TrueHD in two films. NFOs with explicit episode rows increased from 3 to 7, including the originally missed ten-episode pack. Checked all additions and removals against the changed samples; these results describe this corpus rather than overall tracker accuracy.

**Review follow-up**: Keep source-only qualifiers attached to the preceding audio entry and recognize trailing languages only after recognizable technical fields. Preserve empty subtitle cells, respect qualifiers on individual language entries, and stop parallel audio parsing at mixed headers. Compound episode identifiers remain unassigned; decoration alone does not break heading adjacency. On the 160-NFO replay, the corrections recovered audio in three more films without removing or reassigning previously reported tracks (107 → 110 NFOs with both audio and subtitles).

**Additional layouts**: Accept explicit audio-language abbreviations and alternate separators in known fields. Read BDInfo only after a codec/language/bitrate header in a track section and take the language from its own column. Recognize paired ASCII frames, marked track rows, and multiple audio languages when adjacent codec columns align. Do not infer languages from codec-only entries or claim that external subtitles are bundled. On the same 160 NFOs, 136 now report both audio and subtitles (up from 110); 6 report audio only, 3 subtitles only, and 15 neither. These are parser coverage counts, not an independently labeled accuracy measure.

**Coverage review follow-up**: Keep wrapped subtitle lists together across lines, even where a continuation shares a row with an empty field. Preserve valid neighbors in typed subtitle tables; a blank, unsupported, or unavailable cell does not confirm a track. Unchecked audio rows and source-disc reports do not contribute tracks. Accept explicitly bundled sidecar files and explicit audio or BDInfo qualifiers. A new episode heading closes the old scope immediately; an extensionless heading still needs a matching `General` section to assign the new scope. The 160-NFO replay restored one English subtitle without removing or reassigning other tracks.

**Pre-publication recheck (2026-12-01, v0.52.1)**: The full uncached backend suite passed (1,501 tests across 48 packages), and both linters passed through `scripts/lint-all.sh`. The final offline replay left the original 40 summaries unchanged and reported both audio and subtitles for 136 of the additional 160 NFOs.

**Parser package boundary**: `internal/nfo` owns format recognition so any caller with NFO text can use it. `nfo.Parse` returns the reported audio languages and subtitles, with release and explicit episode entries kept separate. The indexer retains tracker access and returns the original text alongside the summary for the viewer.

**Bracketed codecs and additive forced entries**: A leading bracketed codec list names one codec per entry in a compact audio row, e.g. `Audio: [AC3/DTS] HuN 5.1 448, EnG 5.1 1509`; strip the bracket and read the language-first entries it introduces. A detached forced marker after a plain language entry, e.g. `Subtitle: [SRT] HuN + Forced, EnG`, names an additional forced track rather than downgrading the plain entry: the release reports Hungarian full, Hungarian forced, and English. A forced qualifier attached to the entry itself, e.g. `Hungarian (Forced)`, still reports forced only.

## ADR-157: Prowlarr regex and templated filter compatibility
**Date**: 2026-12-27
**Status**: Accepted

**Context**: Remote Prowlarr v11 definitions use .NET regex features, including negative lookaheads, and template filter arguments against `.Result`. After the refreshed nCore definition added an `_ishun` lookahead filter, Go's `regexp` rejected the pattern for every result row, so the indexer silently skipped all rows and returned no results. Its title and description filters also depend on other extracted fields.

**Decision**: Keep Go's `regexp` as the fast path for `regexp` and `re_replace`, but fall back to `github.com/dlclark/regexp2` with a bounded match timeout when Go cannot compile the pattern. Evaluate HTML and JSON search fields in dependency order based on `.Result.<field>` references in text, defaults, and filter arguments; render filter argument templates against the current result context before applying filters. Preserve optional/implicit-optional handling and default fallbacks.

**Rationale**: Supporting the definition language rather than patching nCore locally also covers other cached Prowlarr definitions with lookarounds and templated filter arguments. Dependency ordering prevents nondeterministic map iteration from evaluating a referencing field before its source.

**Verification**: Focused tests cover the nCore lookahead pipeline, lookaround `regexp`/`re_replace` filters, templated filter arguments, an HTML search with nCore-style fields, and field-name ordering. The full uncached backend suite passed (1,511 tests across 49 packages) and focused `golangci-lint` passed. No live provider request or production change was made.

## ADR-158: Native anchor links for media cards and item lists
**Date**: 2026-12-31
**Status**: Accepted

**Context**: Media cards and item rows used button or div click handlers with `router.push`, so Ctrl/Cmd-click, middle-click, and browser context-menu actions could not open items in new tabs. Plain clicks still need fast SPA navigation, and Discover cards must preserve their existing library-aware routing.

**Decision**:

1. Use native `RouterLink` anchors for media cards and item links across Discover, category, similar-title, person-credit, Recently Added, library, watched, download, and global-search views. Keep plain left clicks inside the SPA while letting modified and middle clicks use browser-native link behavior.
2. Render `DiscoverCard` through `RouterLink custom` with an anchor whose `href` points to `media-detail` when the managed item ID is available and otherwise to `media-preview`. Plain left clicks prevent the anchor default and emit the existing click event so `goToPreview` can retain its async library lookup; modified and middle clicks fall through without emitting.
3. Keep interactive controls independent of the new anchors: the watched unmark button remains a sibling overlay, its badge ignores pointer events, and the global-search overlay closes only for plain left clicks.
4. Preserve visual layout, focus-visible styling, route names, and responsive grids. No API, backend, schema, or dependency changes are required.

**Rationale**: Real anchors delegate modifier handling, middle clicks, context menus, hover URLs, and open-in-new-tab behavior to the browser instead of duplicating click-modifier logic. `RouterLink` keeps route resolution and base-path handling consistent with the rest of the SPA.

**Verification**: Backend tests (`go test -count=1 ./...`) pass 1,511 tests across 49 packages, and `scripts/lint-all.sh` passes backend and frontend lint. Frontend regression tests pass 134 tests, including `DiscoverCard` href and modified-click coverage; type-check and production build pass. A disposable harness verified that a library card plain click navigates without a full reload while Ctrl-click and middle-click open `/media/1` in new tabs.
