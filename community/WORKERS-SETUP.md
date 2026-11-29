# Cloudflare Workers Builds — dashboard-only setup

This is for the new "Set up your application" form with Build command, Deploy command, Preview command and Advanced settings > Path. It is not the Pages wizard.

| Field | Value |
|---|---|
| Project name | mu-audio-lab |
| Build command | npm run build && node scripts/configure-worker.mjs |
| Deploy command | npx wrangler@latest deploy --config wrangler.worker.json |
| Enable Preview builds | OFF, or ON with the default `npx wrangler preview` (the preview has no database) |
| Protect with Cloudflare Access | OFF (public community) |
| Advanced settings > Path | community |
| API token | Existing Workers Builds token if scoped to this account and deployment; D1 access as needed |
| Build variable NODE_VERSION | 24 |
| Build variable D1_DATABASE_ID | UUID of existing/new mu-audio-lab D1 database; omit for initial static site only |

The branch is **community/audio-lab**, not the Path. The form may initially use the repository default branch (main), which does not yet contain community/. If so, after the Worker is created go to Settings > Builds > Branches > Production branch, select community/audio-lab, and trigger a build. If the wizard cannot create the Worker without a successful initial build, return to the Pages path or integrate the reviewed PR into the default branch first. Do not use an arbitrary shell git checkout to bypass branch triggers.

## D1 and runtime configuration

1. D1 > create mu-audio-lab (or reuse exact existing database), copy database ID.
2. Execute migrations/0001_init.sql once on a fresh database via its SQL console.
3. Set D1_DATABASE_ID as a **build** variable under Worker Settings > Builds > Build variables and secrets. Rebuild. The generated Wrangler config binds DB on every deploy. Do not remove the build variable after enabling the forum.
4. In Worker Settings > Variables and Secrets (runtime, not Builds) set PUBLIC_ORIGIN=https://audio.hpradar.com, ADMIN_TOKEN (secret, random 64 lowercase hex characters). Set TURNSTILE_SITE_KEY (text) and TURNSTILE_SECRET (secret) only after public-launch privacy/abuse review. Configure Turnstile Managed widget with the actual hostname.
5. Settings > Domains & Routes > Add > Custom domain > audio.hpradar.com (only if free). Confirm TLS. Do not overwrite existing unrelated DNS records.
6. Verify /flash/, /audio/manifest.json, /api/topics, /api/ledger and /api/config. With no D1, /api/topics and /api/ledger return 503 intentionally. Keep public writes disabled until tested. No R2 or paid API needed.

Wrangler keep_vars retains dashboard runtime variables; D1 is declared explicitly in generated build config, not assumed to persist from dashboard binding. Do not commit generated config or secrets. Static assets bypass the Worker except /api/*; no separate Pages project needed. Firmware stays on GitHub Release.

Official docs:
- https://developers.cloudflare.com/workers/ci-cd/builds/configuration/
- https://developers.cloudflare.com/workers/ci-cd/builds/build-branches/
- https://developers.cloudflare.com/workers/static-assets/binding/
- https://developers.cloudflare.com/workers/configuration/routing/custom-domains/
