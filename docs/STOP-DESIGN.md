# Stop and remote cancel (design, not implemented)

Status: proposal for coordination with PR #5. Host experiments only (x86, dropbear 2022.83, BusyBox ash from the Buildroot config). Not run on target hardware.

## Observed

| Experiment | Result |
|---|---|
| `kill -TERM` or `-KILL` on the A-side `ssh -T` client | remote shell stayed alive and saw no signal |
| BusyBox prototype: second receiver while one runs | refused by `flock` |
| Prototype: stop a running receiver | player child ended, lock free |
| Prototype: receiver SIGKILLed, player orphaned | lock stayed held; stop ended the orphan, lock free |

Conclusion: killing the SSH client is not a stop. A needs an explicit command on B.

## B

`receive.sh`:

- Replace the `mkdir` lock with `exec 9>FILE; flock -n 9`. The kernel releases it when the last holder exits, so a crash leaves no stale lock. An orphan player inherits fd 9 and keeps the device marked busy.
- Remove leftover `track.wav` after taking the lock.
- Write `$$` to a pid file after locking, then `$$ CHILD` after starting each long child (`head`, `maos-pcm`) in the background and `wait`ing. Trap TERM/INT/HUP and kill the child.

New `microaudio-stop`:

```sh
#!/bin/sh
d=$1; exec 9>"$d/lock"
flock -n 9 && exit 0                       # nothing is running
read -r pids < "$d/pid" || exit 1
for p in $pids; do kill -TERM "$p" 2>/dev/null; done
n=0; until flock -n 9; do n=$((n+1)); [ "$n" -le 5 ] || exit 1; sleep 1; done
```

Exit 0 means the lock was obtained, not that audio output was measured silent.

## A

- `play.sh`: run `ssh` (or the local receiver) in the background and `wait`; bash defers traps while a foreground child runs. On TERM: run the stop command (local, or over SSH with the same host-key options), then clean up. Use `flock` for the sender lock too.
- UI: start the player with `Setpgid`; `POST /api/stop` clears the queue, bumps `QueueVersion`, sends TERM to the group and reports STOPPING until `cmd.Wait` returns. A requested stop is not an ERROR and is not recorded in history.
- If B is unreachable, report "stop not confirmed".

## Tests before merge

Stop during decode, transfer and playback; double stop; stop when idle; receiver SIGKILL; link down. On hardware: confirm silence and that the next track opens the DAC.

## Open

- PID reuse: check `/proc/PID/cmdline` before killing.
- Dropbear version on the target differs from the one tested.
- Pause and seek need a control channel into `maos-pcm`; out of scope here.
