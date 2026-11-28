# v0.7 — Listening Room / Skin Studio
Status: UI source milestone, not a released or tested OS image. v0.5 and v0.6 audio/build gates remain open.
## References and design decisions
- https://github.com/jeffvli/feishin — album-first UX, themes and now-playing views.
- https://github.com/navidrome/navidrome — responsive library organization and themeable music UI.
- https://github.com/jcorporation/myMPD — lightweight JavaScript/PWA architecture.
- https://github.com/moode-player/moode — audio device management.
- https://docs.webamp.org/docs/features/skins/ — separation of player and skin.
- https://github.com/superziper/verdant-foobar2000-theme — full-screen artwork and album-centered navigation.
- https://github.com/coacharnold1/Maestro-Server — multi-theme audio server.
No upstream code, artwork, or theme files copied. Original CSS tokens and native HTML/JS only. Any future upstream reuse requires license review.
## Implemented
Six palettes: Graphite Gold, Onyx Black, Silver Reference, Midnight Blue, Studio Green, Vintage Amber. Three artwork density modes, per-browser persistence, album/artist/year sort, source-quality and codec filters, large Now Playing view, focus mode, collapsible signal path, and quiet display (no decorative signal animation, Box A status poll interval 8 seconds instead of 2). Quiet display is not an audio-engine optimization. Direct and separated paths use actual selected output; no fake meters or progress.
## Acceptance gates
Render at 390, 768, 1024, 1440 and 1920px; check every theme text contrast and keyboard navigation; reload preferences; exercise real FLAC metadata, album art and queue; verify no Box B telemetry polling during playback; verify direct/separated routing. Test focus mode, sorting and filtering on real library. Confirm Go compilation, browser console and OS image build. None of these gates have been executed in this session.
## Remaining
Actual pause/seek/stop/gapless, NAS integration, embedded album artwork, playback position, favorites/history, streaming providers, adaptive audio tuning and verified audio output. Avoid fake transport controls, arbitrary JS skin packages and animated audio meters without source data.
