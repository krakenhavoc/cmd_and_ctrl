# Ninjutsu at the pass bar; Sakashima's Student (#6879, S75)

`Config.NinjutsuPassBar` (`ninjutsu.go`): a ninjutsu in the
declare-blockers step that gains a hit clears `PassThreshold`. A Ninja that
enters as a copy is priced as the best creature it could copy.
`ninjutsu_bar_test.go` covers three cases:

- Mistblade Shinobi's swap for a Thopter token is taken before damage and
  not after it. `heuristic-ninjutsubar` passes it.
- Sakashima's Student is taken with a 6/6 Dragon to copy.
- The Student is declined with nothing to copy.

`TestTheBotDoesNotTradeANinjasHitForAnotherOfTheSameSize` still holds.

**Offered and taken** on table E, 24 all-heuristic games, seeds
13400–13423, `--rotate --lockstep --block-grace 0`. The "before" counts are
#6914's on the same seeds.

| card | before | with the change |
|---|---|---|
| all ninjutsu rows | 29 of 220 | 58 of 296 |
| Mistblade Shinobi | 0 of 77 | 1 of 62 |
| Moon-Circuit Hacker | 2 of 28 | 5 of 44 |
| Sakashima's Student | 0 of 57 | 5 of 18 |
| Ingenious Infiltrator | 2 of 7 | 3 of 10 |

**Games.**

| measurement | seeds | games | result | deals won both seatings (current / other) |
|---|---|---:|---|---|
| `boteval strength --baseline heuristic-ninjutsubar`, table E | 13400–13423 | 48 | 21 / 22, 3 draws, 48.8% (34.6–63.2), Elo −8 (−110 to +94) | 0 / 0, 21 split |
| this change against the pin, table E | 13400–13415 | 32 | 20 / 11, 1 draw, 64.5% (46.9–78.9), Elo +104 (−21 to +229) | 5 / 1, 9 split |

The games are noise. **Suite:** 831 of 1010, no new misses.

| `boteval strength --baseline heuristic-noselection`, tables A and C | 9100–9123 | 96 | 49 / 47, 51.0% (41.2–60.8), Elo +7 (−62 to +76) | 1 / 0, 47 split |
| this change against the pin, curated | 9100–9107 | 48 | 21 / 27, 43.8% (30.7–57.7), Elo −44 | 4 / 7, 13 split |
| develop against the pin, same deals | 9100–9107 | 48 | 22 / 26, 45.8% (32.6–59.7), Elo −29 | 5 / 7, 12 split |

The games are noise: one game apart against the pin on the same deals.

**Suite.** New gated position `eot-select-cc8f4e2c-1210-s3` (table C,
seed 9318, round 7: Dig Through Time delving two, the turn's only cast,
taps the bot out after its land drop; pass). Develop `009b43f68` passes
799 of 1004 and misses it; this change passes 800 of 1004, no other
position changes. The pin passes 444.
