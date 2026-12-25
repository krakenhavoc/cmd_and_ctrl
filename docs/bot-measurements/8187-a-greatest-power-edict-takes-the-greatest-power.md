# A greatest-power edict takes the greatest power (#8187, bot113)

bot113 (#3615) played 32 all-heuristic four-seat Commander games with
planeswalkers on develop `7a1829317` (roll-up 88), seeds 11300000 + 100·t + g. The
tables are listed in `8186-a-plus-before-the-cast-yields-to-its-own-minus.md`.
**In seed 11300300, rounds 13–15, the `dsc-death-toll` seat was heads-up with
Professor Onyx on 5, 6 and 7. Its −3 ("Each opponent sacrifices a creature with
the greatest power among creatures that player controls") was priced +0.15,
+0.15 and +1.35. The opponent had a Bird at 8/8, then 16/16, beside 1/1s.
The +1 (+0.90) was taken each time, and in round 14 the 16/16 attacked Onyx.**

**The cause.** `Config.PriceEdictRows` (`edict_row.go`) prices every
"Each opponent sacrifices a creature" row with `edictValue(1)`: each
opponent's least valuable creature, the victim's choice under a plain
edict. Onyx's victim is not a choice. It is the greatest power, with a
choice only among a tie (CR 701.21a), and the file priced that "at a
floor".

**The change.** `Config.PriceGreatestPowerEdict` (`edict_row.go`'s
`greatestPowerEdictValue`; off is
`heuristic-without:PriceGreatestPowerEdict`) prices such a row by each
live opponent's creatures of the greatest power, the least valuable of
them when there's a tie. A plain edict keeps the old price.

| measurement | result |
|---|---|
| unit tests (`edict_row_test.go`): `TestOnyxEdictTakesTheGreatestPower8187` (a 16/16 beside two 1/1s and a 0/3) and `TestOnyxEdictSmallGreatestPowerStaysIdle8187` (a 3/3 token) | on: the −3 at the 16/16, off: the +1. A 3/3 token is still left alone |
| replay of the audit's 559 main-phase windows with a loyalty ability on offer (32 decision-logged games) | 12 change, every one to Onyx's −3 at a creature of 6 or more power (+3.20 to +45.00) |
| head to head: two `heuristic` vs two `heuristic-without:PriceGreatestPowerEdict` on `dsc-endless-punishment, dsc-death-toll, m3c-tricky-terrain, blc-peace-offering` (11320000–007), the dsc precons (11320100–107) and `atraxa-superfriends, blc-peace-offering, blc-animated-army, dsc-death-toll` (11320200–207), both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1` | on 24 / 48, 50.0% (Wilson 36.4–63.6%). Same policy won both seatings: on 0, off 0, 24 split. Every deal played out the same in both seatings: Onyx was cast in only 6 of the 48 games |
| `boteval strength --seeds 4` (curated tables, flattened `work/s82-cards` dump) against the pin `7f9090ce8b6f` | identical to develop `7a1829317` game for game: 16 / 24 (66.7%, 46.7–82.0%), Elo +120, pairs 6 same (current 5, pin 1) / 6 split, 0 stalls |
| strength suite | 2630 / 2848 on both, 0 new misses |

It is kept because it removes a clearly wrong decision and changes nothing
else measured. The games can't show it: Onyx is one card in two precons,
and it rarely met a lone big creature in these deals.
