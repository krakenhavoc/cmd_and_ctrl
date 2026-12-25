# No attack at a player whose damage is prevented (#6762, S75)

Teferi's Protection gives its caster, until their next turn, a life
total that can't change and protection from everything, so every point
of damage dealt to them is prevented. The seat's view says both
(`life_total_locked`, and `protection from everything` in the player's
`keywords`), but the heuristic read only `cant_lose`, and it kept
attacking the seat, four times "all-in for the kill" in 160 self-play
games. With `Config.ReadLockedLife` (on, `locked_life.go`) a locked
life total counts as `CantLoseLife` (ADR 0057 Decision 6: no push,
finish or danger premium at it), and protection from everything sets
`SeatEval.NoDamage`: no attacker is sent at the seat and no kill,
commander damage included, is counted there. Two attack reads that
ignored `CantLoseLife` now honour it for any seat that has it: the
two-turn race does not end at it, and an unblockable attacker that
reaches its life is not "lethal". `heuristic-attacklocked` seats
today's heuristic without it.
