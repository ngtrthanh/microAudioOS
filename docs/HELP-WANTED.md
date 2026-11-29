# Help wanted — task cards

Check open pull requests before starting; comment on the issue or open a draft PR to claim a card. Every prompt assumes the agent has read `AGENTS.md`.

## Free now (new files only)

### H1. Boot and playback report (needs hardware)
Done when: a Hardware report issue with board, image commit, `aplay -l`, `/proc/asound/card*/stream0`, formats that played or failed, and `dmesg` errors. No prompt; follow `FLASHME.md` and `PLAYME.md`.

### S1. License and source bundle for images
Prompt: "Add a separate workflow `.github/workflows/legal-info.yml`, manual dispatch only, that configures each board like `buildroot/build-image.sh`, runs Buildroot `make legal-info`, and uploads the result. Do not change `flash-images.yml`."
Done when: a run link with the artifact.

### U1. Browser tests
Prompt: "Add browser tests under `tests/ui/` that start `ui/` with a temporary music folder and a mock player, then check widths 390, 768, 1024 and 1440 px for horizontal overflow, hidden controls and keyboard focus. Do not edit `ui/`. Report defects found."
Done when: one documented command, with screenshots and results.

### R1. Reuse study: MPD/myMPD, piCorePlayer, moOde
Prompt: "Write `docs/adr/0001-playback-engine.md` comparing these with mAOS for a two-board USB DAC setup: license, footprint, stop/seek/gapless, exact output, maintenance. Cite primary sources, mark unknowns, end with Adopt/Adapt/Build/Defer."

### X1. x86-64 UEFI spike
Prompt: "Using an upstream Buildroot x86-64 EFI defconfig, boot the UI in QEMU with OVMF. Add only new files. Record commands and boot log in `docs/adr/`."

## Waiting for open pull requests
| Task | Waits for |
|---|---|
| Test 24-in-32 repack in `engine/pcm.c` | #5 |
| Tests for queue transitions in `ui/main.go`; `gofmt` | #5 |
| Stop and remote cancel (`docs/STOP-DESIGN.md`) | #5, #6; claimed by Claude |
