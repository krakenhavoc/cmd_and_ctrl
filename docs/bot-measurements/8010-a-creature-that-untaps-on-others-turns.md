# A creature that untaps on others' turns loses no block (#8010, S75)

Three changes, each behind its own switch:

- **The view.** `CardView.untaps_on_others_turns`, from
  `game.OtherUntapStepCheckerLocked` in `stampNoUntap`. It is set on a
  battlefield permanent that a live untap-step permission untaps in every
  other live player's untap step (CR 502.3): Endbringer, Thousand Moons
  Infantry, Seedborn Muse's permanents.
- `Config.TapUntapsOnOthersTurns` (`untap_others.go`; off =
  `heuristic-without:TapUntapsOnOthersTurns`). Tapping such a creature on the
  bot's own turn, or after an opponent's blocks, charges no lost block
  (`tapCreatureCost`, `tapKeepExtra`). Its attack is charged no crack-back
  (`keepValue`). A mana-free tap of it in any end step clears
  `LeftoverThreshold`, as in ADR 0126 §5's end step before the bot's turn,
  since it untaps in the next player's untap step.
- `Config.IdleRestrictRows` (`idle_restrict.go`; off =
  `heuristic-without:IdleRestrictRows`). A row whose whole purpose is
  "target creature can't attack or block this turn" is priced below
  passing once this turn's blocks are declared. Endbringer's row declares
  a harm with no amount, which reads as removal (+10.56), so with only the
  first switch the bot spent it at its own end step.

**The window.** judged66's seed 6666302 (T3), round 8, heuristic3's own end
step. It is at 11 life, 1v1 against Satya and two 5/6 Pyrogoyfs, and Endbringer
is its only creature. Develop priced every Endbringer row at −19 to −29
("taps blockers it needs at home") and passed. Over the game it used none of
the 145 pings, 97 can't-attack-or-block rows and 24 draws it was offered. On
the branch, the position `judged-0fa48686-1411-s3` (the frozen board, with
the stamp a live view now sends) pings heuristic1 (+0.45, "untaps before the
next turn"). With the switches off, it passes.

| measurement | develop `0af10d778` | branch |
|---|---|---|
| `judged-0fa48686-1411-s3` (new, `judged`/`activate`/`miss`) | misses (pass) | passes (ping heuristic1, +0.45) |
| strength suite | 2547 / 2775 | 2548 / 2776, 0 new misses; pin 837 |
| `boteval strength --seeds 4` vs the pin (curated) | 16 / 24 (66.7%, 46.7–82.0), Elo +120 | identical, game for game |
| head to head (`boteval strength --baseline heuristic-without:TapUntapsOnOthersTurns+IdleRestrictRows`, `mkc-blame-game, m3c-eldrazi-incursion, lcc-ahoy-mateys, otc-most-wanted`, the three precons with Endbringer, seeds 8010000–011, both seatings, turn budget 40) | | 12 / 24, 50.0% (31.4–68.6), Elo +0; pairs 0 same / 12 split, 0 stalls |

One Endbringer in a 99-card deck is seldom in play, and a ping or a draw a
turn moves few games, so the games show no difference. The case for the
change is the logged window, where a free card or point of damage was left
every turn.

Tests: `TestEndbringerTapsAtItsOwnEndStep`,
`TestUnstampedCreatureKeepsItsBlockerCharge`,
`TestEndbringerStaysHomeBeforeAnOpponentsCombat` (heuristic) and
`TestUntapsOnOthersTurnsStampsAnEndbringer` (protocol).
