# A {T} creature the all-in kill doesn't need stays home (#8733, bot228)

Branch `feat/bot-r11-bot228-1`, on develop `405d940444` (roll-up 132).
Switch: `Config.PushSparesHome` (`push_spares.go`).

## Where it came from

The bot228 routine checked when the heuristic attacks with creatures that
are worth more at home, such as mana creatures, protection tappers and other
`{T}` creatures. It played 40 four-seat lockstep heuristic games on develop
with `--decision-log --decision-log-mode all`, dealing decks from the
`work/s82-cards` dump.

| table | decks | seeds |
|---|---|---|
| A | mono-white-weenie, mono-green-stompy, boros-voltron, gruul-counters | 228000–228001, 228100–228111 |
| B | mono-green-stompy, simic-ramp, wubrg-dragons, mono-white-weenie | 228200–228211 |
| C | boros-voltron, gruul-counters, mono-green-stompy, simic-ramp | 228300–228311 |

Mother of Runes never attacked (#7538 keeps her home). Of 41 attacks by `{T}`
creatures, 23 were all-in pushes (`all-in for the kill`). Across all
creatures, 100 of the 475 push attacks were priced at exactly `+25.00`, which
is `LethalBonus` with no damage added past the blocks. 9 of those 100 were
`{T}` creatures: Delighted Halfling and Birds of Paradise into six blockers
(228210 r10 s1), Llanowar Elves into six blockers at a seat on 7 (228305 r8
s2), and Arbor Elf beside the unblockable infect Hydra that made the kill
alone, its controller on 9 life (228001 r8 s1).

## The change

A creature with a `{T}` mana or activated ability, without vigilance, is a
*spare* at a pushed seat when `lethalPush` still kills the seat with it and
the other spares tapped. The spares are found greedily, most power first.
A spare is priced at its push price less `LethalBonus`, and less its
crack-back (`keepValue`) and mana (`castManaCost`) charges.

Creatures without a `{T}` ability are left to the push as before. A first
version also kept plain bodies home, and it broke #6773 (the least power
that makes the kill goes) and #7058 (two kills split by activated pumps).
Which bodies make the kill is decided in `push_least.go` and
`lethal_assign.go`.

## Measured

| measurement | result |
|---|---|
| `TestPushKeepsAManaCreatureTheKillDoesNotNeed` | three 4/4s into one 2/2 kill a seat on 5, and Llanowar Elves stays home. With the switch off it goes first, at `+25.00` |
| `TestPushSendsAManaCreatureTheKillNeeds` | at a seat on 9 the Elves' point is needed, and it goes |
| `TestPushKeepsOneOfTwoManaCreatures` | with two Elves, both go at a seat on 10 and one goes at a seat on 9 |
| table C again with the fix (12 games, decision log) | push attacks by `{T}` creatures priced `+25.00`: 4 → 0. Mana creatures in any all-in push: 5 → 1 |
| head to head, `--current heuristic --baseline heuristic-without:PushSparesHome`, tables A, B and C, seeds 228400–228411, 72 games | 37 / 72, 51.4% (40.1–62.6%), Elo +10. Same policy won both seatings 1 (current), split 35 |
| `boteval strength` vs the pin `7f9090ce8b6f`, curated, 24 deals, 144 games | 92 / 144, 63.9% (55.8–71.3%), Elo +99, the same as `heuristic-without:PushSparesHome` (develop) on the same deals. 143 of 144 games have the same winner on the same turn, and the other has the same winner a turn sooner |
| strength suite | 2762 / 2956 on develop and on the branch, 0 new misses |

Kept: it removes a clearly wrong attack and loses nothing in games or in the
suite. The games can't show a win-rate change. The attack is rare, and the
seat it costs is usually one that wins or loses that round anyway.

The runs used `--no-tally`, so they are not in the games tally.
