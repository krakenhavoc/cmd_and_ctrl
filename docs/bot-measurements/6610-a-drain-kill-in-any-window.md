# A drain kill in any window (#6610, S75)

`Config.SacrificeKills` (`sac_kill.go`; off is the arena's
`heuristic-nosacrificekills`; see [bot.md](../bot.md)) takes two of #6610's
three aristocrats windows, which leave `known-misses.txt`:

- `judged-1fead797-1582-s2`: Spawning Pit, Blood Artist, Teysa Karlov and
  Elenda on the last opponent's turn, at 23. The frozen view predates
  Elenda's declarations (#6917, #7141), so her two rows now carry what a
  live view sends (additive, no other field touched).
- `judged-60d3ebac-2032-s3`: Spawning Pit, Teysa and Elas il-Kor, the
  opponents on 11 and 10. The bot was in the middle of this kill, with an
  Elas trigger still on the stack, and its next empty-stack window would
  have gone on. So the pass there did not throw the win away, as the
  label's note has it. Going on at once only denies an opponent the chance
  to remove Elas between two sacrifices.

`judged-794d8064-1857-s1` stays a known miss. Its drains alone kill nobody
(10 each, against 14, 15 and 32): the kill is Grave Pact emptying the
boards and the attack that follows, and neither Grave Pact's edict nor
Nadier's Nightblade's token drain has a declared amount.

`sac_kill_test.go` holds the guards: one life short, one opponent of two,
a seat that can't lose life, Rest in Peace, Leyline of the Void,
Hushbringer, hexproof against a targeted drain, two seats a doubled
targeted drain can't split, an opposing Blood Artist, a paid outlet, and
deaths that would kill the bot first.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-nosacrificekills` (orzhov-aristocrats, mono-black-aristocrats, mardu-vampires, simic-ramp; orzhov-aristocrats, mono-blue-artifacts, gruul-counters, izzet-spellslinger; mono-black-aristocrats, golgari-reanimator, orzhov-aristocrats, esper-control), both seatings, rotated, lockstep | 6618000–6618007 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |

In 24 more all-heuristic games on the first table's decks (seeds
6619000–6619023; one game's log hit its size cap) a drain kill started in
three, and every seat it was aimed at died that turn, one of them to an
Austere Command the bot cast to finish the line. One was a table kill that
went on with its triggers on the stack. No drain kill started on another
player's turn, so that path rests on the unit tests and the suite window.

The suite is 2082 of 2528 against 2080 before the change (pin 760); no
other position changes. The games cannot tell it from noise: every deal
split. It is kept because it takes a certain win the bot passed up, with no
regression in the games or the suite.
