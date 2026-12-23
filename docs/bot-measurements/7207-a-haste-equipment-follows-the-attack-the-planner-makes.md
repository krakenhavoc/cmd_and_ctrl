# A haste Equipment follows the attack the planner makes (#7207, S75)

**`Config.MoveHasteByPlan`** (`haste_equip_move.go`, `attack_dry_run.go`;
`heuristic-hastestays` turns it off). In the aggro2 round's 72 games, 16
turns had Lightning Greaves or Swiftfoot Boots on a creature that could
attack without it beside a summoning-sick creature of power 3 or more,
and the bot left the Equipment where it was. A first cut priced the move
by the sick creature's `pumpAttackGain`, and only 2 of 6 creatures it
moved onto then attacked. Now, in the bot's precombat main phase, the
move is priced by the bot's own attack planner: `plannedAttack` copies the
view to the declare-attackers step, offers each creature that can attack a
plain attack at each live opponent it may attack and can pay the tax for,
and lets `decideAttack` (on a scratch Policy, with a copy of the focus
memory) declare one attacker at a time. It runs on the board as it is and
on the board after the move (the new host hasty, the old host sick again
if it entered this turn). The move is made when the new host is sent and
the swing sent gains damage, at `DamageToOpponent`, plus a shield moved
between the hosts at 0.15 of each one's worth. An Equipment moves this way
once a turn. The static row is read as the wire labels it ("Attached
creature has haste and shroud.").

**One price with #7150's.** Roll-up 33 brought `EquipHasteToFresh`
(`equip_haste.go`), which priced the same move by the new host's lone
attack (`attackGivenUp`) and returned before this rule ran, so with both
on the planner was never asked and a moved Greaves could move again the
same turn. Now, with `MoveHasteByPlan` and `EquipHasteToFresh` both on, a
move off one of the bot's creatures is the planner's alone, and
`equipHasteValue` keeps pricing a first equip. With `MoveHasteByPlan` off
(`heuristic-hastestays`) the move is priced as develop prices it; with
`EquipHasteToFresh` off, nothing moves a haste Equipment by its attack, so
#7150's `TestGreavesMovesToTheFreshAttacker` holds unchanged. The two
prices disagree both ways: a creature the planner keeps home to block, or
a commander that would lose its shroud for a 2/2's 2 damage, makes the
lone price move and the planner stay; a deathtouch blocker that can stop
only one of two attackers makes the lone price stay and the planner move.

Tests (`haste_equip_move_test.go`), each against develop's price with
the switch off: `TestGreavesMovesToTheSickFlierThePlannerWouldSend`
(210302 turn 7, Greaves from Edgar Markov to Malakir Bloodwitch at 30
life; at 5, facing a crack-back, the planner keeps the Bloodwitch home
and the switch off still moves), `TestBootsMoveFromGoreclawToBayouGroff`
(210300 turn 4, here against a Typhoid Rats: off stays, on moves),
`TestGreavesStayOnTheCommanderForASmallAttacker` (off moves, on stays),
`TestGreavesMovesByPlanOnceATurn` (on moves once; off takes the same
offer in both windows); and the guards
`TestGreavesStaysWhenThePlannerWouldNotSendTheNewHost` and
`TestHasteMoveByPlanNeedsEquipHasteToFresh`.

Measured on develop `4c0cc390d` (roll-up 33) plus the change, decks from
the `work/s82-cards` dump with its 35 `reversible_card` printings
flattened, lockstep, rotation, turn budget 60, Wilson 95% intervals
(`boteval strength`, every deal played in both seatings; the first
measurement, on develop `38a03a4e0` before #7150, is in its first READY
on #6980):

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head against `heuristic-hastestays`, aggro2's six tables plus two of Greaves and Boots decks | 300000–300007 | 128 | 63 / 127 decided, 49.6% (41.1–58.2), Elo −3; 1 stalled | 2 / 2, 59 split, 1 with a draw |
| `boteval strength --seeds 8` against the pin, curated tables | 320000–320007 | 48 | 26 / 48, 54.2% (40.3–67.4), Elo +29 | 7 / 5, 12 split |
| strength suite | | 1,514 positions | 1297 (judged 932 / 1149), every miss a known one, as on develop; the pin 538 | |

The two added tables were mardu-vampires, golgari-reanimator,
selesnya-tokens and dimir-ninjas; and jund-landfall, azorius-counters,
mardu-vampires and selesnya-tokens. Before #7150, in 16 all-heuristic games on them
(seeds 291000–291107), 34 moves of a haste Equipment onto a sick creature
were weighed by the planner and 16 more were refused because the planner
would not send the new host. The games cannot tell the switch apart; it is
kept for the moves it makes that the planner then attacks with, and the
idle moves it still refuses.
