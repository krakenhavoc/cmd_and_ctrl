# The commander's own cast (#6659, S75)

Round 7 judged the bot's play of its own commander: when to cast and
recast it, equipping it, and commander damage. Measured on develop
`22ed7d590`, the three curated tables, decks from the `work/s82-cards`
dump with its 35 `reversible_card` printings flattened, `--rotate
--lockstep --block-grace 0`, 2026-12-16 UTC.

**What the logs showed.** There were 32 all-heuristic games with decision logs
(B seeds 11000–11015, A 11100–11107, C 11200–11207, no stalls). The
commander was castable at tax 0 and not cast in 41 main-phase windows.
Adeline, Resplendent Cathar waited one to three turns after she was
castable in 9 of 16 seat-games. The zone-change choice was right every
time (104 of 104 sent home; no curated deck recurs its commander from
the graveyard). Every window where a commander's hit was lethal by
commander damage ended in that attack.

**Judged blind.** 50 windows (35 casts and recasts, 6 equips, 8
commander-damage attacks and one more) were judged without the bot's
pick: 34 clear, 16 arguable. Today's heuristic agreed on 19 of the 34. Eleven of
the 15 disagreements are commander casts: Adeline 6, Tatyova before the
land drop or fetch 2, Goreclaw before a big creature 2, Grumgully 1.

**The cause.** The command zone carried no `ability_rows` and no
`purpose`, so a commander's cast was priced as a bare body plus
`CommanderBonus`, whatever it declares. And Adeline's attack trigger
declared nothing, with her `*` power reading 0 off the battlefield.
ADR 0241's third amendment fixes both. The command zone carries the
rows. A new frequency, `you_attack`, and `per_opponent` declare Adeline's
Human for each opponent. `firingRowYield` prices them.
`Config.PriceCommandZoneRows` reads the rows (arena
`heuristic-nocommanderrows` turns it off).

| measurement | result |
|---|---|
| judged windows (34 clear, frozen views given the rows the wire now sends) | 19 → 24 |
| head to head, two seats on against two off, seeds 1000–1031 on each table, both seatings (192 games) | 98 / 94, 51.0% (44.0–58.0), Elo +7 (−42 to +56); won both seatings 11 / 9 |
| commander cast offers passed over, same games | 739 of 1,249 off → 497 of 1,045 on (taken 41% → 52%) |
| Adeline cast offers passed over | 99 of 147 → 59 of 105 |
| strength suite | 34 positions added, passed 24 (the pin 20); all areas 359 of 389, the pin 242 |
| `boteval strength --seeds 32` against the pin (183 of 192 games played before a 30-minute limit, 180 decided) | 109 / 71, 60.6% (53.3–67.4), Elo +74 (+23 to +126); won both seatings 25 / 6; develop in round 6: +58 |

The win rate is noise, but the wrong cast it removes is well beyond
noise. The 34 clear windows are `judged` positions (tags `judged`, the
area, and `commander-cast`, `commander-equip`, `commander-damage` or
`answer-commander`). The 10 still missed are in `known-misses.txt`. Their
issues: #6659 for Tatyova's order, Goreclaw's discount (a cost
modifier, not a firing row), Grumgully and one Adeline window; #6660 for
Council's Judgment, which declares no purpose, and the NetRemoval cap on
a 19/4 Adeline; #3615 for a free Memnite and a Mother of Runes
protection that makes the commander unblockable.

**A God below its devotion (round 9).** Heliod, Sun-Crowned outbid
Adeline on curve in `judged-9cd574ee-398-s3` (8.66 against 5.95)
because a God's cast was priced as its printed 5/5 indestructible body.
`Config.PriceGodDevotion` prices a God cast below its devotion as the
enchantment it enters as (arena `heuristic-nogoddevotion`), and the
window passes. On develop `800e46342` plus the change, curated tables,
seeds 1000–1015, both seatings, lockstep, rotation, 2026-12-17 UTC, no
stalls: against `heuristic-nogoddevotion`, 96 games, 49 / 47, 51.0%
(41.2–60.8), Elo +7 (−62 to +76), deals won both ways 1 / 0; against the
pin, 58 / 38, 60.4% (50.4–69.6), Elo +73 (+3 to +144), with one game of
96 won by the other side than on develop (develop 59 / 37 on the same
deals).
