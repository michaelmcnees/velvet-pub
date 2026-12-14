# Velvet

A private, self-hosted companion for sexual health, intimacy and a personal media collection. The goal is something like a meditation app for sexual wellbeing: calm, guided routines first, with a private library alongside them rather than at the centre.

Velvet is mobile-first (installable as a PWA), built for a household or a couple, and keeps everything on your own server.

Built on [Laravel for Go](https://laravel.com/go) with Inertia, React, TypeScript, Tailwind and Postgres.

## What's in it

**Wellbeing.** Guided self-checks (breast/chest and testicular), adapted from NHS guidance and attributed under the Open Government Licence. Each person keeps a private log with a monthly reminder; nothing in it is shared with a partner. This is general guidance, not medical advice.

**Together.** Features for partners: a shared or private diary, Explore (an original library of positions and ideas with private Want and Loved marks, where a partner only sees wants you both share), games (yes/no/maybe matching, prompt cards, dice), date night planning, and a toy collection with care notes and a wishlist.

**Media collection.** Libraries of photos and videos with fast mobile browsing, a full-screen reel viewer, collections, personal lists and favorites, creator and studio pages, tags, bookmarks for videos hosted elsewhere, uploads from a phone, duplicate finding and a Stash import. Whisparr and RedGIFs Discover can bring in new content. Homemade libraries stay separate and are never sent to outside services.

The home screen is a dashboard that leads with Together and Wellbeing. Upkeep tools such as libraries, processing, duplicates and trash live under Manage.

## Direction

Wellbeing and partner features come first; the media collection is one part of the app. Planned work grows the guided content (more routines, reminders and educational material) and keeps the library private by default. Health content is adapted only from openly licensed, reputable sources and is always attributed.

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
