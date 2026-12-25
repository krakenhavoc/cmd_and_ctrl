# #8101: an attack tax keeps the mana for held removal

**Switch:** `Config.AttackTaxKeepsRemoval` (`attack_tax_held.go`; off is
`heuristic-without:AttackTaxKeepsRemoval`). On in `DefaultConfig`, off in
`BaselineConfig`.

**What changed.** A taxed attack (CR 508.1h) that is not an all-in kill is
charged the held instant removal its tax leaves unpayable. For each instant in
hand that the bot can cast now and could not after the tax, it pays #7617's
price: the card's best removal pick (`heldRemovalPrice`) at
`holdRemovalShare`, the share `holdUp` gives held removal. Only the dearest card
counts. `decideAttack` charges this beside `AttackTaxPenalty`. A whole swing
(`attack_wide.go`, which priced no tax at all) is charged once for its members'
taxes together, counting only as many members as the untapped mana pays for.

**The miss.** data84's seed 8484302, round 9 (`judged-fa8d0f6a-1607-s3`). The
bot is heads-up behind Summon: Yojimbo's {2} a creature. It held 3 of its 5
mana for Beast Within (+7.56 at the Yojimbo) over Rampant Growth and Cultivate.
Then it attacked with Evolution Sage and Yuma, Proud Protector, for {2} each.
Beast Within was dead for the opponent's whole turn, and the next two cleanups
discarded Finale of Promise and Rampant Growth. With the switch, the bot makes
no taxed attack that turn. It casts Beast Within at Feather on the opponent's
attack, and Finale of Promise recasts it the next turn.

| measure | develop `99ec60b66` | branch |
|---|---|---|
| data84's 24 games replayed (seeds 8484100–107, 8484200–207, 8484300–307) | — | 23 identical; 8484302 changes: same winner (seat 3), on round 11 instead of 12 |
| head to head, on vs off: two seats each, both seatings, rotation, lockstep, `--block-grace 0`, turn budget 40, `GOMAXPROCS=1`. Tables `mkc-blame-game, blc-family-matters, otc-desert-bloom, blc-peace-offering` (seeds 8101000–015) and `dsc-miracle-worker, otc-quick-draw, mkc-blame-game, lcc-blood-rites` (8101100–115); the four precons with attack taxes are on them | — | 32 / 64, 50.0% (Wilson 38.1–61.9); every pair split, and each pair is the same game in both seatings; 0 stalls |
| `boteval strength --seeds 4` against the pin, on `99ec60b66` and again rebased on `8c583e70d` (roll-up 81) | 16 / 24, 66.7% (46.7–82.0), Elo +120; pairs 5 / 1 same, 6 split; 0 stalls | identical, game for game, on both bases |
| strength suite, same positions | 2593 / 2811 (pin 848) on `99ec60b66`; 2602 / 2820 (pin 852) on `8c583e70d` with the new position | 2594 / 2811 (pin 848); 2603 / 2821 (pin 853). Only the new position changes |

**Why it's kept.** The window is rare. It came up 2 times in data84's 24
games, and in none of the 64 head-to-head games. It is kept because it removes
a clearly wrong decision, and nothing else changed.

**What the games can't show.** The other data84 case was seed 8484105, round 6:
Baird's {1} spent the mana for a held Arcane Denial. That card is a
counterspell, and `heldRemovalPrice` reads only removal of a creature, so this
switch doesn't cover it.
