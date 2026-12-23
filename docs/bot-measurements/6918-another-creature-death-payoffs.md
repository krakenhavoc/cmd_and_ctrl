# "Another creature" death payoffs (#6918, S75)

From #3615's round 13 lost games: Syr Konrad, the Grim ("whenever
**another** creature dies") was counted on his own death in the drain kill
search, so the bot sacrificed him to its own outlet for a drain he no
longer made (A 13016 sw round 8, twice; A 13020 sw; A 13029 sw). Eighteen
"another creature" payoffs now declare `death_payoff_others_only`, and
`Config.DrainOthersOnly` (bot.md [Death drains](../bot.md#death-drains-6610-6595-s75))
stops counting their own death. `death_drain_test.go` pins it: two Goats
and Konrad drain 2, not 3, so a seat at 3 is out of reach and a seat at 2
dies to the Goats; with Konrad alone the bot never feeds him to the
outlet. `others-only-d638d5c8-1379-s3` is the A 13016 sw window, replayed
on develop `2c5df9b77` with decision logs and Konrad's view carrying the
new declaration: Altar's Reap on Woe Strider (Konrad pings the last
opponent dead) or Butcher of Malakir, never Konrad to the outlet. It
passes; develop sacrificed Konrad there.

Measured on develop `a50bef6da` plus the change, 2026-12-18 UTC, curated
tables, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened, lockstep, rotation, turn budget 60,
Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `--baseline heuristic-noothersonly` | 1000–1015 | 96 | 47 / 47, 50.0% (40.1–59.9), Elo +0, 2 draws | none: 47 split, 1 with a draw |
| `boteval strength --seeds 8`, against the pin | 1000–1007 | 48 | 33 / 15, 68.8% (54.7–80.1), Elo +137 (+33 to +241) | 9 current, 0 pinned, 15 split |

The head to head is an exact mirror: no curated deal reached a Konrad
sacrifice. The change is kept for the decision it fixes, with no
regression in the games or the suite (813 of 1005 before the new position,
the pin 443).
