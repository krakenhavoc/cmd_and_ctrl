# Crowded boards nearer the two-second limit (#7962, S75)

No Config switch: the cuts change no decision. Each one keeps an answer that
was asked again on the same board, or skips a question whose answer could not
matter.

## What was slow

| where | cause | cut |
|---|---|---|
| `declare_blockers`, 500 to 1,700 blocks on offer | every block's price scanned every other block, and decoded its JSON again | the window is read once (`block_reads.go`) |
| the same, when finishing now would kill the bot | every candidate block was tested for survival, and every step of that search read every attacker's damage again | the best-scored are tested first and the first that survives wins; damage is kept per attacker (`blockset.go`) |
| precombat main, haste Equipment | each move runs the attack planner on the board it makes, and the race and attrition searches asked for the same swings twice | swings are remembered per board (`race_memo.go`), and one that already fails is not priced further |
| the same | "could this creature block that one" asked again for every swing | one answer per pair and board (`pair_table.go`) |
| precombat main, Skullclamp and first equips | the crack-back and the lethal swing were read again for every host | asked once (`clamp_host.go`, `attach_host.go`) |
| `declare_attackers`, a wide swing | each pair of attacker and blocker priced again for every block chosen | priced once (`attack_wide.go`) |

## Decisions compared

24 all-heuristic games on develop `1440797d87` and on the branch, `--rotate
--lockstep --block-grace 0 --turn-budget 40 --max-think 10m`, four games a
table. Every decision's index, label, reason, trace and number of moves was
compared. The decision log's 256 MB cap was lifted in both builds: with it, the
last turns of a long game are not in the log, and those are the crowded ones.

| table | seed | decisions | different choice or reason | slowest before | slowest after |
|---|---:|---:|---:|---:|---:|
| mono-blue-artifacts, izzet-spellslinger, orzhov-aristocrats, gruul-counters | 796201 | 10,216 | 0 | 609 ms | 687 ms |
| selesnya-tokens, azorius-counters, golgari-reanimator, mardu-vampires | 796202 | 8,178 | 0 | 560 ms | 986 ms |
| blc-animated-army, blc-family-matters, blc-peace-offering, blc-squirreled-away | 796203 | 10,499 | 0 | 829 ms | 302 ms |
| the first table's decks, at the issue's seed | 1008 | 9,467 | 0 | 988 ms | 194 ms |
| selesnya-tokens, blc-squirreled-away, mono-white-weenie, mono-blue-artifacts | 796204 | 9,534 | 0 | 8,490 ms | 503 ms |
| jund-landfall, selesnya-tokens, mardu-vampires, mono-blue-artifacts | 796205 | 8,316 | 0 | 538 ms | 803 ms |

These times are from a shared machine, so the small ones move either way. In
the first table four traces differ in their hash, with the same choice and
reason. Two more runs of the untouched build differ from each other in the same
windows, so that is not the change.

The strength suite is 2,644 of 2,856 before and after, with the same misses.

## Time

Frozen inputs, one thread (`GOMAXPROCS=1`), the two builds back to back, twice:

| inputs | build | total | slowest | over 2 s | over 1 s |
|---|---|---:|---:|---:|---:|
| 32 windows of the issue's own game | before | 107.4 s, 99.7 s | 8.9 s, 9.0 s | 23, 18 | 29, 32 |
| | after | 22.1 s, 23.7 s | 1.7 s, 2.6 s | 0, 2 | 7, 7 |
| 19 windows of today's games | before | 58.4 s, 74.3 s | 7.6 s, 11.6 s | 12, 11 | 12, 12 |
| | after | 7.4 s, 10.2 s | 0.8 s, 1.1 s | 0, 0 | 0, 2 |

The issue's windows were captured on the older policy that played that game,
because today's bot plays it differently and does not reach them.

## What is left

Two precombat mains of the issue's game (turn 15, 35 and 37 moves) still take
1.5 to 2.6 seconds. Each distinct haste move runs the whole attack planner on
its own board, about sixteen picks of 30 to 60 ms. Those boards really differ,
so nothing is left to remember there; going lower needs a limit on the dry
runs, which could change a decision.

`TestCrowdedBoardsStayCheap` holds two frozen boards to a number of
allocations, not a time: 578,000 for the block window (17.6 million before) and
3.4 million for the haste moves (8.3 million before).

## What this cannot show

The live server's speed. Only the decisions these games reached were compared.
