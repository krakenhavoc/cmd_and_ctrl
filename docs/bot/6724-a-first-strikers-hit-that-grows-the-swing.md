# A first striker's hit that grows the swing (#6724, S75)

Drana, Liberator of Malakir's first-strike hit puts a +1/+1 counter on
each attacking creature its controller controls, and the trigger
resolves before the regular damage step. In judged18's
`judged-dc8e04b7-1840-s2` the bot had Drana, Olivia and three more
attackers against a seat on 14 with two small ground blockers. The
all-in kills only with the counters, so the bot read it 4 short and sent
Olivia alone at another seat as a two-turn race. The row now declares
`{fires: combat_damage_to_player, attacker_counters: 1}` (ADR 0241's
amendment of 2026-12-22), and with `Config.FirstStrikeHitCounters` (on,
`first_strike_counters.go`) `lethalCombatWith` adds those counters to
each attacker without first strike or double strike when no blocker
can stop the first striker's hit, while the swing is still to be
declared. The bot now swings all-in at the seat on 14. The frozen views
that hold Drana carry the declaration, as a live view does.
`BaselineConfig()` turns it off; `heuristic-nofirststrikecounters` seats
today's heuristic without it.
