# A mass goad at a team table (#8814)

**Change.** `Config.TeamMassGoad` (`team_mass_goad.go`). At a table where the bot
has a teammate, a mass goad gets no "attack turned away" share for a creature whose
controller can attack only the bot's team. A teammate's creature isn't goaded. When
the goaded power that can reach a teammate, inside its controller's range of
influence, is at least that teammate's life, the cast is priced as the heads-up
forced attack is. Without it: `heuristic-without:TeamMassGoad`. The entry is
[docs/bot/8814-a-mass-goad-at-a-team-table.md](../bot/8814-a-mass-goad-at-a-team-table.md).

All runs: develop `ab4f50e11` (roll-up 133) plus the change, every seat a
`heuristic` variant, `--rotate --lockstep --block-grace 0 --oracle-text`, turn budget
40. Cards came from the `work/s82-cards` dump, with its 35 `reversible_card`
printings flattened.

## The window

judged109, Emperor, seed 10900001, round 7. The decks were blc-squirreled-away,
dsc-endless-punishment and lcc-ahoy-mateys against m3c-creative-energy,
mkc-blame-game and otc-desert-bloom. Seat 1 was team 1's emperor, with every
creature it had deployed. Its general on seat 2 was on 7 life. The other team's
general on seat 3, the only player seated within 1 of seat 2, had about 60 power on
the battlefield.

| policy | choice | price |
|---|---|---:|
| develop | Cast Taunt from the Rampart | +66.84 (next best: +6.27) |
| with the switch | Pass, holding Unexplained Absence for the other team's turn | +8.13 over Anya, Merciless Angel (+6.27) |

## Head to head

Three seats with the switch against three without it at Emperor, and two against
two at Two-Headed Giant. Every deal was played in both seatings: the same seeds,
with the teams' policies swapped. mkc-blame-game, the curated deck holding Taunt from
the Rampart and Disrupt Decorum, is on both teams.

| table | decks (each team) | seeds | games | switch won | share | Wilson 95% | deals won both ways: switch / old / split |
|---|---|---|---:|---:|---:|---|---|
| Emperor | mkc-blame-game, otc-desert-bloom, lcc-blood-rites | 10910000–011 | 24 | 13 | 54.2% | 35.1–72.1% | 1 / 0 / 11 |
| Two-Headed Giant | mkc-blame-game, dsc-endless-punishment | 10920000–015 | 32 | 16 | 50.0% | 33.6–66.4% | 0 / 0 / 16 |

Both are inside noise. Every 2HG deal split, so the switch changed no 2HG game's
winner. At Emperor, Taunt and Decorum came up in both seatings. The switch removes a
price that was wrong, and it costs nothing measurable.

## Against the pin

`boteval strength --seeds 4`: 14 of 24, 58.3% (38.8–75.5%), Elo +58, with the same
winners and turns as develop. Suite: 2762 of 2956 on both, 0 new misses.
