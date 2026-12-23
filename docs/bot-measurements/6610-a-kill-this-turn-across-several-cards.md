# A kill this turn across several cards (#6610, S75)

Six judged windows (#3615) showed the heuristic missing kills no single
card makes. `Config.SearchLethal` (`heuristic/lethal_search.go`, the rule
in [bot.md](../bot.md#a-kill-this-turn-across-several-cards-6610-s75))
searches the bot's own main phase for a set of casts whose burn, drains,
cast triggers and team pumps kill an opponent with an all-in attack,
within its mana, and sends spare attackers when the declared swing
already kills every opponent left. Cards declare what the search reads:
`cast_payoff` on ten "whenever you cast" rows (Kessig Flamebreather,
Firebrand Archer, Coruscation Mage, Vivi Ornitier, Firespitter Whelp,
Guttersnipe, Electrostatic Field, Erebor Flamesmith, Fiery Inscription,
Y'shtola, Night's Blessed), `instant_sorcery_extra_triggers` on Veyran,
and `team_pump` on each mode of Akroma's Will. The strength suite's
frozen views now carry these and Exsanguinate's
`lose_life_each_opponent_x`, as a live view of the same window does (146
position files, additive, as the help-opp re-capture was).

All runs: develop `43f689f79`, the dump from `work/s82-cards` with its 35
`reversible_card` printings flattened, 2026-12-15 UTC, no stalls.

| window | before | now |
|---|---|---|
| `judged-b0392f5b-1613-s0` | Mystic Confluence bouncing its own Sun Titan | Exsanguinate X=8: 8 + Y'shtola's 2 + 12 unblocked (0 to spare) |
| `judged-74184ca2-1332-s0` | All That Glitters on Ziatora | Akroma's Will, both modes (21 to spare) |
| `judged-703686f5-1872-s0` | Talrand | Kessig Flamebreather, then Firebrand Archer, then Lightning Strike (1 to spare) |
| `judged-df04bd5c-1180-s3` | pass | the spare 1/1s at heuristic2 |
| `judged-ebe19919-1539-s0` | Sorin | still Sorin: death drains and a free sacrifice outlet are not in the search |
| `judged-90f1fdbc-931-s0` | Adeline at heuristic1 | unchanged: by count the wide swing connects for 15 of heuristic3's 17 through Goreclaw and the Druid, so the label needs a second look |

The suite is 295 of 310 (judged 37 of 52; develop 291, the pin 214); the four
fixed positions leave `known-misses.txt`.

**The line in games.** 48 all-heuristic games with decision logs, 16 on
each curated table (seeds 9800–9815, `--rotate --lockstep`): 25 lines
were cast. In 13 the target was dead by the next turn, and in 10 the game
ended that turn. Of the 2 that failed, one was answered by an opponent's
Path to Exile. In the other, with the bot's own Withering Torment on the
stack, the ordinary scorer cast Mystic Confluence to bounce its own
Sphinx and Damn on its own Y'shtola: the window
`judged-b0392f5b-1613-s0` caught that mispricing, and it is outside the
search. A first version counted the attack after Damnation, a Mystic
Confluence aimed at the bot's own creatures, the mana creatures that paid
for a Craterhoof, and a Phyrexian Hydra's infect as life; each has a
test. 156 attack windows sent a spare attacker into a swing that already
won the game.

| Measure | Games | Result |
|---|---:|---|
| head to head against `heuristic-nolethalsearch`, seeds 1000–1031 | 192 | 100 / 92, 52.1% (45.0–59.0), Elo +14 (−35 to +64); deal pairs won both ways 5 to 1 |
| against `heuristic-pinned` (`7f9090ce8`), seeds 1000–1031 | 192 | 106 / 86, 55.2% (48.1–62.1), Elo +36 (−13 to +86); pairs 21 to 11 |
| develop alone against the pin, the same deals | 192 | 107 / 85, 55.7% (48.7–62.6), Elo +40; pairs 22 to 11 |

The games cannot tell the change apart: a kill line comes up about once
every two games. It is kept for the decisions it fixes, with no
regression in the suite or the games.

**Cost.** The search runs only when every piece together, mana aside,
could kill some seat, over at most 8 cards, 4 moves each and sets of 4.
`TestPerMoveCost` (`AISEAT_PERF=1`, seeds 7354, 1001 and 2002, the same
moves on both builds) averaged 2.73 ms a move on develop and 2.72 with
the search over six runs each, with about 10 more allocations a move.
Deciding each of the 309 strength positions 20 times took 278–298 µs a
main-phase decision with the search on and off alike. Decision logs
stayed on the cloud machine.
