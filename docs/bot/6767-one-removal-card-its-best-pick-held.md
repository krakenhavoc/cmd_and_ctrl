# One removal card, its best pick held (#6767, S75)

The hold rules decide pick by pick, so one card could be held at its best
pick and cast now at a weaker one: a noncreature permanent, which no hold
covers, or a creature whose removal opens an attack. The bot then spent
Path to Exile at Gray Merchant (1.77) with Hydroid Krasis on offer (10.75),
and Utter End at Sol Ring (3.60) over Woe Strider (9.16). With
`Config.KeepBestPick` (on, `held_pick.go`), when the window's decision (the
single move, or the plan's first) casts a card at a pick priced more than
`HeldPickMargin` (1.0) below the card's best held pick, it casts the card
at that pick instead. The card is spent now either way. Holding it for the
better pick instead was measured first and lost games: a held answer often
never fires (#6770). A pick in combat against the bot was left alone:
removing an attacker now saves this combat's damage, which its price does
not count. `BaselineConfig()` turns it off; `heuristic-nobestpick` seats
today's heuristic without it.

That left the same split on the opponents' turns, where the hold releases
an attacker: #3615's judged16 round found 63 windows in 52 games, nearly
all in an opponent's declare-attackers step (Deadly Rollick at a 1/1 Plant
at +2.68 with Avenger of Zendikar at home at +51.50; Swords to Plowshares
at a 2/4 at +4.52 over a 12/12 Ghalta at +18.19). With
`Config.BestPickInCombat` (on, `held_pick.go`'s `attackerSaved`), a pick
attacking the bot is weighed too: its price plus what its combat damage
costs the bot (the life curve at everything attacking the bot, or its
commander-damage track when that costs more). The card moves to its best
held pick only when that pick is worth more than `HeldPickMargin` above
that sum and at least `InCombatPickRatio` (2) times it. A lethal attack and
a blocker are answered as before. An attacker at the bot's planeswalker is
weighed the same way with `Config.BestPickAtWalkers` (on,
`walkerAttackerSaved`), its price plus the planeswalker it would kill or the
share of loyalty it would take, unless it is already blocked: bot60 cast
Pongify at Yuma (+3.12), attacking a Jace on 2, with Avenger of Zendikar held
(+81.61). `heuristic-attackerpick` turns it off. Position:
`held-pick-7902cea1-883-s0`. The measurement is in
[the measurement](../bot-measurements/3615-lost-games-on-the-standard-tables.md).

A blocker was still answered whatever it cost: judged16's `99f7bbe5-587`
(table T3, seed 81307) cast Mortify at a 0/2 Ornithopter blocking the bot's
Dragon (+2.52) in its own declare blockers step, with Lyra Dawnbringer held
(+12.58). Removing a blocker leaves the attacker blocked (CR 509.1h), so it
saves only what the blocker would do. With `Config.BestPickBlockers` (on,
`held_pick.go`'s `blockerSaved`), a pick blocking one of the bot's
attackers is priced with what removing it saves: each attacker its
blockers kill with it and not without it, at that attacker's body, and the
damage a trampler it blocks would put through in its place (all of it when
it blocks alone, CR 702.19e). The same margin and ratio as an attacker's
then decide. A trampler's blocker whose removal lets lethal damage through
is answered as before. A 0/2 blocker the attacker kills is already priced
at nothing by `PriceCombatDoom` above, so this decides a blocker that
survives the combat (a 0/5 Wall). `heuristic-blockerpick` turns it off. The
measurement is in
[the measurement](../bot-measurements/6767-a-blockers-release-weighed-against-the-cards-best-pick.md).

A cast let go in the bot's own turn because removing its pick opens the
bot's attack (`hold_removal.go`'s `removalOpens` over `opensAttackBar`) is
weighed the same way since #9038. With `Config.BestPickKeepsOpening` (on;
off in `BaselineConfig`, `opened_pick.go`) the pick is priced with the
attack it opens, under the same margin (not the ratio: the opened swing is
priced), before the cast moves to
the card's best held pick. Before, Swords to Plowshares let go at Laurine,
the Diversion for an attack at a seat on 8 life was moved to another seat's
Whisperwood Elemental, which opened nothing, and the bot attacked nobody
(seed 24600102, turn 9; the suite's `removal-timing-975d1fb8-1772-s2`).
With `Config.BestPickKeepsResponse` (on; off in `BaselineConfig`) a pick
released because an opponent's stack item targets it keeps the card unless
the best held pick is worth `InCombatPickRatio` times its price, since what
the response stops is not priced. Before, Path to Exile let go at Body of
Knowledge in answer to the kicked Inscription of Abundance that had it
fight the bot's Angelic Aberration was moved to another seat's Sanguinary
Priest, and the fight killed the Aberration (seed 24600102, turn 11;
`removal-timing-975d1fb8-2272-s3`). `heuristic-without:BestPickKeepsOpening`
and `heuristic-without:BestPickKeepsResponse` turn them off.
