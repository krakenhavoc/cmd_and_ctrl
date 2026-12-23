# Combat, judged blind, and Adeline's Humans in the kill (#6723, S75)

**Games.** 288 four-seat games on develop `98c3df32e`, today's heuristic
(two chairs) against `heuristic-pinned` (two), rotation, lockstep,
`--block-grace 0`, decision-logged: curated tables A–C (seeds
17000–17051, 17100–17175, 17200–17251) and wide D–E (17300–17351,
17400–17451), decks from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened. The heuristic won 159 and the
pin 125. Table E (jund-landfall, atraxa-superfriends, group-hug,
dimir-ninjas) went to the pin 36 to 16. Every attack and block
declaration was logged: 7,763 attack and 2,564 block windows for the
heuristic, 7,333 and 1,489 for the pin.

**Judged.** 300 of the heuristic's first combat declarations (160 attack,
140 block, at most two per game per kind) were judged blind by six
passes. Each saw the `suite render` board with seats renamed, commander
damage, the declared attacks, the oracle text and the moves, and never
saw the pick. The result: 211 judged, 82 arguable and 7 trivial. Eighteen
sheets showed only the scorer's top moves; on those the judges picked
from what was shown.

| area | judged | develop | with #6701 and this change |
|---|---:|---|---|
| attack | 111 | 92 (83%, 75–89) | 92 (83%, 75–89) |
| block | 100 | 83 (83%, 74–89) | 82 (82%, 73–88) |
| **all** | **211** | **175 (83%, 77–87)** | **174 (82%, 77–87)** |

"With the change" re-decides the same logged windows offline. The 36
disagreements are filed by cause: attacks passed when a seat has nothing
that can block (#6795, 9 windows), blocks that leave out commander
damage and the blocker's own death value (#6796, 6), and near-zero
trades into a draw, a trick or a free block (#6797, 6). The rest belong
to issues already open: attack targets (#6723, #6609), kills by sacrifice
drains (#6724, #6610), and double blocks (#6701).

**The change.** `Config.AttackTokensInKill` (`attack_tokens.go`):
`lethalPush` adds the creature tokens that a `you_attack`, `per_opponent`
row (Adeline's) makes attacking each opponent to the swing at the seat
it checks. Each token counts as a 1/1, and only when the swing has a
creature in it. `judged-4e55b92c-1691-s1` passes: Adeline and seven
creatures against a seat on 7 with four blockers is 6 through without
the Human and 7 with it. `heuristic-noattacktokens` turns it off.

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `--tables all --baseline heuristic-noattacktokens` | 1000–1011 | 120 | 59 / 59, 50.0% (41.1–58.9), Elo +0, 2 draws | none: 59 split |
| `boteval strength --seeds 24`, against the pin | 1000–1023 | 144 | 84 / 60, 58.3% (50.2–66.1), Elo +58 (+1 to +116) | 18 current, 6 pinned, 48 split |

The head to head is an exact mirror, because the board did not come up on
these deals. Two of #6723's confirmed windows remain known misses:
Mother of Runes' protection grant as evasion (`judged-8807cd3a-1321-s2`)
and Syr Konrad at a seat on 2 (`judged-6161ab79-1495-s1`). On a recount,
`judged-f54d9806-2788-s3` is not lethal: seven 2-power attackers against
three blockers leave 8 through against 11 life.
