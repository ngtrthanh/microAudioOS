# μ Audio Lab — community research portal
Proposed public domain: https://audio.hpradar.com (availability and deployment not verified). Separate Pages project, D1 database and Functions; does not modify the music OS build. No paid service required for this MVP within Cloudflare Free quotas.

## Features
- Four public forum categories, moderated topics and replies, paginated lists; no login for contributors, unverified pseudonyms, Turnstile challenge and prior approval.
- Research stage and private owner review notes; approval can be withdrawn. Admin decision audit.
- Contribution pledges: AI tokens (number of tokens of work performed in contributor's own account), engineering hours, hardware count, VND. No automated collection, banking/payment integration, API keys, cryptocurrency or token transfers. Owner verifies fulfillment outside the site. Only aggregates visible publicly; contact details private.
- ChatGPT assistant: admin exports bounded research topics and prompt, reviews/redacts locally, pastes into ChatGPT, then records a human-approved decision. No paid OpenAI API or automatic access to private data. AI is advisory, never approves or spends funds.
- Listening Lab: four short original synthesized PCM WAV files hosted as static Pages assets with SHA256 manifest. No third-party copyrighted tracks, audio uploads, D1 blobs, R2, user library tunnel or remote DAC control. Browser playback is not a bit-perfect guarantee. File generation is offline; no synthesis CPU on Workers. For longer licensed content evaluate R2 only after checking costs and rights.

## Deployment (owner's authenticated workstation; not run by ChatGPT)
Use Node 24 and Wrangler from the official Cloudflare package; commands below use latest stable at execution. Ensure Cloudflare account stays Workers/D1 Free and choose fail-closed for Functions. No payment method or paid upgrade authorized. Free quota is shared at account level. Review existing DNS records before changing any subdomain.
```sh
git clone https://github.com/ngtrthanh/microAudioOS.git
cd microAudioOS
git checkout community/audio-lab # until merged, then use the approved revision
cd community
npm test
npm run build
npx wrangler@latest login
npx wrangler@latest d1 create mu-audio-lab
```
Copy wrangler.jsonc.example to wrangler.jsonc. Replace database UUID, Turnstile public site key, and PUBLIC_ORIGIN with the chosen exact origin. Keep the live config private/local. Create a Turnstile widget for that hostname in Cloudflare dashboard, obtain its secret privately. Generate a random 32-byte admin token locally (do not paste it into chat or Git):
```sh
node -e "console.log(require('node:crypto').randomBytes(32).toString('hex'))"
npx wrangler@latest d1 migrations apply mu-audio-lab --remote
npx wrangler@latest pages project create mu-audio-lab --production-branch main
npx wrangler@latest pages secret put ADMIN_TOKEN --project-name mu-audio-lab
npx wrangler@latest pages secret put TURNSTILE_SECRET --project-name mu-audio-lab
npx wrangler@latest pages deploy public --project-name mu-audio-lab --branch main
```
If the project/database already exists, inspect it rather than creating a duplicate. Set secrets via dashboard if CLI requires an initial deployment; app fails closed without credentials. Pages dashboard → project → Custom domains → Set up a custom domain. Attach audio.hpradar.com if available; ensure HTTPS and verify expected D1 binding/Turnstile hostname before enabling submissions. The pages.dev preview remains read-only for public mutations when PUBLIC_ORIGIN is set to custom origin. Protect preview deployments if they have production bindings.
For local test, use separate local D1 and .dev.vars; use official Turnstile testing keys only locally. Do not use real pledge/contact data in tests.

## Acceptance before public launch
- Host CI: Node syntax, in-memory real SQLite adapter API tests (D1 and Turnstile behavior mocked), WAV format and checksums.
- Cloudflare actual: production/test D1 binding, migration, HTTPS and custom host, Turnstile siteverify success/failure, browser on mobile/tablet/desktop, moderation and withdrawal, privacy/AI export, static WAV streaming/range playback and download.
- Add a published privacy notice/contact, agreed moderation and data-retention/deletion procedures before real contributions; configure WAF rate limits if available, quota monitoring, D1 backups. Shared admin key is a single-owner MVP; multi-admin needs identity/RBAC, audit actor and rotation. No account recovery or verified contributor identity yet. No abuse-resistance or public production claim without actual tests.
- Reference music requires license permitting public streaming/distribution; do not publish commercial recordings or expose the private mAOS service. Public audio demo does not imply target OS or DAC testing.
- Free plan limits: Workers 100k requests/day; D1 5m rows read/day, 100k written/day, 5 GB aggregate; Pages 25 MiB per static asset. Limits can change, check official docs. R2 and external AI API are deliberately not enabled.
Sources: https://developers.cloudflare.com/pages/platform/limits/ ; https://developers.cloudflare.com/pages/functions/wrangler-configuration/ ; https://developers.cloudflare.com/pages/configuration/custom-domains/ ; https://developers.cloudflare.com/workers/platform/limits/ ; https://developers.cloudflare.com/d1/platform/pricing/ ; https://developers.cloudflare.com/turnstile/reference/content-security-policy/ .
