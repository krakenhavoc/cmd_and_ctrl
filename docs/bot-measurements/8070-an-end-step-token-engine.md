# An end-step token engine (#8070, S75)

**Change.** Two parts:
- **The switch:** `Config.PriceEndStepTokens` (`end_step_tokens.go`, one
  case in `engine_yield.go`'s `firingRowYield`; off =
  `heuristic-without:PriceEndStepTokens`, and off in `BaselineConfig`). A
  triggered row with `fires: your_end_step` that declares creature tokens
  and no targets yields one firing per turn over `engineTurns`, as a
  `your_upkeep` row does. Each token is priced at its declared body
  (`tokenBodyValue`) in place of the flat `TokenWeight`. Mirko's and
  Meren's `your_end_step` returns declare targets and are untouched
  (`binned_returns.go`).
- **The catalog:** Demonic Covenant's end-step row declares `{Fires:
  your_end_step, Tokens: 1, CreatureTokens: 1, 5/5, flying}`. The mill
  and the sacrifice it may bring are not declared.

**The window.** `judged-de40d82b-1776-s3` (judged71; seed 7171102, round
10, dsc-miracle-worker, 8 lands up). Off the blind sample, it comes from
the round's scan of cards offered and never used. On develop the bot cast
The Master of Keys for X=5 (+5.05) over Covenant (+3.00). The frozen view
carries the row's declaration as the catalog now sends it.
`TestEndStepTokens8070` wants it passed with the switch and missed without.

**Measured** with the `work/s82-cards` dump (35 `reversible_card` printings
flattened).

| run | develop `99ec60b66` | branch |
|---|---|---|
| `boteval strength --seeds 4` (curated) | 16 / 24, 66.7% (46.7–82.0), Elo +120, pairs 5 / 1 / 6 split, 0 stalls | identical: all 24 games the same winner on the same turn |
| strength suite | 2593 / 2810 (pin 847) | 2594 / 2811 (pin 847): the new position, no new miss |
| judged71's T1 and T2 tables replayed, 16 games | Covenant 41 offers in 5 seat-games, 1 cast | 6 offers, 5 casts; 12 of 16 games identical |

**Head to head**, against the switch off. Two seats each, both seatings
(`on,off,on,off` and `off,on,off,on`), on judged71's two Covenant tables.
Settings: T1 (`dsc-miracle-worker`) at seeds 7171600–615 and T2
(`dsc-endless-punishment`) at 7171700–715, rotation, lockstep,
`--block-grace 0`, turn budget 40, `GOMAXPROCS=1`, the same seeded deals
in both seatings.

| | games | on wins | share (Wilson 95%) | deals the same policy won in both seatings |
|---|---:|---:|---|---|
| T1 | 32 | 17 | 53.1% | |
| T2 | 32 | 18 | 56.3% | |
| both | 64 | 35 | 54.7% (42.6–66.3) | 3: on 3, off 0 (29 split) |

Covenant itself: the on seats cast it 5 times in 7 offers (5 seat-games,
2 won). The off seats cast it 2 times in 32 offers (5 seat-games, 0 won).

**Verdict.** The game share is noise. The change is kept because it
removes a clearly wrong decision: a 5/5 flier every turn held for whole
games. The strength games and the suite show no regression.

**What the games can't show.** Only Covenant declares an end-step token
row so far. Other end-step token makers in the catalog keep their bare
price until they declare one.
