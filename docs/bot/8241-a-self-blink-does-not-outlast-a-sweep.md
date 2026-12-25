# A self-blink does not outlast a sweep (#8241, S75)

Aethergeode Miner's "Pay {E}{E}: Exile this creature, then return it to the
battlefield under its owner's control" declares `survive`, and #6789's
`surviveSave` priced any `survive` row at the whole creature against
anything that would remove it. On seed 780800, turn 6, Kozilek's Return (2
damage to each creature) was on the stack, two Aetherstorm Rocs refunded
the {E}{E} each time the Miner entered, and the bot blinked it 102 times in
one turn until the decision log filled. The Miner comes back as a new
object (CR 400.7): a spell that targets it loses its target (CR 608.2b),
but it is back on the battlefield before the sweep resolves, and dies to
it.

With `Config.BlinkSurvivesTargetsOnly` (on, `survive_blink.go`), a
`survive` row that declares `survive_blinks_self` (Aethergeode Miner,
Flickering Spirit, Shorecrasher Elemental, Deadeye Navigator's grant)
saves nothing against a declared sweep that takes the creature, and the
whole creature against a targeted item, exile included. Off it is
`heuristic-without:BlinkSurvivesTargetsOnly`.

With `Config.StopActivationLoops` (on, `cast_loop.go`), data70's cast-loop
cap covers the bot's own activations too: past `castLoopCap` activations
of the same move in one turn, it no longer offers itself that activation.
The move's label names the card and the row, not the permanent, so a
blink that returns a new object each time round is still counted. Off it
is `heuristic-without:StopActivationLoops`. `BaselineConfig()` turns both
off. Measured in
[8241-a-self-blink-does-not-outlast-a-sweep](../bot-measurements/8241-a-self-blink-does-not-outlast-a-sweep.md).
