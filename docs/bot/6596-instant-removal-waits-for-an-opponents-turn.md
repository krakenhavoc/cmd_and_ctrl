# Instant removal waits for an opponent's turn (#6596, S75)

In 30 all-heuristic games on the curated tables the bot cast 87 of its
157 instant creature-removal spells in its own first main phase with an
empty stack, and only 18 on an opponent's turn: Cyclonic Rift, Chaos
Warp and Swords to Plowshares at whatever priced highest, mostly with no
attack after them. With `Config.HoldInstantRemoval` (on), an instant
whose every pick is an opposing creature it removes (its statement
declares `remove`, or its entry deals damage or exiles) waits, and the
bot passes when nothing else clears the bar, with the reason `hold for
an opponent's turn: <move> (+x.xx)`. It is cast when one of these holds
(`hold_removal.go`):

- the window is the end step before the bot's turn, where the mana
  untaps next (ADR 0126 §5's leftover window);
- a pick attacks the bot or one of its permanents, or blocks;
- an opponent's spell or ability is on the stack (the bot's own trigger
  is no reason; since #6691, only an item that targets the pick, see
  [Held removal and the stack](6691-held-removal-and-the-stack.md));
- it is the bot's own turn before its attack, and removing the pick
  opens that attack: the swing `cant_block.go` prices (`swingAt`, plus
  `LethalBonus` when it turns into a kill) gains more than
  `PassThreshold` at the pick's controller. Since #6767
  (`Config.OpensAttackOnEmptyStack`, on) only with the stack empty: with
  anything on it, the bot's own spell included, priority comes back in
  the same main phase once it resolves (CR 117.3b, CR 500.2), and the
  attack is weighed on the board it leaves. judged17's
  `judged-4871e3e6-1443-s2` cast Abrade at a 3/3 Cazur in response to the
  bot's own Chaos Warp on Baneslayer Angel; the judge let the Warp
  resolve and kept Abrade. `heuristic-opensonstack` turns it off; the
  measurement is in
  [the measurement](../bot-measurements/6767-an-opened-attack-waits-for-the-stack.md).

