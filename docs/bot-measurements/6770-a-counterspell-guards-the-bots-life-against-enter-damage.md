# A counterspell guards the bot's life against enter damage (#6770, S75)

judged22's `judged-6bb72890-1725-s0` (blc-peace-offering, seed 196703,
round 10): at 1 life against Impact Tremors and Purphoros, with Arcane
Denial in hand and Plains, Glacial Fortress and Island untapped, the bot
equipped Sword of the Squeak for {2} (+0.90; the Sword gave +0/+0) and
could no longer cast Denial. Any creature the opponent cast would have
killed it. The counter's hold was its ordinary share, one opponent's 0.3
chance at a quarter of `CounterValue`. **The change** is in
[bot.md](../bot.md#mana-held-up-for-an-instant-6596-s75):
`Config.CounterGuardsLife` (`life_guard.go`) holds a counterspell at
`KillGuardValue` while an opponent with cards has creature-enter damage
of at least the bot's life. The position now passes ("hold up: 2 mana for
Arcane Denial (+5.60) over activate (+0.90)").
`TestCounterspellGuardsLifeAgainstEnterDamage` fails with the switch off;
`TestCounterspellGuardsLifeOnlyWhenItKills` and
`TestCounterspellGuardsLifeNotAgainstAnEmptyHand` pin its limits.

Measured on the same base as the Oblivion Sower section above, with it:

| run | tables | seeds | games | result | deals won both seatings |
|---|---|---|---:|---|---|
| head to head against `heuristic-nolifeguard` | mono-red-aggro (Purphoros, Impact Tremors) against counterspell decks: azorius-counters, dimir-ninjas, esper-control; group-hug, blc-peace-offering, otc-quick-draw | 241000–241011 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 0 / 0, 24 split |
| head to head against `heuristic-nolifeguard` | curated | 241100–241107 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 0 / 0, 24 split |
| `boteval strength --seeds 4` against the pin, with it | curated | 242000–242003 | 24 | 16 / 8, 66.7% (46.7–82.0), Elo +120 | the same 24 winners as without it; one game ended on turn 9, not 8 |
| strength suite | | | 1,514 positions | 1294 with it, 1293 without; no new miss | |

The head to heads are exact mirrors: the bot at its last few points of
life against an opponent's enter payoffs, with a counter in hand, is
rare. The change is kept because it removes a clearly wrong decision
with no regression in games or the suite.
