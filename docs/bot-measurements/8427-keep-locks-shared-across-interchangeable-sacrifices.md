# Keep-locks shared across interchangeable sacrificed lands (#8427, S75)

`legal.(*enumerator).keepLocksBySwap` (`server/internal/legal/keep_mana.go`),
called from `keepLocks` when the pass memo (#8398) misses. It's an engine
change with no `Config` switch. The move list is unchanged; only how its lock
lists are worked out changes.

**The cost.** Harrow ("As an additional cost to cast this spell, sacrifice a
land") is one cast move per land it may sacrifice. Each move's exclusions
(`game.CastAutoTapExclusions`) name a different land, so the pass memo never
matched, and `keepLocks` planned every move afresh: up to nine planner runs
with the held-card climb apiece. perf3's profile of #8398's seed 1029 counted
744 lock lists and 22.9 s for Harrow over turns 17 to 19.

**The change.** Bot162's option (d) on #8427. Two lands give the planner the
same problem, up to swapping their IDs, when:

- every field of the two cards is equal once the instance ID, printing,
  timestamps, table position and `KnownBy` are set aside;
- nothing is attached to either;
- the policy prices them the same.

When a lock list for the same payment was worked out with the other land
sacrificed, the derived list is that one with the two lands swapped. It's
offered only if `canPayExcluding` still accepts the cast with it excluded, so a
derived lock never turns an offered cast into one the engine refuses (#544).
What it gives up is which of two interchangeable lands a lock names.

**Tests** (`keep_mana_sacrifice_swap_internal_test.go`, and
`TestKeepManaSourcesSharedAcrossInterchangeableSacrificesAreAccepted` in
`keep_mana_test.go`):

- With 1, 4 and 12 Forests, every Harrow move locks the same kinds of land
  with and without the swap, and every other move is the same.
- The lock lists worked out don't grow from 4 Forests to 20; without the swap
  they do.
- A land with a counter or an Aura isn't treated as interchangeable.
- Every Harrow move on a six-Forest, two-Island board is one the engine
  accepts, and none locks the land it sacrifices.

**Benchmark** (`BenchmarkKeepLocksSacrifice`, one enumeration with Harrow and
25 Forests, 4 cores):

| | ns/op | B/op | allocs/op |
|---|---:|---:|---:|
| without the swap | 130,702,495 | 29,348,270 | 202,350 |
| with the swap | 29,250,776 | 8,811,698 | 76,854 |

**Games.** These were run on develop `831d5b612` (roll-up 123) and on the
branch, from the flattened `work/s82-cards` dump.

| run | develop | branch |
|---|---|---|
| #8398's repro, seed 1028 ×2 games, `GOMAXPROCS=1`, chairs 1 and 3 `heuristic-without:DrawsReadOwnLibrary` (now the default) | 131 s; seed 1029 ends on turn 12 in 1m22s | 133 s; the same winner on the same turn, 1m25s |
| `simic-ramp, esper-control, simic-ramp, mono-black-aristocrats`, seeds 8427000–007, lockstep, rotated, budget 40, `GOMAXPROCS=2` | 772 s | 773 s; all 8 games have the same winner on the same turn |
| decisions in those 8 games, compared by seat, turn, step and chosen label | 17,704 | all identical; Harrow offered 72 times |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 15 / 24, 62.5% (42.7–78.8%), Elo +89 | the same 24 games |
| strength suite | 2754 / 2950 | 2754 / 2950 |

Seed 1029 no longer reaches the slow board of #8398 on current develop. That
game is now under two minutes with `GOMAXPROCS=1` on develop itself, and it
offers no Harrow. So the games show that the change alters nothing, and the
benchmark shows the saving.
