# Attackers are assigned to make every kill (#8567, S75)

`Config.AssignSeparateKills` (`lethal_assign.go`), called in `combat.go`'s
`decideAttack` after `winningSwing` and before `answerableKill`. Off:
`heuristic-without:AssignSeparateKills`.

**What was wrong.** `decideAttack` prices one attacker at a time. Every
attack that kills its seat on its own gets `LethalBonus`, so the first window
sends whichever pair prices best, whether or not the rest can still make the
other kills. In judged99's seed 9990105 (round 7), the bot had three flying
Vampire Demons at 29, 28 and 25 power. Three opponents were on 20, 27 and 29,
with no untapped creature and every land tapped. The 29 went at the seat on 27
(`lethal, unblockable`), and after that nothing left could kill the seat on 29.
The 25 took the seat on 20, and the 28 joined it as margin
(`answerableKill`): two kills. 29 at 29, 28 at 27 and 25 at 20 kills all three
and wins the game in that combat.

**What it does now.** `assignedKill` looks only at attacks nothing can block:
an attacker that none of the seat's untapped creatures could block
(`couldBlock`, with menace against a lone blocker). That damage adds up, so a
seat dies when what is sent at it, plus what the declared attackers already put
through (`committedPower`), reaches its life. It searches the assignments of
those attackers, biggest first, capped at 20,000 visits. It keeps the one with
the most kills; on a tie it keeps the one that uses the fewest attackers, then
the least power. With two or more kills, it sends the biggest attacker that the
assignment puts at the seat with the most life left. Each later window searches
again. Once at most one kill is left, the ordinary push (`lethal_push.go`)
finishes it, and the spare attackers are priced as before.

**Unchanged.** A swing with at most one kill past every blocker, an attack a
blocker could meet, a taxed attack, and a seat that can't lose life or takes no
damage are all priced as before.
