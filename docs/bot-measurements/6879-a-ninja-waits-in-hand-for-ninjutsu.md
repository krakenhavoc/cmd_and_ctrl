# A Ninja waits in hand for ninjutsu (#6879, S75)

`Config.HoldNinjas` (`ninja_hold.go`, see bot.md's ninjutsu section), off in
`heuristic-castninjas`. Wide table E (`jund-landfall`,
`atraxa-superfriends`, `group-hug`, `dimir-ninjas`), seeds 13400–13423,
#6878's branch `9822012a8` plus the change, decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened,
`--rotate --lockstep --block-grace 0`, turn budget 60, 2026-12-18 UTC, no
stalls. Intervals are Wilson 95%.

**Offered and taken.** These are all-heuristic games, 24 with every seat `heuristic-castninjas` and
24 with every seat `heuristic`, read from the arena's Cards section for
`dimir-ninjas` (windows offered / taken):

| row | before | this change |
|---|---:|---:|
| Yuriko, the Tiger's Shadow: commander ninjutsu | 4 / 4 | 38 / 14 |
| Fallen Shinobi: ninjutsu | 0 / 0 | 6 / 6 |
| Ninja of the Deep Hours: ninjutsu | 7 / 2 | 7 / 5 |
| Moon-Circuit Hacker: ninjutsu | 2 / 0 | 28 / 2 |
| Ingenious Infiltrator: ninjutsu | 0 / 0 | 7 / 2 |
| Mistblade Shinobi: ninjutsu | 27 / 0 | 77 / 0 |
| Sakashima's Student: ninjutsu | 7 / 0 | 57 / 0 |
| **all ninjutsu rows** | **47 / 6** | **220 / 29** |
| `dimir-ninjas` wins | 4 of 23 decided | 6 of 24 |

A Ninja kept in hand is offered its ninjutsu in every later combat, so
offers grow more than takes. Mistblade Shinobi and Sakashima's Student
are still never taken: their swaps price under `InstantThreshold`
(#6879's other half).
