# Removal the stack already makes (#3615, S75)

With `Config.PriceStackDoom` (`stack_doom.go`), a removal pick is priced
against what is already on the stack. Items that target the permanent
from a seat other than its controller are summed: declared damage that
kills it, or an exile, dooms it, and removal at a doomed permanent is
worth nothing. Damage already on its way counts toward a damage pick's
kill, so a Bolt at a 4/4 another Bolt is already hitting is priced as
the kill. Before it, every seat holding removal was offered the creature
another seat had just Bolted at the full price, and fired at it. The
bet is that the stack resolves: nothing on the wire says a counter is
coming. `heuristic-nostackdoom` turns it off in the arena;
`BaselineConfig` leaves it off.

Two destroys that declare themselves outside a spell's purpose are read
too (#7831, `Config.StackDestroyRows`, `stack_destroy_rows.go`): an
activated item whose row declares `destroys_target` (a loyalty ability,
Ugin, the Ineffable's −3), found among the source's activations or, once
the planeswalker has died paying for it, among its graveyard rows; and an
enters trigger whose source declares `enters_removes_creature` or
`enters_destroys` (Lamentation's "destroy target creature an opponent
controls", a row with no purpose of its own). An indestructible pick is
not counted. In bot60's audit the bot cast Pongify at Atsushi while
Lamentation's trigger was destroying it (seed 600062), and Terminate and
Pongify at the picks of an Ugin −3 (seed 600044). It needs
`PriceStackRemoval` and `AbilitiesOnStack`;
`heuristic-without:StackDestroyRows` turns it off, and `BaselineConfig`
leaves it off.

So is an activated ability that declares `remove` and how it removes
(#9574, `Config.StackActivatedRemoval`, `activated_removal_doom.go`):
`removes_by_exile` (Soul Snare, Stalking Leonin), or `destroys_target`,
which an indestructible pick survives. `remove` alone dooms nothing, since a
row declares it for a bounce, a tap or a removal from combat too. The row is
found in the graveyard when its source was sacrificed as the cost. It needs
`PriceStackRemoval` and `AbilitiesOnStack`;
`heuristic-without:StackActivatedRemoval` turns it off, and `BaselineConfig`
leaves it off.

So is a permanent's own trigger that sacrifices it because its controller
can't pay (#7963, `Config.StackSelfSacrifice`, `self_sacrifice_doom.go`).
The trigger targets nothing and declares nothing, so only its text is
read: "if you can't, sacrifice" after "sacrifice a creature" with no
creature but the source on its controller's side (Eldrazi Monument), or
after "remove a … counter from it" with none of that counter left
(Fading, Temp of the Damned). In judged63 the bot cast Assassin's Trophy
at an Eldrazi Monument in its controller's upkeep, with the Monument's
trigger on the stack and no creature on that side (seed 6300001). It
needs `PriceStackRemoval` and `AbilitiesOnStack`;
`heuristic-without:StackSelfSacrifice` turns it off, and `BaselineConfig`
leaves it off.

The same read turns a salvage around (#7206, `Config.SalvageDoomedOwn`,
`net_removal.go`). Removal with a declared return (Pongify's 3/3, Beast
Within's, Generous Gift's) at the bot's own permanent is priced as the
return less the permanent lost, so it is held. When an opponent's item
on the stack already removes that permanent (`doomedOnStack`), it is
lost either way: the cast is priced at the return alone, creature tokens
counted for a commander too, and it resolves first and leaves the
opponent's spell without its target. In the instant10 audit (seed
170010, table A) simic-ramp at 5 life passed with Pongify, priced at
−5.05, while esper-control's Mortify destroyed its commander Tatyova.
`heuristic-nosalvage` turns it off in the arena; `BaselineConfig` leaves
it off.

A salvage of the bot's own commander waits while the bot can keep it
(`Config.SalvageYieldsToOwnAnswer`, `salvage_answer.go`, #7324): when a
cast on offer in the window targets the removal's spell and nothing
else, as `keepsCounter` reads a counter, `salvagesDoomed` says no, so
Pongify at the commander goes back to the loss it is and the counter is
priced as a counter. In #3615 data31's wide 53101 B (turn 4)
dimir-ninjas held Arcane Denial and Counterspell (+2.51 each) under an
Assassin's Trophy at its Yuriko and cast Pongify at its own Yuriko
(+3.15). It is the commander only: a salvaged commander costs a tax
step, and its loss price is capped at the tax and its power. For an
ordinary creature the two prices still compete; a first cut that
yielded for every permanent took Swan Song over Rapid Hybridization at
its own Prosperous Thief and lost that deal in both seatings.
`heuristic-salvageoveranswer` turns it off in the arena;
`BaselineConfig` leaves it off.

So is a pending exile that ends when its source leaves
(`Config.CreditUndoneExiles`, `undone_exiles.go`, #9449). Bronzebeak
Foragers' trigger exiles "until this creature leaves the battlefield" and
exiles nothing once the Foragers has left, so removal at the Foragers saves
what the trigger targets. A cast or an activation that takes the source off
the battlefield adds the loss of each permanent it saves, the bot's and its
teammate's, priced as a salvage prices one, and held removal goes for it.
The bot's commander is not read as lost while such a move on offer clears
`InstantThreshold`; an ordinary creature's salvage competes with it on
price. The row declares `ExilesUntilLeaves`, which
`TestUntilExilesDeclareIt` (`cards/coverage`) holds the catalog to. Oblivion
Ring's two triggers don't declare it: its exile happens anyway, and for
good. Nothing is credited when the source would survive (indestructible, a
shield, a free save, too little damage), when the item is countered or its
source already doomed, or for a permanent something else takes too. In seed
13690302, round 4, the bot cast Pongify at its own Omo instead of at the
Foragers exiling her
([measurement](../bot-measurements/9449-removal-undoes-a-pending-exile.md)).
`heuristic-without:CreditUndoneExiles` turns it off, and `BaselineConfig`
leaves it off.

Two more pending answers are read with `Config.ReadsPendingAnswers`
(`pending_answers.go`, #9690). A **token** that a pending item returns to
its owner's hand ceases to exist, so it counts as removed, whether a mode, a
trigger or a spell does it. A chosen mode of a trigger carries its purpose as
`mode_purposes` on the stack item. A nontoken permanent comes back and is not
counted. And a bounce or a flicker at the permanent a **teammate's** Aura
spell targets resolves first and leaves the Aura with nothing to enchant, so
it is worth its own price less the price of the permanent removed, which is
what the bot pays for the Aura. It keeps its price at an attacker of a combat
that kills the team. An Aura that declares nothing is read as harmful. The
wire gives an Aura's harm no size, so a teammate's Weakness counts as much as
its Pacifism. At Two-Headed Giant tables the bot had cast Putrefy at a token
Hullbreaker Horror was returning (seed 12012400, round 8) and Ephara's
Dispersal at the Oblivion Sower a Darksteel Mutation was about to turn into a
0/1 (seed 12012206, round 11)
([measurement](../bot-measurements/9690-reads-pending-answers.md)).
`heuristic-without:ReadsPendingAnswers` turns it off, and `BaselineConfig`
leaves it off.
