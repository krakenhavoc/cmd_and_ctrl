# A race keeps home what a free block eats (#9019, S75)

`Config.RaceKeepsFreebiesHome` (`race_freebie_home.go`). A two-turn race sends a
prefix of its attack order, evasive first and then biggest. An attacker the
defender kills for free went along whenever a smaller one behind it did. In
bot242's seed 2420304 Junk Winder 5/6 joined Zinnia, Emeria Angel and six Soldiers
into Octavia 8/8. The race counts no damage from such an attacker, neither now nor
next turn, and it is not home for the crack-back.

[#6597](6597-the-race-stops-once-it-qualifies.md)'s count of free kills could not see it: Octavia had one free kill
whoever went, the Winder or a Soldier. This rule weighs which creature it is.

Once the swing is chosen, each attacker that the defender's free answer kills, with
blockers that all live, is tried at home. It stays there when

- the swing without it still races and ends as soon, and next turn's kill rests on
  one attacker no more than before (#7413);
- what the swing gives away for free falls by more than the damage lost is worth
  (`DamageToOpponent` a point).

The race is estimated again for each one, because the blocker it frees blocks
something else. With the Winder home Octavia eats a Soldier, which is cheaper. With
one Soldier home she eats the next one, so the Soldiers still go.

These always go: an attacker the race needs, one already declared, one that must
attack, one its attack rewards, one that kills the commander blocking it, and any in
a swing that kills this turn. The attrition search is unchanged. `BaselineConfig()`
turns the switch off; `heuristic-without:RaceKeepsFreebiesHome` seats today's
heuristic without it. Games: [bot-measurements/9019](../bot-measurements/9019-a-race-keeps-home-what-a-free-block-eats.md).
