# Enumerating a modal announcement (#764)

A modal cast or activation is a product: every legal selection of
modes, times every legal set of targets for each clause of each
chosen mode. That product is unbounded in principle and is bounded in
practice by `legal.Options.MaxExpansionPerSource` (default 12, [ADR
0033](../decisions/0033-ai-bot-seat.md) §1). The policy for spending
that budget is stated here because it decides what a bot is even
allowed to consider, and [ADR 0065
§6](../decisions/0065-modal-and-multi-target-clauses.md) is where it was
decided:

- **Prefer the modes that have legal targets.** An option whose
  clause cannot be filled from the current board is dropped before
  any combination is built, so the budget is never spent on a
  selection the engine would refuse at announce. This is the same
  `ChoosableModeOptions` walk the `mode_pick` prompt uses, so the
  enumerator and the prompt offer the same bullets.
- **All-one-mode first for a repeatable spec.** With CR 700.2d in
  play (Mystic Confluence's "you may choose the same mode more than
  once") the selections that take one bullet `Max` times are emitted
  before the mixed multisets. When only one bullet is legal, "that
  bullet three times" is the only selection there is, and it must not
  be crowded out by mixtures the seat cannot take.
- **Modes outermost.** The budget is spent mode-selection first, so
  every selection gets at least one target set before any selection
  gets a second. Without that, one charm's first bullet with twelve
  targets would be the whole move list and the other three bullets
  would never be offered. Each selection is walked on its own and the
  moves are then taken round-robin across them (#2681).
- **Clauses spread the same way.** Within one selection, the target
  clauses' product is spent round-robin over the earlier clauses'
  picks: every first-clause target gets one pairing before any gets a
  second. Spent prefix-major, the bot's threat order could make every
  offered Arc Trail start with its own seat, so the 2 damage could only
  go at itself (#2746). Under the budget nothing changes.
- **Every multiset for a repeatable spec.** After the all-one
  selections come the mixed ones: Mystic Confluence offers [bounce,
  bounce, draw] and [bounce, draw, draw] as well (#2681).
- **The label names the modes.** A modal cast or activation reads
  "Cast Prismari Command (Target player draws two cards, then
  discards two cards; Target player creates a Treasure token)
  targeting …", so two moves with the same targets and different
  modes are told apart.

A `mode_pick` prompt is enumerated the same way: `choiceMoves` offers
every legal multiset of the bullets the prompt carries, capped by the
same budget, and labels each move with the bullets rather than their
indexes so the decision log reads.

A "choose up to" prompt (`ModeMin` 0) offers the empty answer first,
and the empty answer removes the ability (CR 700.2b). "Choose up to X"
(#4617, The Ruinous Wrecking Crew) carries the X paid for the spell as
the prompt's `ModeMax`, so the bot is offered no selection of more than
X bullets, and at X = 0 it is not asked at all.

The heuristic prices each answer by what its bullets do (#4674,
`PriceModePicks`, `mode_pick.go`). The prompt carries every offered
bullet as `mode_bullets`, the shape of a modal card's `modes.options`
(its declared purpose, and for a targeted bullet its legal targets as
the trigger is judged now, with the clause's `harmful` flag), to the
chooser alone. A bullet is worth its purpose at `purposeValue`, the
price a cast's mode gets, plus the best legal pick for each of its
target clauses priced as the `pick_target` that follows prices it. A
clause declared harmful prices an own permanent at what losing it costs.
Any other clause says nothing about which way it cuts, so it is priced
by `targetsValue` only when it cannot pick anything of the bot's own
("target opponent", "target spell you don't control") and at nothing
when it can: Charming Prince's "choose one" still takes its first
bullet rather than blink a creature for the target's sake. An answer is the sum of its bullets, and the empty answer is
worth nothing, so on an "up to" prompt the bot takes every bullet that
helps and none when each one hurts: Ertai Resurrected destroys an
opponent's creature and leaves its own alone, and The Ruinous Wrecking
Crew cast for X = 2 takes the rummage and the drain. A bullet with no
purpose and no target is worth nothing and is left out (the Crew's
symmetric edict), and what a bullet gives an opponent besides its target
(Ertai's "its controller draws a card") is not declared, so not priced.
A prompt that does not carry its bullets keeps the old answer, the
first. `heuristic-nomodepicks` is the arena back-out.

With `Config.ModeBulletsReadText` (`mode_bullet_text.go`, #7306), a
bullet that declares no purpose and no target is read from its printed
text when every sentence is a plain one: "create a Treasure token", "draw
a card", "scry N", "create a P/T … creature token", "you gain/lose N
life". It is priced as the same declared purpose would be, and the
answer's life is charged once on its total, on the curve at the life the
strongest opponent's attack leaves (`declared_life.go`'s reading). Black
Market Connections at 37 life takes all three bullets, at 12 the 3/2
alone, and at 5 facing a 6/6 only the Treasure. Before it the bullets
were worth nothing and the first answer, Sell Contraband alone, won at
any life. A bullet with any other sentence is still worth nothing.
`heuristic-modebulletsblind` turns it off; `BaselineConfig` leaves it
off.
