# Draw instants in the end step before the bot's turn (#6593, S75)

On develop every cast of Fact or Fiction, Pull from Tomorrow and Mystic
Confluence's draws was made in the bot's own main phase, and Fact or
Fiction was never once offered on an opponent's turn. The turn plan holds
a draw instant that is one member of several (ADR 0136 §5), and the
hold-up above holds one when its mana is worth more open. Neither held a
draw that was the turn's only cast: held or cast, it priced the same, so
the cast stood and the bot tapped out at sorcery speed.

With `Config.HoldDrawsForEndStep` (on, `eot_draws.go`) an instant that
draws, targets nothing and costs only mana and the card is cast in the
end step before the bot's turn. Mana left untapped is still there then
(CR 502.3), so the cards arrive in time for the bot's next turn either
way, and meanwhile the mana stays open for a counterspell, held removal
or a shield, and the cards drawn are not discarded in the bot's own
cleanup.

- **Its own main phase.** When the decision's only cast this turn is such
  a draw, the bot passes instead, with the reason `hold for the end step
  before my turn: <cast> (<the decision it replaced>)`. It casts the draw
  now when the cards could still be played this turn: the land drop is
  open with no land in hand, or the draw leaves two mana or more.
- **Every other instant-speed window** but the end step before its turn,
  with nothing of an opponent's on the stack, holds the draw like held
  removal (above). With an opponent's spell on the stack the mana may go
  to an answer instead. ADR 0126 §5's leftover window casts the draw in
  the end step before the bot's turn.

