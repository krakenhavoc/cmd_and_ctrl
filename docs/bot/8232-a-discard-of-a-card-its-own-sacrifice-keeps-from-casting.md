# A discard of a card its own sacrifice keeps from casting (#8232, S75)

ADR 0126 §7's `discardCost` charges a card discarded to pay a spell's
additional cost its `cardValue`, the mana-value proxy. In
judged-9ebccc00-2282-s1 (seed 7878106, round 13, heads-up at 24 life) the
hand was Deadly Dispute and Thrill of Possibility, and Deadly Dispute's
only sacrifice was Izoni, the seat's only creature: every cast of it was
priced −5.55. Thrill pitching it came to exactly 0.00 (two draws, less
Thrill, less Deadly Dispute's whole 1.20), and the bot held Thrill for two
rounds. #7242's dead-card rules price a discard to an effect
(`handKeepValue`) and do not reach this one.

With `Config.DiscardSeesDeadSacrifices` (on, `discard_dead_sacrifice.go`,
one factor in `purpose.go`'s `discardCost`), a hand card whose
additional-cost sacrifice may take only permanents that each cost the bot
at least what the card is worth once it resolves (`sacrificeCost` against
`resolvedValue`) keeps half its price as a discard. A Treasure or a token
made later would make it live, so it is not priced as nothing. A Deadly
Dispute with a Treasure or a spare token to give up keeps its whole price.
Off (`heuristic-without:DiscardSeesDeadSacrifices`, and `BaselineConfig()`)
the discard costs the card's whole value. Measured in
[8232-a-discard-of-a-card-its-own-sacrifice-keeps-from-casting](../bot-measurements/8232-a-discard-of-a-card-its-own-sacrifice-keeps-from-casting.md).
