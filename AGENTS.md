# Current mandate — community research, no product relaunch

Read [Community charter](docs/community/CHARTER.md), [work unit registry](community/work-units.json), and [standard prompt](docs/community/WORK-UNIT-PROMPT.md) first. Coordinate through [Issue #23](https://github.com/ngtrthanh/microAudioOS/issues/23). Only execute an acknowledged, bounded work unit in an isolated branch/fork. Do not restart the legacy firmware development or publish releases. No remote execution, credentials, private data or automatic merges. The notes below describe the historical prototype, not current development authorization.

# For coding agents (read this first, then only what your task needs)

Audio player split over two boards: router → **A** (CM4: library, Go web UI, FLAC decode) → **B** (Pi: RAM staging, C ALSA player) → USB DAC. Direct mode plays on A. Target images: Buildroot, BusyBox, ARM64.

| Path | Content |
|---|---|
| `ui/` | Go server (`main.go`, `import.go`, `flac.go`) and the single page `index.html` |
| `engine/` | `pcm.c` strict ALSA player, fuzz harness |
| `scripts/` | `play.sh` (A), `receive.sh` (B) |
| `buildroot/` | image build, config fragments, init scripts (POSIX sh) |
| `tests/` | `check.sh` runs all host checks |

## Rules
1. Pick a card in [docs/HELP-WANTED.md](docs/HELP-WANTED.md) or an issue. Read the open pull requests first; do not edit files another open PR changes.
2. One task, one branch, one small PR.
3. Run `sh tests/check.sh`. Paste the command, commit SHA and result in the PR. Write `NOT RUN` for anything you did not run.
4. Mock and host results are not boot, DAC or sound-quality results.
5. `receive.sh`, init scripts: BusyBox `sh`, no bash features.
6. No resampling or DSP in the audio path. No secrets, private audio or third-party artwork in the repo.
7. Contributions are MIT-0. Do not paste code from GPL or other differently licensed projects.
8. Before building a new subsystem, compare existing free alternatives and write down the decision.

Reviewer priorities: [CLAUDE.md](CLAUDE.md). Past mistakes: [docs/ENGINEERING-LESSONS.md](docs/ENGINEERING-LESSONS.md).
