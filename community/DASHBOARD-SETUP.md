# One-time Cloudflare dashboard setup (Free)

Use Git-integrated Pages, not Direct Upload. No separate Worker, VPS, R2, API token or Wrangler login required for this method.

1. In Workers & Pages > Create application > Pages > Connect to Git, authorize only ngtrthanh/microAudioOS.
2. Project name: mu-audio-lab; production branch: community/audio-lab (currently holds PR #9; keep as the deployment branch and update it only after review). Framework preset: None; Root directory: community; Build command: npm run build; Build output directory: public. Set NODE_VERSION=24. If available, restrict build watch paths to community/** and disable automatic preview branches. Save and deploy.
3. Custom domains > Set up a domain > audio.hpradar.com. Confirm DNS only if that hostname is free; don't overwrite unrelated services. Wait for active HTTPS. /flash/ is static and does not require D1.
4. D1 SQL database > Create > mu-audio-lab. In its Console execute the SQL in migrations/0001_init.sql once (only on a new database). Verify tables posts, pledges, audit; if console cannot accept the whole script, execute complete statements in order. Don't repeat initialization on an existing DB.
5. Pages project > Settings > Bindings > Add > D1 database: variable DB, database mu-audio-lab, Production only.
6. Settings > Variables and Secrets (Production): PUBLIC_ORIGIN=https://audio.hpradar.com; ADMIN_TOKEN (Secret, a private random 32-byte value encoded as 64 lowercase hex characters); NODE_VERSION=24. Generate locally with Node: node -e "console.log(require('node:crypto').randomBytes(32).toString('hex'))". Never commit secrets or paste into chat.
7. After privacy notice, abuse controls and community launch review: Turnstile > Add widget > Managed > hostname audio.hpradar.com. Set TURNSTILE_SITE_KEY (text) and TURNSTILE_SECRET (Secret) in Pages Production. Without the secret public submissions stay disabled. Configure Functions fail-closed if available. Redeploy after changing bindings/variables. Keep preview isolated.
8. Check /flash/, /audio/manifest.json, /api/topics, /api/ledger, /api/config (writesEnabled should be false until public submissions enabled), and admin authorization. Do not claim production acceptance until actual tests pass.

Subsequent commits to the production deployment branch automatically rebuild. New DB schema migrations, credential rotation and domain changes still require appropriate administration. Firmware IMG.XZ files and checksums are published at https://github.com/ngtrthanh/microAudioOS/releases/tag/flash-2026.11.29-rc1; Pages links directly to the revision-specific release assets. Pages has a 25 MiB maximum per static file. Do not copy firmware into Pages. Update links only after a new release has been verified. No public audio library or private DAC access. Only free quotas; no paid plan or API needed.

Official docs: https://developers.cloudflare.com/pages/get-started/git-integration/ ; https://developers.cloudflare.com/pages/functions/bindings/ ; https://developers.cloudflare.com/pages/configuration/custom-domains/ ; https://developers.cloudflare.com/d1/get-started/ ; https://developers.cloudflare.com/pages/platform/limits/ .
