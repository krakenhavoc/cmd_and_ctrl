# #9124: an attacker in a lethal swing does not fight Grothama (judged112, S75)

`Config.FightPromptKeepsKill` (`fight_keeps_kill.go`) declines a "you may
have it fight <creature>" prompt (Grothama, All-Devouring's grant) for an
attacker the fight kills, when the attack at the player it attacks kills
that player with it and not without it.

## The window

Seed 11200302, round 7, seat 1 (lcc-blood-rites). Patron of the Vein
(9/9) and Cruel Celebrant (6/7) attacked seat 0, which was on 15 with no
creature: "all-in for the kill". Grothama (10/8) asked each attacker to
fight it.

- Celebrant and Clavileño declined ("decline a fight it loses").
- Patron's fight is a trade, and `fightValue` priced it above zero, so the
  bot said yes. Patron died.
- Seat 0 took 7 from Celebrant and 1 from its drain, and lived on 4.

`fightPromptAnswer` (`fight_prompt.go`, #6763) now asks `fightBreaksKill`
first. That check has three conditions:

- The named creature's power is lethal damage to the attacker
  (`damageKills`).
- The attackers that the defender's untapped creatures can't block deal at
  least its life. This uses `unblockedAt`, the crack-back's matching.
- Without the attacker, they deal less.

The fight can wait for a turn when the swing doesn't need the creature. A
fight that leaves the kill intact, or doesn't kill the attacker, keeps the
#6763 answer.

## Measured

| run | result |
|---|---|
| head to head, `heuristic` × 2 against `heuristic-without:FightPromptKeepsKill` × 2, judged112's T3 table (orzhov-aristocrats, blc-squirreled-away with Grothama, selesnya-tokens, lcc-blood-rites), 12 deals × both seatings, seeds 91240000–011 | 12 / 24, 50.0% (Wilson 31.4–68.6%). Deals won by the switch in both seatings 0, by the old policy 0, split 12. 0 stalls |
| `boteval strength --tables curated --seeds 4` against the pin `7f9090ce8b6f`, develop `c0f503768` and the branch | 14 / 24 on both (58.3%, 38.8–75.5%, Elo +58). **The same 24 games** |
| strength suite | 2768 / 2959 on both (judged 2362 / 2553), 0 new misses |

The window is rare: it needs Grothama in play and a swing that is lethal
only with the attacker that would die. The change removes a clearly wrong
answer without moving any measured game.

Tests (`fight_keeps_kill_internal_test.go`):

- `TestAttackerInALethalSwingDeclinesTheFight` replays the logged window
  with the switch on and off.
- `TestFightThatLeavesTheKillKeepsItsPrice` covers the seat on 6, where
  Celebrant alone kills, and Patron with toughness 11, which survives the
  fight. Both still say yes.
