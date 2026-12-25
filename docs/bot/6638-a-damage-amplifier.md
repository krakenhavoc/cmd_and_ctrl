# A damage amplifier (#6638, S75)

Torbran, Thane of Red Fell ("a red source you control deals that much
damage plus 2" to an opponent or their permanents) was priced as its
2/4 body: its text is a replacement on damage, and nothing on the wire
said what it adds. With Purphoros and two Goblins on the battlefield the
bot cast Hellrider over Torbran then Fable of the Mirror-Breaker
(judged-57d52b68-1157-s2). The catalog now declares the bonus,
`Purpose.DamageBonus` (`plus`, `times`, `colors`; refused off the card,
adding nothing, or outside WUBRG): Torbran +2 for a red source, Fiery
Emancipation and City on Fire ×3, Twinflame Tyrant, Angrath's Marauders
and Gisela, Blade of Goldnight ×2. Gisela also declares `halves_taken`
(#7141): half of each damage event to her controller or its permanents
is prevented, read by a block (`Config.BlockOwnDamageBonus`). With
`Config.DamageAmplifiers` (on, `damage_bonus.go`) the bot reads it in
three places:

- **Combat.** `lethalCombat` applies each attacker's controller's
  amplifiers to its power, so a swing that kills only under Torbran is
  a kill to the attack, the push and the kill search.
- **The kill search.** An amplifier in hand is a piece, cast first in
  its line, and each damage event after it (burn, a cast or enter
  trigger's damage, the swing) counts its bonus. Life loss is not
  damage and gets none; pings and death drains are not amplified yet.
- **The cast price.** `amplifierYield` adds the extra damage the bonus
  makes over engine_yield.go's window, at `DamageToOpponent` a point:
  the bot's attackers (on half its turns), its creature-enter, upkeep
  and cast payoffs' damage as often as the engine yield expects them,
  and the burn in its hand once.

Several amplifiers apply in the order the damaged player chooses (CR
616.1), so each event is counted at the smaller order: the multipliers,
then the additions. `BaselineConfig()` turns it off;
`heuristic-noamplifiers` seats today's heuristic without it.
