# An idle rock in the first main phase (#6835, S75)

Round 11's judged study (#3615) had mono-blue-artifacts pass its first
main phase with Fellwar Stone in hand, seven mana open, Aetherize and Swan
Song in hand and Sai, Master Thopterist out (seed 24205, round 7,
`judged-9aa47bd8-1220-s1`). `IdleLateRocks` casts such a rock only in the
turn's last main phase; the same board moved to the second main phase
casts it (`cast idle mana source`). `Config.IdleRockFirstMain`
(`idle_rock_first_main.go`) makes the first main phase an idle-rock window
too, when the rock leaves the mana every instant and flash card in hand
costs together, plus the dearest activation on offer that needs no
sorcery timing and costs only mana and taps. It amends ADR 0126's
2026-10-09 amendment. The judged window passes, and so does
`judged-6ceada08-1053-s1` (Chromatic Lantern rather than holding its mana,
round 11's wide tables), whose known-miss line goes with it.

Measured on develop `49a28e9e7` plus the change (and the round's two
sibling rules on both sides), 2026-12-18 UTC, lockstep, turn budget 60,
Wilson 95% intervals:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `boteval strength --baseline heuristic-lateidlerock` | 1000–1023 | 144 | 73 / 71, 50.7% (42.6–58.7), Elo +5 (−52 to +61) | 1 current, 0 baseline, 71 split |
| `boteval strength --seeds 8`, develop `11a61a107` plus the change, against the pin | 1000–1007 | 48 | 34 / 14, 70.8% (56.8–81.8), Elo +154 (+48 to +261) | 10 current, 0 pinned, 14 split |
| head to head on the wide tables, `--tables wide --baseline heuristic-lateidlerock`, develop `11a61a107` plus the change | 1000–1011 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44 (−54 to +141) | 3 current, 0 baseline, 21 split |

No run detects a difference, and every deal pair one policy won both ways
went to the change. The strength suite goes from 813 to 815 of 1005 on
develop `11a61a107` (the pin 443): the two judged positions above.
