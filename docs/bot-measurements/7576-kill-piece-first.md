# #7576: a kill piece before combat when a kill-turn deferral passes

**Switches:** `Config.DeferCastsKillPiece` (`kill_piece_first.go`) and
`Config.KillCountsEnterTokens` (`lethal_search.go`). Both are on in
`DefaultConfig` and off in `BaselineConfig`. Turn both off with
`heuristic-without:DeferCastsKillPiece+KillCountsEnterTokens`.

**What changed.** When `DevelopAfterKill` defers the window's cast, the bot
now makes the best other cast on offer that `killPieceOf` reads as a kill
piece, as long as the deferred card can still be paid for afterwards. Before,
it played the land drop or passed. A cast's creature tokens now count the
bot's creature-enter damage payoffs, so Krenko's Command under Purphoros is a
kill piece.

**Where it was found.** The bot39 audit played 89 all-heuristic four-seat
games on develop `a5a6f1cf6` (11 tables: six precon, three curated, two
wide). Seeds were 7740000 + 100·t + g, lockstep, rotation, `GOMAXPROCS=1`.
`DevelopAfterKill` deferred a cast on 33 turns. On two of them a haste
creature on offer waited until after combat: seed 7740207, turn 32 (Thundermaw
Hellkite behind Disrupt Decorum) and seed 7740607, turn 22 (Captain Lannery
Storm behind Krenko's Command, with Purphoros out).

## Games

Both runs are head to head against the same binary with the two switches off.
Both seatings of every deal, lockstep, rotation, `GOMAXPROCS=4`. Decks come
from the `work/s82-cards` dump with its `reversible_card` printings flattened.

| tables | seeds | games | current wins | share (95% CI) | pairs (cur / base / split) |
|---|---|---:|---:|---|---|
| curated ×3 and wide ×2 | 7741000–7741007 | 80 | 40 | 50.0% (39.3–60.7) | 0 / 0 / 40 |
| precon mkc and otc | 7742000–7742005 | 24 | 12 | 50.0% (31.4–68.6) | 0 / 0 / 12 |

Against the pin, `boteval strength --tables curated --seeds 4 --seed 7745000`
(`GOMAXPROCS=2`): develop `a5a6f1cf6` and the branch both won 16 / 24,
66.7% (46.7–82.0), Elo +120. All 24 games ended with the same winner on the
same turn.

**Suite:** 2092 / 2549 on develop and on the branch (pin 767), with no new
misses.

## Why it is kept

The window is rare: 2 of the 33 deferral turns in 89 games. None of the 104
measured games reached it, and both head-to-head runs are exact mirrors, so
the games can't show a difference. The change is kept because it removes a
clearly wrong decision, with no change in any game or suite position. That
decision is a haste attacker, or a token cast under the bot's own Purphoros,
held back on a kill turn. `TestHasteCreatureGoesBeforeTheDeferredCast`,
`TestEnteringTokensCountPurphoros` and `TestTokenCastUnderPurphorosIsNotDeferred`
fail with their switches off.
