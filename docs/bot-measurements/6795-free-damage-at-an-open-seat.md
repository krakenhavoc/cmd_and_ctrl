# Free damage at an open seat (#6795, S75)

`Config.AttackOpenFree` (see
[bot.md](../bot.md#free-damage-at-an-open-seat-is-not-passed-6795-s75)).
All runs: develop `fc6fbe719` plus the change, four seats, lockstep,
rotation, turn budget 60, 2026-12-18 UTC, decks from the `work/s82-cards`
dump with its 35 `reversible_card` printings flattened. Wilson 95%
intervals.

**The windows.** #6795's nine windows were replayed on develop with the
round-11 seating (the same seed, chairs and policies, decision-logged).
Five reached the same board. Four are the issue's mistake and are now
strength positions (`judged`, second tag `attack`, third `open-seat`),
with the pass as the reject: Danitha (w018, `judged-53b1b4e2-576-s1`),
Charming Scoundrel (w032, `judged-70b2916e-642-s1`; the seat whose only
creature is tapped is accepted too), Memnite (w071,
`judged-96b6fd65-383-s0`) and Rabbit Battery (w113,
`judged-75be546e-266-s1`). Each attack priced between +0.02 and +0.23,
under the 0.25 bar. The fifth, Goreclaw (w140), has two untapped
blockers at the seat the judge named, so it is not an open seat on this
board and is left out. The other four games went another way before
their window.

| | develop | with the change | the pin |
|---|---|---|---|
| the four positions | 0 / 4 | 4 / 4 | 3 / 4 |
| judged attack positions (`judged`, second tag `attack`) | 35 / 48 | 39 / 48 | — |
| the whole suite | 729 / 900 | 733 / 900 | 425 / 900 |

No other suite position changes.

**Games.**

| run | seeds | games | result | deals won both ways |
|---|---|---:|---|---|
| head to head, `boteval strength --baseline heuristic-noopenfree`, curated | 1000–1023 | 144 | 74 / 70, 51.4% (43.3–59.4), Elo +10 (−47 to +66) | current 3, baseline 1, 68 split |
| head to head, the same, wide tables | 1000–1015 | 64 | 29 / 31, 4 draws, 48.3% (36.2–60.7), Elo −12 (−99 to +75) | current 1, baseline 2, 27 split, 2 with a draw |
| `boteval strength --seeds 24`, the change against the pin | 1000–1023 | 144 | 88 / 56, 61.1% (53.0–68.7), Elo +79 (+21 to +136) | current 18, pinned 2 |
| `boteval strength --seeds 24`, develop against the pin, the same deals | 1000–1023 | 144 | 86 / 58, 59.7% (51.6–67.4), Elo +68 (+11 to +126) | current 18, pinned 4 |

The head to heads are noise, as a change to a handful of early-turn
windows is. The aggressive decks against the pin: mono-red-aggro 5 / 4
on both builds, mono-white-weenie 10 / 7 (develop 10 / 8),
mono-green-stompy 3 / 4 (develop 4 / 4). The change is kept for the
judged mistake it removes, with no regression in the games or the
suite.