With `Config.RefundedDrawNow` (on, #7150) a draw that untaps lands counts
them: when the lands it gives back are at least its cost and leave two mana,
it is cast now. Frantic Search from three lands holds nothing open by waiting,
and the lands then pay for what it finds. One paid partly with a rock gives
back less than its cost and waits. Such a draw is also worth what the bot's own
`fires: you_cast` rows pay for it (Talrand's Drake, once more for each
`instant_sorcery_extra_triggers`), which `PriceCastEngines` gives no other
instant (`refunded_draw.go`). `BaselineConfig()` turns it off;
`heuristic-without:RefundedDrawNow` seats today's heuristic without it.

A draw with another cost (Unexpected Windfall's discard) or that puts
lands onto the battlefield is not held. `BaselineConfig()` turns it off;
`heuristic-noeotdraws` seats today's heuristic without it. The
measurement is in
[the measurement](../bot-measurements/6593-draw-instants-in-the-end-step.md).

**A fetch for the end step's draw** (#7150, `Config.FetchForEndStepDraw`, on,
`fetch_for_draw.go`). The enumerator does not offer a draw the bot is one mana
short of, so a fetch land that would supply it was priced alone, by its 1 life.
In the end step before the bot's turn, with the stack empty, cracking a fetch
whose land enters untapped is now worth the held draw its land makes payable
(the instants above, colours read off the land types the fetch names), less the
life: the fetch's own, and one for each mana only a painful land can pay. The
crack keeps its own price when that life would put the bot within the strongest
opponent's attack, when a landfall payoff is in hand or the command zone, and
when the bot can't cast on that turn. The next window casts the draw.
`BaselineConfig()` turns it off; `heuristic-without:FetchForEndStepDraw` seats
today's heuristic without it. Measured, with `RefundedDrawNow`, in
[7150-refunded-draw-and-a-fetch-for-the-draw.md](../bot-measurements/7150-refunded-draw-and-a-fetch-for-the-draw.md).

`Config.HoldModalInstants` (`modal_hold.go`, #7718) holds a modal instant
the same way in the bot's own main phase, when it is the line's only
cast, it is cast from hand for its mana alone, it chooses fewer modes
than it prints, every target is a player and its modes neither draw nor
put lands onto the battlefield: Kolaghan's Command for a discard and 2
damage to a player. The reason is `hold the modal instant for a better
pair of modes: <cast> (<the decision it replaced>)`. A cast that picks a
permanent or a card is not held, and in the opponents' turns the
ordinary price decides. `BaselineConfig()` turns it off. Measured in
[7716-7718-enters-destroy-and-modal-holds.md](../bot-measurements/7716-7718-enters-destroy-and-modal-holds.md).

**A draw that may find the land drop (#7598).** The hold-up above did not
read the land drop, so with the drop open and no land in hand it held
Intellectual Offering for the end step, and the land it drew came a turn
late. With `Config.DrawFindsLandDrop` (on, `land_draw.go`), in the bot's own
first main phase, the draw is then cast before another single cast priced no
higher, and `HoldUpMana` does not hold a draw instead. When another cast is
worth more, the held draw is weighed against it as before: spending the
draw's mana elsewhere would not find the land. A draw that is also an answer
(a counterspell, removal, a shield, or a modal card with such a mode) is held
as before. `BaselineConfig()` turns it off;
`heuristic-without:DrawFindsLandDrop` seats today's heuristic without it.

**Card selection, and what Fact or Fiction keeps (#6593, round 13).** Two
more switches, both on in `DefaultConfig`, off in `BaselineConfig()` and
together off in `heuristic-noselection`:

- `Config.HoldSelectionForEndStep` holds card selection the same way. An
  instant that puts chosen cards into the bot's hand declares `Tutors`,
  not draws (Dig Through Time takes two of seven, Mystical Teachings and
  the other instant tutors find one), so the hold above never saw it, and
  Dig Through Time was cast in the bot's own main phase 8 times in 24
  games on develop. A delve cast is held too: delve pays from the
  graveyard, which is still there in the end step.
- `Config.PricePileHalf` prices Fact or Fiction's kept pile at half the
  cards revealed, 2.5 of 5, where it was (n−1)/2 = 2. The bot takes the
  pile worth more, so whatever the split it keeps at least half of what
  the five are worth; 2 is the smaller pile of a near-even split, which it
  never takes.

**The end step's cast is worth more (#6593, last slice).**
`Config.EndStepDrawEdge` (1.0 in `DefaultConfig`, 0 in `BaselineConfig()`
and the arena's `heuristic-noeotedge`) is the share of a draw instant's
cast price that HoldUpMana (`holdup.go`) adds when it weighs keeping the
draw's mana open against this turn's other casts. Cast in the end step
before the bot's turn, the draw chooses with the opponents' turns seen,
and the open mana threatens an answer through them. Priced at exactly its
main-phase cast, the hold never won: Fact or Fiction (+1.80) lost every
turn to a 3/3 for four (+2.71), and was cast in under half the games it
was offered in. With the edge it is held over that 3/3, not over a 4/4
(+4.02). A line that casts the draw itself keeps the plain price; whether
to hold that one is `endStepDraw`'s call, above.

**A held draw's room, and Aetherize held (#6770).** `Config.EndStepDrawRoom`
prices a draw held for the end step before the bot's turn by the room its
hand has through that next turn (one play per three mana sources, never
fewer than two), not by this turn's cleanup, and HoldUpMana's draw hold also
weighs the smaller X values `drawLadder` prices. The room and the edge
above are one reason, so the hold takes the larger of the two, not their
sum (`endStepEdge`): summed, they held Pull from Tomorrow for 5 of 8 mana
over Read the Bones and Mana Drain (`judged-0dcc07de-1350-s3`).
`Config.HoldAttackBounce` makes an attackers-only sweep (Aetherize) a hold
card while an opponent can attack for the bot's life, at the shield's
lethal chance. `heuristic-noeotdrawroom` and `heuristic-noattackbouncehold`
turn them off. `Config.AttackBounceSweepsBoard` also holds it, with no
lethal attack, for the creature tokens of one opponent that can attack in
its next turn, priced as a bounce sweep takes them (a returned token is
gone, whoever the attack was at), at a 0.5 chance that opponent attacks:
Aetherize kept up over a sorcery-speed Fact or Fiction against twenty
tokens (`judged-ff35719f-804-s2`). A nontoken creature comes back from the
hand, so it is not counted. `heuristic-attackbouncelethal` turns it off. `Config.CounterGuardsKill` (`kill_guard.go`) holds a
counterspell at `KillGuardValue` (8.0), at the chance an opponent facing
its death casts an answer (0.7 per live opponent with cards), while the
bot's next swing already kills the one opponent left: Swan Song kept up
over Courser of Kruphix. `heuristic-nokillguard` turns it off.
`Config.CounterGuardsLife` (`life_guard.go`) is its other side: while an
opponent with cards in hand has declared creature-enter payoffs (Impact
Tremors, Purphoros) that deal at least the bot's life, so that one
creature entering under that opponent kills it, each counterspell is held
at `KillGuardValue`, at 0.7 per such opponent. The damage is that
opponent's alone, not shared, so it holds at any table size. Arcane Denial
kept up over equipping Sword of the Squeak at 1 life
(`judged-6bb72890-1725-s0`). `heuristic-nolifeguard` turns it off.
