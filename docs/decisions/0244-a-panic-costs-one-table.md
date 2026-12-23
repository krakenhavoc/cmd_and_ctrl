# ADR 0244 — A panic costs one table

**Status:** Accepted · 2026-12-23 · S70 — Public beta: a table strangers can find (#7507).
**Numbering:** checked on 2026-12-23 after fetching every remote branch and listing `docs/decisions/` on each, as [README.md](README.md#picking-a-number) says. The highest number on any branch was 0243, so this is **0244**.
**Builds on:** ADR 0041 and ADR 0044 (restore points and coming back from them), ADR 0148 (deferred tables and the hot restore), ADR 0194 (a bot's commit takes no clone), ADR 0195 (the shutdown record), ADR 0123 (metrics and alerts).

## Context

Every table runs in one process, and a Go panic on any goroutine ends the process. One card with a nil dereference took every table down. Worse, the table came back with the server, and if a bot or the first commit hit the same bug, it took the server down again: systemd allows 10 starts in 600 s and then gives up, so one table could end the service for everyone. A restore point that panicked while being rebuilt did the same with nobody playing.

`recover` is easy to write and easy to get wrong. A table whose mutation stopped half way must not be shown, saved or played on; a lock taken without `defer` stays locked; and a recovered panic nobody hears of is a bug nobody fixes. Some deaths cannot be recovered at all: a stack overflow, an out-of-memory kill, a concurrent map write.

## Decisions

1. **Containment is the server's, and is off everywhere else.** `main.go` calls `contain.Enable()` once, before it reads anything from disk. In tests, the arena, the soak and every tool a panic ends the run as before, so nothing here hides a bug from them.

2. **A panic in a commit is undone, or the table is closed.** Every room method that runs engine or projection code under the room's lock defers `Room.containLocked`.
   - A commit that took its pre-commit clone (a person's action, a bundle, a lobby step) goes back to the clone: game, table settings, undo ring and sequence number. The person who acted is told "the server hit an error; nothing at the table changed". Nobody else sees anything, because nothing happened.
   - A read (a snapshot, a list of legal moves, the shutdown census) changed nothing. It returns an error and the table goes on.
   - A bot's commit takes no clone (ADR 0194), an undo spends the clone it restores, and a rollback can itself panic. In those three cases the state cannot be vouched for, so the table is **closed**.
   - A table is also closed on its third panic of any kind (`ws.MaxTablePanics`), so one that panics on every wake does not spin for ever, and a bot that can never answer does not hang its table.
   - Two commits' worth of frames can be captured inside one commit (an automatic answer). Restore points are staged until the whole commit is done, so a state nobody was sent never reaches the disk.

3. **A closed table keeps everything it has on disk.** Its restore gate is shut before anything else, so its file stays exactly as last written, even when a newer capture was waiting for the write interval (5 s by default). Writing it would mean saving from a room whose state is in doubt, for a few seconds of play. It leaves the room manager and the lobby, its bots stop, and its `games` and `seats` rows are not touched: it still reads as unfinished, with no result. Its players' sockets close with 1000 and the reason `table closed after a server error`, and the client says so instead of offering a reconnect that would be refused. It comes back from its last restore point at the next boot, or when an admin runs the hot restore (`POST /admin/capacity/restore-deferred`), with the rewind a deploy would have cost.

4. **It does not reopen by itself.** The state that comes back is an earlier one than the players last saw, and whatever panicked may well panic again. Reopening it is a person's decision or a deploy's.

5. **Each restore point has its own turn at boot.** A panic while reading, rebuilding or adopting one is caught, logged with its path and stack, and counted; the table's file and rows are kept, as for a file from a newer build, and the pass goes on to the next. A build with the fix brings the table back.

6. **For what `recover` cannot catch, the table is named beforehand.** While a table's code runs, an empty file `<data>/busy/<game id>` exists; it is removed when the work ends. Markers found at a boot whose predecessor left no shutdown record are one crash, and go into `<data>/crash-record.json`, which keeps the last three crashes for at most seven days. **A table named in two of them is quarantined**: its restore point is left unread, its rows are left open, and it is logged and counted.
   - One crash is not enough, because every table busy at that instant is named, not only the guilty one. An innocent table can still be quarantined by being busy at two crashes. That costs its players a wait, and not the game.
   - A quarantine does not run out. An admin lifts it with `POST /admin/games/{id}/release-quarantine`, which clears the table's record and runs the hot restore. Deleting or unloading the table forgets it too.
   - A table that kills the process while it is being restored is set aside on the third start, inside systemd's ten.
   - A panic that was contained does not count: the process did not die, and decision 2 has already dealt with it.
   - A bot waiting for a model is not marked. Its table would be named in every crash.
   - A marker costs a create and an unlink, 6 µs a call on the build machine (`BenchmarkBusyMarker`), beside the two files each commit already writes. It is not synced: it has to outlive the process, not the machine.

7. **A recovered panic is loud.** One ERROR line `panic recovered` with the stack, the table and where it was caught; `cmdctrl_panics_recovered_total{where}`, `cmdctrl_tables_closed_by_panic_total` and `cmdctrl_boot_restore_quarantined_games`; and the alerts `PanicRecovered` and `RestoreQuarantinedGames`.

8. **Locks that a panic can cross are released by `defer`.** This was already so for the room's lock. The engine's few accessors that unlocked by hand now defer, and `TestGameLockIsReleasedByDefer` refuses a new one. `TestRestoreAfterPanicAccountsForEveryField` refuses a new `Game` field until the rollback says what becomes of it.

No game state is added, so `SnapshotSchemaVersion` does not move. The crash record and the markers hold table IDs and times, and nothing about a person.

## Every goroutine that touches a table

| Goroutine | What covers it |
|---|---|
| Socket read loop (`Hub` `readPump`) | Each frame on its own: the room's guard for anything under its lock, then `handleFrameContained`, which answers the sender with an internal error and keeps the socket. Charged to the table. |
| Socket write loop (`writePump`) | `contain.Do`; the socket closes and the client redials. |
| A commit, a bundle, a lobby step, a loop replay, an undo, a read | Run on the caller's goroutine; `Room.containLocked`. |
| Restore-point write inside a commit | Part of the commit, after it has succeeded. |
| Trailing restore-point timer and the shutdown flush | Guarded as a read: the file is written whole or not at all. |
| Shutdown census | Guarded per table; a table that panics is reported without one. |
| Boot restore and hot restore | Per file (`containRestore`) and per table (`adoptContained`), decision 5. |
| Bot runner, bot stand-in | `stepContained`: the step is retried after a second and charged to the table. A policy that panics is a policy that failed, so the seat plays its fallback move and the table is not charged. |
| Bot game summary (`botGame.finish`) | `contain.Do`. |
| End, practice, rematch and draft-match watchers | `watchContained`: started again after a second, charged to the table, gone when it closes. |
| Idle sweep, away sweep | Each table's turn on its own, and the tick as a whole. |
| Schedule sweep, statistics worker | Each tick, each job. |
| Draft watcher, draft pick timer | Each wake, each pick. A draft is not a game table: it is not rolled back or closed, and goes on at its next change. |
| Closing a panicked table | A goroutine of its own, contained, that holds no lock. |
| HTTP handlers | `net/http` recovers them, and the metrics middleware counts them. What they do to a table goes through the room's guard. |

**Not covered**, and still fatal to the process: the Discord managers (voice, looking-for-group, bug forum, moderation log, scheduled events), the admin-mode, report and pod sweepers, and the backup and catalog jobs. None of them runs the rules engine. A handler that panics while holding the lobby's own lock through a manual unlock would also leave the lobby stuck; the engine work inside such sections is guarded by the room, so only a bug in the lobby's own few lines could do it.

## Consequences

- A person's action that panics costs that action. A bot's costs the table until the next restart, because ADR 0194 traded the clone away for speed. Taking a clone for bots again would buy the rollback back; it is not worth its cost on every bot move while panics are rare.
- A lobby step now takes a clone (about 0.2 ms on a mid-game table), so it can be rolled back too.
- An operator has two new things to look at: the panic line, which is a bug to fix, and a quarantined table, which should be released only once the bug behind it is fixed.

## Open question

Decision 4 is the safe default, not a settled preference. The owner may want a closed table to offer its players a "reopen from the last save" button, or to reopen once by itself.
