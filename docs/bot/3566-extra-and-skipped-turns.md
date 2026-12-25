# Extra and skipped turns (#3566)

A whole turn is priced by one weight, `Weights.Turn` (6.00: a draw, a land
drop, a full untap and the mana to spend it, in the units of a 1.20 card
in hand). A declared purpose's `extra_turns` (Capture of Jingzhou, the
extra-turn rows of Magosi, Magistrate's Scepter, Avatar Kuruk and
Timestream Navigator) is credited that much, and `skips_turns` (Magosi's
third ability, Meditate's clause) is charged it. "Target player takes an
extra turn" (Time Warp 1, Time Stretch 2) is a target entry, priced like
a draw: a turn gained at the bot, a turn gained at an opponent counted
against it, so the bot aims it at itself. A spell that skips a turn is
exempt from `SpellFloor`: the floor is a card that replaces itself, and
the turn is a price. `BaselineConfig` sets the weight to zero, which
prices turns at nothing and keeps the mana-value proxy.

A turn skipped only when an optional cost is paid, or only when the
permanent is turned face up, is declared under `kicked` or
`turned_face_up` (#3762). The bot adds `kicked` to a cast that pays the
kicker (Waterspout Elemental: the creature bounce and the lost turn) and
prices the unkicked cast as the body it is. It charges `turned_face_up` to
the `turn_face_up` special action (Unstable Hulk), so at `Weights.Turn`
6.00 it will not flip a Hulk for the flat special-action value on its own.
The +6/+6 and trample ride the same slot as a `pump` (#3776): the flip is also
worth the attack the pump enables this turn, the pumped creature's attack less
the plain one, plus the lethal bonus when the pump is what makes the swing
kill a seat, so a flip for lethal is taken and a flip with nothing to attack
into, or after combat, is not. `PriceFaceUpPump` turns it off
(`face_up_pump.go`).

Final Fortune, Last Chance and Warrior's Oath take an extra turn and lose
the game at its end step, so they declare no `extra_turns`: a bot that
priced the turn as a gain would cast them. Lethal Vapors' "you skip your
next turn" is on an any-player row, which `Register` refuses a turn
amount on, so a bot never activates another player's copy.

The model prompt and the MCP seat read the same facts from
`aiseat/boardtext`: the turn line says "(combat 2)" or "(main 3)" in an
added phase and ends "next turn: <seat>", and a seat line says "skips
their next turn" or "skips their next 2 turns".

When the engine's `turn.pass_hint` is set (#3826) the turn line ends with "last
priority this turn: passing ends your turn" or "last priority before your
turn: passing starts your turn", so a model weighs its last window to act
before the turn changes.

A land sacrifice counts as mana here when the same cast's declared
`purpose.lands` more than replaces it
([#2469](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2469),
`landSacrificeIsNetMana`). Harrow sacrifices a land and puts two onto the
battlefield untapped, so it ends with a land more than it began with and
spends nothing the bot would keep; it gets `LeftoverThreshold` like a
move that costs mana and taps. A land sacrifice with no `lands` purpose
behind it, one that does not replace what it sacrifices, and a sacrifice
of anything but the bot's own land keep the normal bar. Its price is
the land it nets (see "Purposes" below).

**The bot's own upkeep and draw step are not a spend window.** A land
tapped there stays tapped through both of its main phases, so the mana
is exactly what the turn's main-phase plays would use. With
`WaitForMain` on (`waitmain.go`, ADR 0126's amendment of 2026-10-12, the
owner's gate on [#2457](https://github.com/krakenhavoc/cmd_and_ctrl/issues/2457)),
an instant cast there with an empty stack waits for the main phase,
where the same cast is still on offer beside every sorcery-speed use of
that mana. Its reason reads `wait for the main phase: …`. A cast in
answer to something on the stack is not held. With
`ActivationsWaitForMain` (#6700) an instant-speed activated ability with a
mana cost waits the same way: round 9's judged windows had Treasure Vault
for X=3 (six mana and the land for three Treasures) and Academy Ruins
putting an Ornithopter on top in place of the draw, both in the bot's own
upkeep. An activation that costs no mana is not held.
`heuristic-upkeepactivations` seats today's heuristic without it.

The gate read instant speed off the card, and an activation off the
battlefield, so two plays from hand slipped past it (#6700). With
`Config.WaitForMainFromHand` (`waitmain_hand.go`) a cast from hand that
costs mana waits whatever gives it instant speed (Kianne, Corrupted Memory
gave Thelonite Hermit flash, and four of six mana went in the upkeep), and
so does an ability that discards its own card, cycling and channel (Shark
Typhoon for X=3 in the draw step). Three plays the main phase offers too
late, or not at all, are not held: a miracle cast (CR 702.94a), an
activation labelled "only during your upkeep", and in the upkeep a channel
at a permanent that punishes the bot's draw. `heuristic-without:WaitForMainFromHand`
seats today's heuristic without it.

A stack that holds only triggered abilities that target nothing is held
the same way (`Config.WaitPastTriggers`, #6719). In round 11's
`judged-aa4f5409-1047-s2` two opponents' triggers that made the bot draw
(Dictate of Kruphix's and Kami of the Crescent Moon's) were on the stack in
its own draw step, and it cast Assassin's Trophy at Kaito in response.
Removing a source does not counter its trigger, and priority comes back
with the stack empty once they resolve, where the gate holds the cast. A
spell, an activated ability or a trigger with a target on the stack is
still answered. `heuristic-answerstriggers` seats today's heuristic
without it.

Two prices go with the windows:

- `SpellFloor` (1.30): an untargeted instant or sorcery the engine
  implements is worth at least a card that replaces itself and does a
  little more. That is 0.10 above the card it costs, so it clears
  `LeftoverThreshold` and stays under `PassThreshold`: cheap spells fill
  the leftover windows and do not crowd out development. A targeted
  spell is priced by its targets instead.
- `TapByTiming`: tapping one of the bot's untapped creatures to pay a
  cost is free in the end step before its turn. In the bot's own first
  main phase it costs the blocker and the attack it gives up. Elsewhere
  it costs a flat 0.30 for the blocker.
