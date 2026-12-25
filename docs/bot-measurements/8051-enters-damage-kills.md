# An enters trigger's damage kill is priced (#8051, S75)

**The miss.** data79 played 24 precon games on develop `bbb24f82a` (roll-up
76). Skysovereign, Consul Flagship ("Whenever Skysovereign enters or
attacks, it deals 3 damage to target creature or planeswalker an opponent
controls") was a flat +1.90 "cast permanent" in all 22 windows that offered
it, on every board. In seed 7979303, round 7, seat 0 (`mkc-blame-game`) cast
Mastery of the Unseen (+5.74 plan) over a Skysovereign whose trigger kills
heuristic1's commander Zinnia, Valley's Voice (an 8/3). The trigger's row
declares its damage, but the cast is priced by the card's own purpose, and
no `Enters*` field (#7040, #7716, #7986) covered damage.

**The change.** The additive `Purpose.EntersDamagesCreature` (wire
`enters_damages_creature`, listed in `protocol_ts_missing.txt`) is the
damage an enters (or enters-or-attacks) trigger deals one target creature an
opponent controls. Skysovereign (3), Annie Joins Up (5), Lava-Field Overlord
(4) and Nova Hellkite (1) declare it. A "target creature" trigger that may
have to hit the bot's own creature (Flametongue Kavu) declares nothing.
`Config.PriceEnterDamage` (`enter_damage.go`, one hook in `fuel.go` beside
`enterExileEachValue`) prices the best opposing creature the damage kills
(`damageKills`, the card as the source) as a removal spell's pick on it. No
kill means no price. Off is `heuristic-without:PriceEnterDamage`.

**Measured** on develop `bbb24f82a` plus this branch:

| measure | result |
|---|---|
| the seed 7979303 window, replayed offline with the field on Skysovereign | was `Cast Mastery of the Unseen`; now `Cast Skysovereign, Consul Flagship` (plan +9.48, then Mastery) |
| head to head, switch on vs off: two seats each, both seatings (policies swapped on the same decks and seeds), lockstep, turn budget 40, `--block-grace 0`, data79's T3 (`otc-grand-larceny, mkc-blame-game, blc-family-matters, lcc-ahoy-mateys`), seeds 7979500–523 | 22 / 48, 45.8% (32.6–59.7); pairs 2 same (both off) / 22 split; 0 stalls. Skysovereign cast / offered: on 7 / 21, off 2 / 53 |
| `boteval strength --current heuristic --baseline heuristic-without:PriceEnterDamage --tables precon --seeds 4` | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 same / 24 split; 0 stalls |
| `boteval strength --seeds 4` against the pin | 16 / 24, 66.7% (46.7–82.0), Elo +120; pairs 5 / 1 / 6 split (develop's numbers) |
| strength suite | 2567 of 2790; develop misses only the new `mana-20cab9c1-1236-s0` |

The two same-winner deals of the T3 run (7979503, 7979517) are games where
Skysovereign was cast with the switch on and the game then went another way.
7979517 was replayed with decision logs. The on seat cast Skysovereign at
+8.79 in round 6, killing a 3/3 flying Skycat Sovereign over Skeleton Crew
(+4.06), which is a sound cast. Both deals are inside the interval.

`mana-20cab9c1-1236-s0` is the seed 7979303 window. Its frozen view's
Skysovereign carries `enters_damages_creature`, as the catalog now declares.

**What the games can't show.** Four cards declare the field, and only
Skysovereign is in the precon decks played, so the games are noise. The fix
is kept because it removes a clearly wrong price (a removal creature priced
as a vanilla body) and the suite and pin are unchanged.
