# A partial sweep counts its deaths (#9144, S75)

`Config.CountPartialSweepDeaths` (`sweep_partial_deaths.go`; off =
`heuristic-without:CountPartialSweepDeaths`), measured on develop `dbc15839be`
with `boteval strength`, lockstep, turn budget 60, Scryfall's default cards of
2026-12-27. The head-to-head tables were chosen to hold partial sweeps
(Kindred Dominance, Promise of Loyalty, Nevinyrral's Disk, Chain Reaction)
beside death drains (Blood Artist, Cruel Celebrant, Falkenrath Noble).

| run | games | on wins | share (95% CI) | deals |
|---|---:|---:|---|---|
| on vs off: `dimir-ninjas, golgari-reanimator, mardu-vampires, jund-landfall`, seeds 9144000–023 | 48 | 24 | 50.0% (36.4–63.6%) | all 24 split |
| on vs off: `mkc-blame-game, otc-quick-draw, lcc-blood-rites, blc-peace-offering`, seeds 9144000–023 | 48 | 23 | 47.9% (34.5–61.7%) | 23 split, 1 won by off |
| on vs off, both | 96 | 47 | 49.0% (39.2–58.8%), Elo −7 | 47 split, 1 won by off |
| on vs the pin `7f9090ce8b6f`, curated, seeds 1000–1003 | 24 | 14 | 58.3% (38.8–75.5%) | current 3, pin 1, 8 split |
| off vs the pin, the same deals | 24 | 14 | 58.3% (38.8–75.5%) | the same |

Strength suite: 2768 of 2959, 0 new misses.

**What the games show.** No difference is detectable, and the interval is
wide. In only two of the 48 deals did the two seatings end differently at all
(seeds 9144008 and 9144012, second table). Replayed with every seat on and then
every seat off, both first differ at a decision of the Peace Offering seat,
which holds Promise of Loyalty (every player keeps one creature) against Blood
Rites' Vampires:

- 9144008, turn 8: off casts Promise of Loyalty first (+4.42), into Cruel
  Celebrant and Clavileño's Vampires. On plays Squirrel Sovereign and Pollywog
  Prodigy (+3.59) and keeps it.
- 9144012, turn 5: on plays Llanowar Loamspeaker for next turn's Whiptongue
  Hydra, and off plays Nissa.

**What they can't show.** No game reached the board the issue is about, a
partial sweep whose drains could kill the bot. The unit tests hold it
(`heuristic/sweep_partial_deaths_internal_test.go`): 14 creatures beside
Cauldron of Essence cost 7 life at 14 life, and the sweep is refused at 7.
