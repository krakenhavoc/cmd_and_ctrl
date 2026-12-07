# ADR 0233 — More than one winner

**Status:** Accepted · 2026-12-07 · S82 — Card coverage: sets outside Standard, newest first ([#6479](https://github.com/krakenhavoc/cmd_and_ctrl/issues/6479), seam S8-16). Planned in `s82/GAP8PLAN.md` on `work/s82-cards`; no owner question.
**Numbering:** checked on 2026-12-07 after `git fetch` of every head, with the loop in [README.md](README.md#picking-a-number) over `docs/decisions/` on all 1,975 remote branches. The highest number in use anywhere is 0232, so this is **0233**.
**Builds on:** [ADR 0057](0057-win-and-lose-by-effect.md) (the game's recorded outcome), [ADR 0216](0216-planechase-as-a-table-option.md) (phenomena), [ADR 0222](0222-formats-beyond-commander-standard-1v1-and-booster-draft.md) §3 (a best-of-three's games) and #522 (snapshots additive within a version).

---

## Context

Two cards make several players win the game in the same instant: Princess Twilight Sparkle ("everypony wins the game") and the phenomenon Team-Up! ("for the rest of the game, each player wins the game if the players to their left and right are eliminated. (Multiple players can win the game this way.)"). CR 104.2b lets an effect state that a player wins, CR 104.1 ends the game at once when one does, and CR 104.2c already has several players win together in a team game. ADR 0057's `GameOutcome` names one `Winner`.

## Decision

1. **`GameOutcome.WinnerSeats`** is a seat mask (bit *i* is seat *i*), set only when more than one player won; `Winner` is then `uuid.Nil`. A mask rather than a list keeps `GameOutcome` comparable (about 120 call sites compare outcomes with `==`) and keeps the change additive: `winnerSeats` is `omitempty`, so every outcome written before it reads unchanged. One winner is still an ordinary `Winner`.
2. **`EveryPlayerWinsTheGameForEffect`** is CR 104.2b for every player still in the game. Each player's "can't win the game" gate is read (Platinum Angel): a stopped player doesn't win and `win_prevented` is logged; the others still win. One survivor of the gates is an ordinary effect win; none leaves the game going.
3. **Team-Up!'s rule** is plain data, `Game.NeighboursOutWinSource` (the card that put it in force), read by the game-over check after every batch of departures and once when it is encountered. A player's neighbours are the seats beside theirs; seating does not close up when a player leaves, which is what lets a neighbour be "eliminated". It applies only with three or more seats and two or more players still in the game, so it never overrides CR 104.2a.
4. **Readers.** Every reader of "the one winner" (`games.winner_seat`, `WinnerSeat`, a best-of-three's next chooser) sees none. The readers that show the result read the winners: the wire's `outcome.winners` / `outcome.winner_seats`, the log line ("Alice and Carol won the game (Team-Up!)"), the game-over banner, sound cue and fanfare, gamestats' per-seat results (every winner places first, so the Discord results post lists them as **Winners**), and a best-of-three, where each winner counts the game as won and two players reaching the winning count at once is a tie.

No route from `Game` to a func is added (closure census unchanged); the snapshot shape is re-recorded with the two new keys.

## Consequences

- A shared win shows `winner_seat` null in the games table and My games; the per-seat results carry who won.
- A future team mode (CR 104.2c, 810.8a) can end the game through the same outcome.