A held cast is neither the window's best move nor a member of the turn
plan, so the mana goes to what the bot develops and the card waits with
whatever is left. The bot's upkeep and draw step keep `WaitForMain`. A
flash creature, a sweep, burn at a face and removal at a noncreature
permanent are not held. `BaselineConfig()` turns it off;
`heuristic-noholdremoval` seats today's heuristic without it. This
narrows the [held-instants
amendment](../decisions/0136-planning-the-turns-mana.md#amendment-2026-10-09-held-instants)'s
"removal is cast as a member like any other" for this one case, as
#6596 asked. The measurement is in
[the measurement](../bot-measurements/6596-instant-speed-interaction.md).

With `Config.ReleaseBeforeCleanup` (`cleanup_release.go`, #6969), in the
bot's own end step with an empty stack and more cards in hand than its
maximum hand size, a held instant (removal or a flash creature) that the
cleanup's discard would take, by the same `discardKeepPrice` order the
discard uses, is not held and clears `LeftoverThreshold`: the card is
spent either way. A draw instant is not released, since it puts as many
cards back. Before, Infernal Grasp was held at Goldspan Dragon (+9.08)
through the end step and then discarded. `heuristic-holdthroughcleanup`
turns it off; `BaselineConfig` leaves it off.

With `Config.CleanupKeepsAnswer` (`cleanup_keeps_answer.go`, #7608), when
the hand is exactly one card over and the next cheapest card is no instant
answer and keeps for less than `InstantThreshold`, instant removal of an opposing permanent is held after
all and the cleanup discards that other card. The mana stays open through
the opponents' turns, so waiting costs that card and nothing else. The bot
remembers the held card for this turn's discard, which prices it at
`InstantThreshold` or more. Before, Swords to Plowshares went at a
summoning-sick Noxious Gearhulk to save a Fumigate the bot did not want to
cast. `heuristic-without:CleanupKeepsAnswer` turns it off; so does
`BaselineConfig`.

With `Config.ActBeforeLockedTurn` (`locked_turn.go`, #6696) removal is
not held for a turn the bot can't cast in. "Your opponents can't cast
spells during your turn" (Dragonlord Dromoka, Grand Abolisher, Voice of
Victory) is marked on its ability row as `locks_opponents_on_your_turn`.
When an opponent has one, and its next all-in swing kills the bot through
the bot's blockers with a creature and falls short without it, instant
removal at that creature is cast in any window, and its removal is priced
at `LethalClockFloor` or more, as a lethal commander's is. Removal that
leaves the swing lethal, or at that seat's other creatures, is held as
before. `heuristic-without:ActBeforeLockedTurn` turns it off; `BaselineConfig` leaves
it off. The measurement is in
[the measurement](../bot-measurements/6696-removal-before-a-turn-the-bot-cant-cast-in.md).

With `Config.HoldKeepsColours` (`hold_keeps_colours.go`, #7061), the
check that this turn's line leaves a held card payable is read the way
the cast is paid: when the worst-case walk refuses it, the held card's
coloured symbols are set aside first (`KeepManaSources` locks them, and
the auto-tapper keeps colours the hand asks for), the line is paid from
the rest with each rock's mana added as it resolves, and the held card's
generic mana is paid last. And when a hold passes the turn's last main
phase with more cards in hand than the maximum hand size, a late mana
rock the cleanup would discard is cast first if the untapped mana less
its cost, plus what it makes at once, still pays the dearest held card
and holdUp's reserve. Before, Sol Ring was held in hand beside Mortify
and Thought Vessel beside Archivist of Oghma, and the cleanup discarded
each. `heuristic-holdspendscolours` turns it off; `BaselineConfig`
leaves it off.

`Config.RockBeforeAnyHold` drops the cleanup condition for a pass a
hold rewrite made (`hold up: …`, `plan: held …`, `hold for an
opponent's turn: …`), in either main phase: a late rock whose own mana
keeps the held card payable costs the hold nothing and makes mana from
the next turn on. judged17's `judged-306ddbea-988-s0` passed with
Ulamog's Nullifier held and Talisman of Indulgence in a hand under its
maximum size; the Talisman costs two and adds one back, and the six
sources left still pay the Nullifier. `heuristic-rockwaitsforhold`
turns it off; `BaselineConfig` leaves it off.

`Config.RockKeepsHoldColours` (data25, #3615 round 11) makes that check
read colours for a rock the cleanup would not discard. The count alone
cast Azorius Signet in place of the pass that held Go for the Throat on
Swamp, Mountain and Tropical Island (52106 B, turn 4): three lands less
two plus the Signet's net one is two, but the land left either feeds
the Signet for {W}{U} or makes its own one mana, so {1}{B} is never
there. With the switch on the rock is paid from the untapped mana, its
own mana is added as the plan adds it (a Signet's {1} input included),
and every held card payable before must still be payable
(`rock_hold_colours.go`). A rock the cleanup would discard keeps the
count, since it is spent either way. `heuristic-rockholdcount` turns it
off; `BaselineConfig` leaves it off.

`Config.CleanupRockKeepsHold` (#8505, judged95) closes that exception.
The rock goes into the discard either way, but paying for it can still
take the colour the hold needs. In seed 9510102, round 7, simic-ramp
held Krosan Grip and Counterspell on Forest, three Islands and Strip
Mine. The pass cast Delighted Halfling "discarded at cleanup otherwise",
and the Forest, the only green, paid its {G}, so the Grip was stranded.
The count was wrong too: `rockLeaves` added the Halfling's mana as made
at once, but a creature can't tap the turn it enters unless it has haste
(CR 302.6). With the switch on, a rock the cleanup would discard passes
the colour check as well, and a creature without haste adds nothing to
the count (`rock_hold_cleanup.go`). `heuristic-without:CleanupRockKeepsHold`
turns it off; `BaselineConfig` leaves it off.
