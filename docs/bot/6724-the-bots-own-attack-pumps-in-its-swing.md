# The bot's own attack pumps in its swing (#6724, S75)

#6608 taught the crack-back that an opponent's Goreclaw, Terror of Qal
Sisma pumps its team as it attacks. The bot's own swing did not know it:
in `judged-88b1c169-1161-s3` it held Goreclaw, Polukranos and a
Bristling Hydra back from a tapped-out seat at 10 behind Thalia and a
pro-creatures Aurelia. Unpumped, the two blockers stop 9 of 16; with
Goreclaw's +1/+1 and trample the swing connects for 12. With
`Config.OwnAttackPumps` (on, `own_attack_pumps.go`), every check that
asks what the bot's swing deals (`lethalCombatWith`: the all-in push,
the kill search, a finisher's kill, the sweep-after-kill test) first
adds the team pumps of the triggered rows that fire as their source
attacks (Fires `self_attacks` with a TeamPump), from attackers in the
swing only, in order, as `attackPumped` does for the crack-back. It
counts only while the attack is still to come: before combat, or in the
declare-attackers step while an attack or undeclare move is on offer.
After that the trigger has resolved and the view's numbers carry it.
`BaselineConfig()` turns it off; `heuristic-noownattackpumps` seats
today's heuristic without it. Goreclaw is the one card declaring such a
row today. Other attack triggers (Hellrider's damage, Edgar Markov's
counters on Vampires, Tectonic Giant's 3 to each opponent) declare
nothing yet. (Since then Hellrider's pings and Tectonic Giant's damage
are counted; see the two sections below.)
