# A counter war is fought by its stake (#8483, bot177)

`Config.CounterWarByStake` (`counter_war_stake.go`). Off:
`heuristic-without:CounterWarByStake`. Entry:
[`../bot/8483-a-counter-war-is-fought-by-stake.md`](../bot/8483-a-counter-war-is-fought-by-stake.md).

All runs are on develop `4a4ba2659` (roll-up 113), with the flattened
`work/s82-cards` dump (35 `reversible_card` printings flattened), lockstep, and
Go 1.27.5.

| measure | develop | branch |
|---|---|---|
| the window: seed 1770000 (`esper-control, izzet-spellslinger, mono-blue-artifacts, simic-ramp`), turn 5, seat 2, Fierce Guardianship at its Wayfarer's Bauble | `Cast Counterspell targeting Fierce Guardianship` (+3.00) | `Pass priority`, holding the Counterspell (the Bauble's stake is 1.60, below the 2.00 bar) |
| the bot's other wars in the audit games: over its own Day of Judgment (seed 1770002, turn 7), Dig Through Time (1771006, turn 6), Mystic Confluence (1770004, turn 10) and Arc Trail (1770008, turn 6) | fought | fought, the same cast in each |
| head to head, on vs off, both seatings, turn budget 40: `esper-control, izzet-spellslinger, mono-blue-artifacts, simic-ramp`, seeds 1775000–015 | — | 17 / 32, 53.1% (Wilson 36.4–69.1) |
| the same, `esper-control, izzet-spellslinger, mono-red-aggro, wubrg-dragons`, seeds 1775100–115 | — | 15 / 32, 46.9% (Wilson 30.9–63.6) |
| both tables | — | **32 / 64, 50.0% (Wilson 38.1–61.9)**. Pairs: on won both seatings 1, off won both 1, split 30, drawn 0. 0 stalls. 29 of 32 deals played the same length in both seatings |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 14 / 24, 58.3% (38.8–75.5), Elo +58 | **the same, game by game (24 of 24)** |
| strength suite | 2714 / 2912 | 2714 / 2912, 0 new misses |

**Why it is kept.** A war over a cheap spell of the bot's is rare: the switch
changed the game in at most 3 of 32 deals. The games are noise, as expected. The
fix removes a clearly wrong decision, a hard counter spent to keep a one-mana rock,
and leaves the strength games and the suite as they were.

**The suite position it nearly broke.** judged-c5f40132-1937-s3 (Force of
Negation at Swan Song to save the bot's Aetherize, one on one, with a huge board
attacking) failed with the first version of the rule. Aetherize's bounce prices
only 2.32 as a sweep, and the stake was 2.40 against a bar of 3.00. An
attacking-creatures sweep is now never kept while a creature attacks the bot,
because a combat answer has no later, and the position passes again.

**What the games can't show.** Whether the bar should be the full
`KeepCounterThreat`, or lower for a war: the counter that's kept gives up the
bot's own card, not only a threat that could be answered later. The rule takes the
bar as it stands.
