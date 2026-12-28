# The opening-hand checks read a named fetch as its types' colours (#9935, S75)

`Config.KeepReadsFetchTypes` (`mulligan_fetch_types.go`; off =
`heuristic-without:KeepReadsFetchTypes`) is on in `DefaultConfig` and off in
`BaselineConfig`. The field is in `config_hand.go`, after
`KeepReadsSplitHalves`. bot298's mulligan audit found the problem (#3615,
round 11).

**What changes.** The opening-hand checks read a land with no mana ability on
the view as any colour. That is right for Prismatic Vista or Evolving Wilds
("a basic land card") and wrong for a fetch that names its land types. With
the switch on, a land whose land-search rows all name basic land types counts
as those types' colours only: Polluted Delta is blue or black. A row that
names no type stays any colour. The reading feeds `castableByLands` (the keep
tests and the bottom pick's no-play cost) and the London bottom's colour
cover. Seed 305000 seat 3 (wubrg-dragons, develop `fbb733bd6`) kept Plains,
Polluted Delta, Birds of Paradise and Nature's Lore out of mulligans and
counted the Delta as a green source. The arena's hand view of Polluted Delta
carries the row the switch reads: `Search your library for an Island or Swamp
card`, purpose `lands: 1`.

**Head to head.** `boteval strength --tables curated --seeds 12 --seed 299000
--baseline heuristic-without:KeepReadsFetchTypes`, on develop `fbb733bd6` plus
this change: lockstep, rotation, turn budget 60, each deal in both seatings.

| tables | games | switch on wins | share (95% CI) | Elo | deals won by one side in both seatings | stalls |
|---|---:|---:|---|---|---:|---:|
| curated, seeds 299000–299011 | 72 | 36 | 50.0% (38.7–61.3) | +0 (−80 to +80) | 0 of 36 | 0 |

Every pair split: no game on these deals reached a hand where the reading
changed a keep or a bottom. The mulligan audit base games (seeds 298000–308000,
`MULLAUDIT_GAMES=1`, every precon, curated and wide table, 44 seats) made the
same choices with the switch on and off. Seed 305000 seat 3 still bottoms
Nature's Lore: out of mulligans, with Birds, Nature's Lore and Dromoka all
needing green, no one-card bottom can cover the colour. A typed fetch beside
spells of a colour it can't find is rare on these tables, so the games can
show no harm but can't show a gain.

**Against the pin.** The strength suite is 2804 of 2993 with the switch on
and on develop alike, with 0 new misses.

**Kept** because it replaces a wrong reading of the hand. A two-land hand of
Plains, Polluted Delta and green spells was kept as castable, and is now a
free mulligan (`TestMulliganReadsPollutedDeltaAsBlueOrBlack`,
`TestMulliganReadsTheSeed305000HandWithNoGreenSource`).

**What it can't see.** A fetch finds any land with the named type, and a
typed dual (Breeding Pool is a Forest Island) can make a colour the type
doesn't. The library is hidden, so the check reads only the basic types.
