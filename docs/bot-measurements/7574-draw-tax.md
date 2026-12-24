# Academy Loremaster's extra card against the {2} on every spell (#7574, S75)

`Config.PriceDrawTax` (`draw_tax.go`; off is `heuristic-without:PriceDrawTax`).
A "you may draw" whose source's triggered row declares `yes_spell_tax` (the new
`Purpose.YesSpellTax`; Academy Loremaster declares 2) fills the mana the bot can
make now, plus a land drop, with its hand's casts at printed cost and at {N} more
each, as `tax_before_main.go` does for Smothering Tithe. It declines when the
casts lose more than the cards it keeps are worth (`Weights.Hand` each, less any
the cleanup step would discard); otherwise the prompt is answered as before.

data56 found it in 42 all-heuristic games on develop `a5a6f1cf6`: all 65
Loremaster prompts were answered yes, seats holding seven or eight cards on two
or three lands among them, which then cast nothing (seed 7710401, turns 3 and 4).

All games: four seats, lockstep, rotation, `--block-grace 0`, turn budget 60,
`GOMAXPROCS=1` per process (#7387). Decks from the `work/s82-cards` dump with its
35 `reversible_card` printings flattened; the `ta11c-*` cube decks (from
`work/tapaudit11-probe`, Standard format removed, deck check bypassed) were built
into the measuring binaries only.

| measurement | tables | seeds | games | result |
|---|---|---|---:|---|
| head to head against the switch off, both seatings (develop `a5a6f1cf6` + the change, the first commit's reading of the question) | T2 `ta11c-15-wbg, ta11c-16-wur, ta11c-17-ubg, ta11c-18-wbr`; T4 `mkc-revenant-recon, ta11c-09-ug, lcc-ahoy-mateys, ta11c-16-wur`; T7 `dsc-death-toll, ta11c-16-wur, blc-family-matters, ta11c-11-ubr` | 7716000 + 100·t + 0…15 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0; pairs 2 / 2 / 44 split; 0 stalls |
| the decision: data56's 12 games of T2 and T4 replayed all-heuristic (the same binary) | T2, T4 | 7710000 + 100·t + 0…5 | 12 | Loremaster yes went from 65 of 65 to 28 of 69; the declines are mostly hands of four to seven on two to five lands; 10 games the same winning chair, 7 on the same turn |
| `boteval strength --seeds 8` (curated) against the pin, develop `cb951e9f5` then the branch | the nightly's three | 1000–1007 | 48 | 30 / 48 on both, 62.5% (48.4–74.8), Elo +89, pairs 9 / 3 / 12; every game the same winner on the same turn |

The suite is 2101 / 2554 on both (pin 770), with the same misses. The games
cannot tell it from noise: one deck holds Loremaster. It is kept because it
removes a clearly wrong answer: an eighth card taken for a turn that then casts
nothing.

The head to head and the replay ran on the first commit, which read the {2} from
the prompt's question. `TestCardTextRegexesOnlyFall` refuses that, so the branch
reads the declared `yes_spell_tax` instead; for Loremaster both give 2. The
curated strength games and the suite above ran on the final branch.
