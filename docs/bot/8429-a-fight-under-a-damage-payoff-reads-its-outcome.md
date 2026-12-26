# A fight at an opponent's creature reads its outcome under a damage payoff (#8429, S75)

`Config.FightPayoffReadsOutcome` (`own_fight_row.go`'s `opposingFightPicks`).
Off: `heuristic-without:FightPayoffReadsOutcome`.

**What was wrong.** #7694's `FightRowsReadOutcome` prices an activated fight
at an opponent's creature (Wayta, Trainer Prodigy) by `fightValue`. That is
the kill when the fighter's power kills the victim, less the fighter when the
victim's power kills it back. But it stepped aside whenever any permanent of
the bot's had a damage payoff (`ownDamagePayoff`, an enrage row), and then the
victim was priced as removed whatever the powers. `lcc-veloci-ramp-tor` almost
always has an enrage creature out, so in data105's games each of its three
Wayta fights was priced as a removal:

- seed 10520403, round 7: Ripjaw Raptor 4/5 into a 6/6 Patron of the Vein
  (+13.15). The Raptor died and the Patron lived.
- round 8: Kinjalli's Sunwing 4/2 into a 7/7 Patron (+4.51). The Sunwing died.
- round 11, at 10 life: Strong, the Brutish Thespian 13/13 into a 22/22 Havoc
  Eater (+32.31), the same price as Wayta 1/5's fight. Strong died and the
  Eater lived. The doubled enrage gave 6 rad counters, which cost 8 life once
  Strong's "gain life rather than lose" was gone.

**What it does now.** With a payoff on the board, the fight is priced by
`fightValue` plus `ActivateBase` for the payoff. That's how `ownFightRowValue`
already prices a fight between the bot's own creatures under a payoff. A fight
that kills nothing and loses the fighter is below passing. One that kills and
survives keeps a removal-sized price. The fighter-death exemption stays: a
fighter with a dies row, or whose death pays, keeps the old price.

Tests (`fight_payoff_outcome_test.go`): with an enrage row on the board,
neither Strong nor Wayta fights the 22/22 (with the switch off one does).
Strong still fights a 5/5. The #7406 and #7694 tests in
`own_fight_row_test.go` and `opposing_fight_row_test.go` pass as before.

Measured in
[`../bot-measurements/8429-a-fight-under-a-damage-payoff-reads-its-outcome.md`](../bot-measurements/8429-a-fight-under-a-damage-payoff-reads-its-outcome.md).
