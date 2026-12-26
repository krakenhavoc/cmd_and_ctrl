# A cast waits for its own Treasures and untapped lands (#8397, S75)

`Config.CastWaitsForOwnRamp` (`own_ramp.go`), read in `cast_own_stack.go`'s
`castWaitsForOwnStack` beside #8035's `CastWaitsForOwnManaSpell`. Off:
`heuristic-without:CastWaitsForOwnRamp`.

**What was wrong.** #6696's `CastWaitsForOwnStack` holds a cast while the
stack holds only the bot's own items and one of them adds mana or draws:
an ability whose text says `add {` or draws, a land search (#7015), a rock
or dork spell (#8035). A permanent whose entry trigger makes Treasures, that
trigger once it is on the stack, and an instant or sorcery that puts lands
onto the battlefield untapped add the turn's mana as well, and none of them
was read. In bot150's audit (seed 1505001, turn 7, seat 3) the bot cast Rain
of Riches, then Starstorm for X=4 in response: the Rain's two Treasures were
not there to pay for X, and the Starstorm was not the turn's first spell
paid with Treasure mana, so the cascade the Rain gives was lost.

**What it does now.** With only the bot's own items on the stack, a cast
also waits while one of them is:

- a permanent spell whose entry row declares `enters_treasures` (#7871:
  only Treasures it is sure to make untapped), or whose card declares
  `enters_treasures_per` (Dockside Extortionist);
- that entry trigger on the stack: a triggered item whose label ends with
  the label of the source's `enters` row with `enters_treasures`;
- an instant or sorcery that declares `lands_untapped` (Harrow, Nature's
  Lore).

Priority comes back once each resolves (CR 117.3b), with the same casts on
offer and the new mana. On the replayed deal the bot lets the Rain and its
trigger resolve, casts Arterial Alchemy with the Treasures and cascades
into Kenrith's Transformation, then casts the Starstorm.

**Not held.** A land that enters tapped (Rampant Growth) adds nothing this
turn. No Treasure counts while a permanent makes the bot's artifacts enter
tapped (`artifactsEnterTapped`, Kismet). A Treasure trigger that is not an
entry row (Malcolm's or Professional Face-Breaker's combat damage) holds
nothing: the strength suite's `windfall-discarding-a-spare-land` wants
Unexpected Windfall cast with two of Malcolm's on the stack. Activations
are left to #7671 and #8350.

Tests (`own_ramp_test.go`): the Rain, its trigger and Harrow hold the cast
and don't with the switch off; Rampant Growth, Kismet and Malcolm's trigger
hold nothing.

Measured in
[`../bot-measurements/8397-a-cast-waits-for-its-own-treasures.md`](../bot-measurements/8397-a-cast-waits-for-its-own-treasures.md).
