# A wipe prices a swept commander at its recast, and thins its reserve for a real board (#8512)

2026-12-27 UTC, develop `ab4f50e11` plus the branch (`feat/bot-r11-bot230-1`).
Switches: `Config.SweepCommanderRecast` and `Config.WipeReserveThinsOnBoards`
(`sweep_commander.go`). Card data: the `work/s82-cards` dump with its 35
`reversible_card` printings flattened.

## What changed

`sweepValueFor` charged an opposing commander its whole board value, where spot
removal prices it at what its owner pays to have it back (#2679, #6719): it goes
to the command zone and is cast again (CR 903.9a, 903.9b). So Austere Command was
cast on turn 5 against full hands to kill a lone Meren of Clan Nel Toth
(`judged-bb5bbf6f-651-s0`, `cast wipe (+0.53)`).

- **`SweepCommanderRecast`** prices an opposing commander its owner controls, in a
  sweep, at `min(whole body, max(tax and a turn, recast))`, the price
  `commander_pick.go` uses in a target prompt. The bot's own commander keeps its
  whole value.
- **`WipeReserveThinsOnBoards`**: the first switch alone (judged94's last try)
  tipped `counted-sweep-5b90cd0c-1019-s1` into a pass. Showstopping Surprise
  takes 7 of 10 opposing creatures there, Kaust among them, and fell from +1.54
  to +1.24, under the 1.50 instant bar, because #6658's reserve charged seven
  creatures the same as one. The reserve now pays `20 / worth` of itself once the
  opposing creatures a sweep removes are worth more than 20 (a commander counted
  at its recast). It is a worth, not a count. A count of more than 3 creatures was
  tried first. It made Toxic Deluge for X=3 on four mana creatures (about 9.5)
  and a Blasphemous Act that kills three of the bot's own creatures into casts
  (`judged-46f4f633-430-s3`, `judged-2d9fb3ec-906-s0`), so it was dropped.

| position | develop | `SweepCommanderRecast` only | both (this branch) |
|---|---|---|---|
| `judged-bb5bbf6f-651-s0` (Austere Command, lone Meren) | cast wipe +0.53 (miss) | pass; wipe −0.45 | **pass**; wipe −0.45 |
| `counted-sweep-5b90cd0c-1019-s1` (Showstopping Surprise, 7 creatures) | cast +1.54 | **pass** (miss); wipe +1.24 | **cast**; wipe +1.84 |

## Games and suite

| measurement | develop | this branch |
|---|---|---|
| head to head, two seats on, two with both switches off (`heuristic-without:SweepCommanderRecast+WipeReserveThinsOnBoards`), each deal in both seatings, seeds 8512300–315, tables `esper-control, azorius-counters, mono-black-aristocrats, golgari-reanimator` and `mardu-vampires, otc-most-wanted, blc-peace-offering, esper-control` | — | **33 / 64, 51.6% (Wilson 39.6–63.4%), Elo +11 (−73 to +95)**. Pairs: branch won both seatings 1, baseline 0, split 31. By table: 16 / 32 and 17 / 32 |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 14 / 24, Elo +58 | **the same 24 games** (winner and turn for every table, seed and seating) |
| strength suite | 2762 / 2956 | **2763 / 2956**, 0 new misses (`judged-bb5bbf6f-651-s0` leaves `known-misses/`) |

Two switch-attribution tests now turn the new switches off as well, because each
switch also casts that test's wipe on its own: #6699's Damnation
(`judged-b7662ab8-832-s1`, `WipeReserveThinsOnBoards`) and #6722's Blasphemous Act
(`judged-f855b256-1803-s3`, `SweepCommanderRecast`, as #8078's and #8116's
switches already were there).

## What the games can't show

The switches fire only on a declared sweep: a commander among what it takes, or
opposing creatures worth more than 20. The head to head shows no measurable
change in results (31 of 32 deals split by seating). The fix is kept because it
removes a clearly wrong wipe and changes nothing else that was measured. The 20 is
set from the suite's windows (wiped boards of 3 to 10 waited, the 26.6 one is
cast), not tuned on games.
