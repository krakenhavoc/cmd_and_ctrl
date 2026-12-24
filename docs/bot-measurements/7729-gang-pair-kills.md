# Two additions that complete a block's kill (#7729, S75)

**Change.** Two switches, both on:

- `Config.BlockGangPairKills` (`block_pair.go`): `BlockPairKills` also prices a
  one-creature addition to an attacker something already blocks as the first
  of two offered additions that complete the kill, less what the two add to the
  block's losses. In `judged-cd78457d-2571-s1` Vizier of the Anointed and
  Blistercoil Weird join Yargle on the 6/6 B'Elanna Torres (3 + 2 + 1 is her
  toughness); the bot said "Done blocking".
- `Config.CounterDamageDoublers` (`damage_bonus.go`, `block_own_amps.go`):
  Uncivil Unrest declares its double (`DamageBonus{Times: 2,
  PlusOneCounterSources: true}`). Readers that cannot see the source skip it;
  the attack's lethal count and the block read it on a countered attacker.

The window passes with the doubling read and without it
(`TestTwoAdditionsCompleteAGangKill`).

All runs: four seats, lockstep, rotated, both seatings of every deal, turn
budget 60, `--parallel 4`, decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened. Wilson 95% intervals over decided games.
The games ran on develop `8a3b27767`; the branch was then rebased on
`4e230ca0a` (roll-up 62), and the suite is on that base.

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:BlockGangPairKills+CounterDamageDoublers`, curated tables | 7729000–7729007 | 48 | 23 / 48, 47.9% (34.5–61.7), Elo −14; pairs 0 / 1 / 23 split |
| head to head, the six precon tables | 7729100–7729103 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| `boteval strength --seeds 8` against the pin (curated) | 1000–1007 | 48 | 32 / 48, 66.7% (52.5–78.3), Elo +120; pairs 12 / 4 / 8 split |

The pairs column is current won both / baseline won both / split. The one
deal the baseline won in both seatings (seed 7729001, the
gruul-counters table) is one of 24; no curated or precon deck holds Uncivil
Unrest, so only the pair rule plays there.

**Strength suite:** 2355 / 2751 on the branch against develop `4e230ca0a`'s
2354 (pin 821): `judged-cd78457d-2571-s1` leaves known-misses, no new miss.

**Tests.** `block_gang_pair_test.go`: the window at a readable size adds a
blocker with both switches on and with the doubling unread, and says done
blocking with `BlockGangPairKills` off; with the Weird not offered the Vizier
is not added (the guard). A 3/3 with a +1/+1 counter under Uncivil Unrest is
not blocked by a 2/5 (the double kills it), and is with
`CounterDamageDoublers` off; without the counter the free block stands (the
guard).

**Kept** because it removes a clearly wrong pass with no regression in the
games or the suite; the games show no effect either way.
