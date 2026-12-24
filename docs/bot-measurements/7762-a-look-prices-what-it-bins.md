# A look prices what it bins, and a card that leaves the graveyard is no target (#7762, #7763)

From #7643's audit of the heuristic's graveyard picks (bot48, round 11).

**What changed.**

- `Config.LookBinsByUse` (`look_bin.go`, #7762): a look that puts one card
  into the hand and the rest into the graveyard (Forbidden Alchemy, Professor
  Onyx's +1) adds #7566's graveyard price for every card it leaves. With no
  reanimation in sight a binned creature earns nothing. A look's library
  options now carry `casts_from_graveyard` and `graveyard_uses`.
- `Config.GraveyardLeaversWorthless` (`graveyard_pick.go`, #7763): an option
  with the new `leaves_graveyard` (Worldspine Wurm and the Incarnations
  shuffle themselves into the library, the Eldrazi titans shuffle the whole
  graveyard) gets no reanimation or graveyard-use price in a search or a
  look. That trigger is no longer counted in `graveyard_uses`.

**The audit.** 24 all-heuristic four-seat games on develop `d48e9d78a`
(`m3c-graveyard-overdrive, mkc-revenant-recon, dsc-death-toll,
golgari-reanimator`, seeds 7880000–7880023, lockstep, rotated,
`--block-grace 0`, decision log `all`). The graveyard prompts were Winter's exile (98), surveil (86),
136 returns, graveyard targets and exile prompts (the returns are claimed under #7579 and #7625) and 18 Professor Onyx
bins. No reanimation spell was in hand at any Onyx bin, and Worldspine Wurm
was among the looked-at cards in 2.

**Head to head** against `heuristic-without:LookBinsByUse+GraveyardLeaversWorthless`
(`boteval strength --seeds 16 --seed 7881000`, two graveyard tables):

| table | games | current | share | 95% CI |
|---|---:|---:|---:|---|
| m3c-graveyard-overdrive, mkc-revenant-recon, dsc-death-toll, golgari-reanimator | 32 | 16 | 50.0% | 33.6–66.4% |
| dsc-death-toll, dsc-endless-punishment, lcc-blood-rites, dsc-jump-scare | 32 | 16 | 50.0% | 33.6–66.4% |
| **all** | 64 | 32 | 50.0% | 38.1–61.9% |

Every deal pair split (0 won both ways by one policy), and the mean turns of a win match (11.9).
The windows the switches change are rare in these decks.

**Against the pin** (`boteval strength --seeds 8`, curated tables, 48 games):
32 of 48, 66.7% (52.5–78.3%), Elo +120; pairs 11 / 3 / 10 split. Develop
(`d48e9d78a`) gives the same result game for game.

**Strength suite:** 2265 of 2692 on and off, 0 new misses.

**What the games can't show.** No arena deck holds Forbidden Alchemy, a
reanimation spell next to a look that bins, or Entomb next to a titan, so the
unit tests (`look_bin_test.go`) carry the behaviour. It was kept because it
removes two clearly wrong prices with no change in games or the suite.
