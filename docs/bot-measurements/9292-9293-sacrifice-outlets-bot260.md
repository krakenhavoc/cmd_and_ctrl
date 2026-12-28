# Sacrifice outlets: a held removal before a sacrifice, and an enters trigger's destroy (bot260, #9292, #9293)

bot260's sacrifice-outlet audit (#3615 round 11, A) on develop `6c1a0b8d3`.

## The audit

I played 24 all-heuristic four-seat games with
`--rotate --lockstep --block-grace 0 --decision-log-mode all --oracle-text`
and cards from the `work/s82-cards` dump (35 `reversible_card` printings
flattened). There were 0 stalls. The audit games were run with
`--no-tally`.

| table | decks | seeds |
|---|---|---|
| T1 | mono-black-aristocrats, esper-control, orzhov-aristocrats, golgari-reanimator | 2600100–107 |
| T2 | dsc-death-toll, blc-squirreled-away, lcc-blood-rites, esper-control | 2600200–207 |
| T3 | orzhov-aristocrats, mono-black-aristocrats, blc-peace-offering, dsc-death-toll | 2600300–307 |

I read every outlet activation (134), every edict pick (103), and every
window where an opponent's item targeted the bot's creature and an outlet
could sacrifice it (25 taken, 16 passed).

- **Sacrificing in response to removal:** 25 of 41 windows took it: Hero's
  Downfall, Swords, Infernal Grasp, Despark, Stroke of Midnight, and
  creatures under Damnation, Toxic Deluge and Living Death. Of the 16 passes,
  5 were Noxious Gearhulk's trigger (**#9293**). The others were sound: a
  bounce mode, a −1/−1 counter that doesn't kill, Heroic Intervention, and
  small tokens.
- **Picking the fodder:** under a sweep, every pick was among creatures
  dying anyway. The commander was given only when it was doomed or the
  edict left no better choice. One edict pick was wrong: Nadier's
  Nightblade beside two Spirit tokens (**#9296**, filed).
- **Sacrificing for no gain:** one window (**#9292**). Teysa, Orzhov Scion
  spent the whole board, commander included, on the Avenger of Zendikar
  that a held Generous Gift was waiting for.

## The fixes

| switch | file | window | off | on |
|---|---|---|---|---|
| `HeldRemovalBeforeSacrifice` (#9292) | `held_removal_sacrifice.go` | 2600102 r11 seat 0, `testdata/bot260-teysa-over-held-gift.json.gz` | Teysa's activation (+87.35) | Cast Generous Gift at Avenger (+99.92) |
| `EntersRemovalDooms` (#9293) | `enters_removal_dooms.go` | 2600101 r8 seat 3, `testdata/bot260-gearhulk-at-sun-titan.json.gz` | pass (Spawning Pit −1.28) | Spawning Pit sacrifices Sun Titan (+0.50) |

## Measured

| measurement | result |
|---|---|
| head to head, both switches against `heuristic-without:HeldRemovalBeforeSacrifice+EntersRemovalDooms`, T1–T3, seeds 2601000–007, both seatings (48 games) | 24/48, 50.0% (Wilson 36.4–63.6%), Elo +0. Pairs: 0 won by on in both seatings, 0 by off, 24 split. 0 stalls |
| `boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f` | 14/24, 58.3% (38.8–75.5%), Elo +58 (−79 to +196). Pairs 3/1/8 |
| strength suite | 2769/2960 (judged 2363/2554), 0 new misses |
| T1 replayed on the branch (2600100–107) | 8/8 same winners. Gift-over-Teysa window 1 → 0, with the Gift cast. Gearhulk windows passed with an activated outlet 3 → 0 (Sun Titan and Teysa now sacrificed; Kokusho's game diverged first). The 2 Ashnod's Altar windows in 2600106 still pass: a mana ability's sacrifice reads doom only for an exile (#6850), and the float there was worth −0.50 |

Both switches remove a clearly wrong decision. Neither moved a result,
because the windows are rare.
