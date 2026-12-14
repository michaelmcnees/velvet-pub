# Velvet

A self-hosted, mobile-first library for a private photo and video collection. Velvet replaces Stash with user profiles, shared collections, separate homemade libraries and first-class creator pages.

Built on [Laravel for Go](https://laravel.com/go) with Inertia, React, TypeScript, Tailwind and Postgres.

## Development

Requirements: Go 1.27+, Node 22+, Postgres 17, and ffmpeg (for thumbnails, video metadata and the tests).

```sh
cp .env.example .env
npm install
go run . migrate
npm run dev   # app on http://127.0.0.1:8000, queue worker, Vite
```

Run tests with `go test ./...`, and check the frontend with `npm run types:check` and `npm run check`.

## Libraries

An admin adds a library under Libraries by pointing it at a folder inside `MEDIA_ROOT` (`/media` in Docker). Velvet scans it right away and again every night at 3 AM; "Scan now" rescans on demand. New and changed files are queued for processing, which reads their dimensions and duration, makes a WebP thumbnail, and computes a Stash-compatible OSHash plus a perceptual hash for spotting duplicates. Files that disappear are marked missing rather than deleted, so their history returns if they come back.

Mark a library as homemade to keep it in its own section; homemade files are never sent to outside services.

## Importing from Stash

Velvet can bring over Stash's tags, performers (as creators, with their aliases and links), studios, and each scene's and image's title, details, date and rating. It reads a copy of Stash's database and never writes to Stash.

1. Let Velvet finish scanning and processing your libraries first, so files can be matched by their OSHash.
2. Copy `stash-go.sqlite` from Stash's config folder into Velvet's data folder (`DATA_PATH`).
3. Run the import in the app container (on TrueNAS, open the app's shell). If Stash saw your media at a different path, map it with `--map`:

```sh
docker compose exec app /app/app stash:import --map /data=/media /app/storage/stash-go.sqlite
```

Files are matched by OSHash, then by path. The import only fills in details Velvet doesn't have yet and adds tags and creators without removing any, so it's safe to run again. Files inside zip archives are skipped, and Stash galleries come over later with collections.

## Roadmap

See the architecture and roadmap doc linked in the project. Phase 0 is the foundation (sign-in, users, roles, Docker Compose); later phases add library scanning, the PWA browser, collections and sharing, creators, Whisparr and auto-tagging.
