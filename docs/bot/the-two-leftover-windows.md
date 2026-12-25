# The two leftover windows

Mana empties between steps, and a tapped permanent untaps in its
controller's untap step. So in two windows, with the stack empty, a
move that spends only mana and taps costs nothing the bot would
otherwise keep, and it needs to clear only `LeftoverThreshold`
(`LeftoverWindows`, `windows.go`):

- **The bot's own second main phase**, for sorcery-speed moves that tap
  no creature. An instant, a flash spell or an instant-speed ability
  waits for the next window instead, keeping the mana up meanwhile.
- **The end step of the seat whose turn comes just before the bot's.**
  This is the end-of-turn Entomb, Vampiric Tutor or loot. "Whose turn
  comes next" is the engine's answer, `turn.next_seat`
  ([ADR 0188](../decisions/0188-skipped-turns-and-turn-bound-effects.md)
  Decision 9, #3566): a queued extra turn, a skip charge and a departed
  seat are all in it. Until #3566 the heuristic rotated from the
  ACTIVE seat, so in seat 2's extra turn after seat 0's it named seat 3
  where seat 1's turn begins, and it opened this window for the wrong
  bot. A view without the field (an older server) falls back to that walk.

A Treasure's mana does not empty: it keeps to the next turn until it is
sacrificed. With `LeftoverKeepsTreasures` (`leftover_treasure.go`, #7244),
a move whose mana is more than the bot's untapped repeatable sources make
(the source a row taps left out) is not leftover, since the auto-tapper
would crack a Treasure, a Gold or a Lotus Petal to pay it; it keeps the
normal threshold. The bot had cracked three Treasures for Tocasia's Dig
Site's surveil 1 in the end step before its turn.
`heuristic-leftovertreasures` turns it off; `BaselineConfig` leaves it off.
With `LeftoverTreasureBuysMana` (#7360) a cast that makes at least the
mana its Treasures pay every turn after (a mana rock or dork by its
repeatable mana, a spell by the lands its purpose puts onto the
battlefield) is leftover again: the Treasure becomes a mana every turn,
so nothing that keeps is lost. Roll-up 38 had held Arcane Signet,
Perception Bobblehead and Rampant Growth in hand beside a Treasure.
`heuristic-treasurekeptfromramp` turns it off; `BaselineConfig` leaves it
off.
With `LeftoverRampSparesCreatures` (#7443) that mana must come from
one-shot sources that are not creatures: a Treasure, a Gold or Lotus Petal
pays, and an Eldrazi Scion or Spawn does not. A Scion is a body and a
sacrifice outlet's fuel, so a rock it would pay for keeps the normal
threshold. data47 found roll-up 45 sacrificing a Scion for Thought Vessel
and two Scions beside Drowner of Hope for Conversion Apparatus, both at the
leftover bar. `heuristic-rampsacscreatures` turns it off; `BaselineConfig`
leaves it off.
