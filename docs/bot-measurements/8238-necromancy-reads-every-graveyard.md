# Necromancy reads every graveyard (#8238, S75)

`Config.EnterReanimateAnyGraveyard` (`enter_reanimate.go`'s
`enterReanimateValue`, beside #7900's `PriceEnterReanimation`; off =
`heuristic-without:EnterReanimateAnyGraveyard`). On in `DefaultConfig`,
off in `BaselineConfig`. The switch is in `config_graveyard.go`.

**What changes.** Necromancy's reanimation is on its enters trigger, and
the trigger targets a creature card in any graveyard. It declared only
`flash_cleanup_sacrifice`, so its cast was priced as a bare enchantment
(+0.90) whatever the graveyards held. It now declares `enters_reanimates:
"creature"` and the new additive `enters_reanimates_any_graveyard`. With
the switch, such a return is priced by the best creature card in every
graveyard, opponents' included, as #7900 prices one from the bot's own. A
cast at instant speed loses the enchantment and the creature at cleanup
(`flash_sacrifice.go`), so there it adds nothing. With the switch off a
card that declares any-graveyard is left out, as before; an own-graveyard
reanimator (Phyrexian Delver) still reads only its own.

**The window.** Seed 9292500 (Planechase, `mkc-deep-clue-sea,
dsc-miracle-worker, lcc-blood-rites, otc-most-wanted`, `--oracle-text`),
replayed on the branch with all four seats the same policy:

| policy | Necromancy offers | casts |
|---|---:|---:|
| `heuristic-without:EnterReanimateAnyGraveyard` (develop) | 22 | 0 |
| `heuristic` (branch) | 18 | 1: turn 11, precombat main, taking an opponent's Drana, Liberator of Malakir |

Both games ended on turn 11 with the same winner, as the issue says: the
miss was not decisive there.

| run | games | on wins | share (95% CI) | pairs same / split | suite |
|---|---:|---:|---|---|---|
| head to head, two seats on vs two `heuristic-without:EnterReanimateAnyGraveyard`, both seatings, `--rotate --lockstep --block-grace 0 --planechase --oracle-text`, turn budget 40, `GOMAXPROCS=1`: the seed 9292500 table, seeds 8238000–015 | 32 | 15 | 46.9% (30.9–63.6%) | 1 / 15 | — |
| `boteval strength --seeds 4 --parallel 1` vs the pin `7f9090ce8b6f`, develop `da5d9c458`'s play | 24 | 15 | 62.5% (42.7–78.8%), Elo +89 | — | 2630 / 2848 |
| the same, branch | 24 | 15 | 62.5% (42.7–78.8%), Elo +89 | — | 2630 / 2848, 0 new misses |

0 stalls and 0 draws. The head to head is noise: the chair won both
seatings of 15 of 16 deals. Against the pin every game had the same
winner on the same turn. Necromancy is one card in one of the four
precons, so the games can't show a gain. The change is kept because it
removes a clearly wrong price (a reanimation priced as a bare
enchantment) and changes nothing else measured.

Tests (`aiseat/heuristic`, `enter_reanimate_any_test.go`):
`TestNecromancyPricesAnOpponentsCreatureCard` adds Drana with the switch
on and not with it off, and empty graveyards keep the bare price.
`TestNecromancyAtInstantSpeedAddsNoReturn` and
`TestOwnGraveyardReanimatorIgnoresOpponents` are the guards.
