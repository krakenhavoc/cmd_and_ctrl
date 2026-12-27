# Only attackers they could block draw a gang's blockers (`AttackGangPastDeclared`, #8501)

An attacker is priced after the ones already declared at its seat, because earlier
attackers can draw blocks. The price counted all of them. In seed 1874 a flying
Thopter and Stridehangar Automaton were declared at Grumgully (3/3) and Incubation
Druid (1/3), so Sai, Master Thopterist (1/4, the commander) "outnumbered their
blockers" and went in for 1 damage. The two blocked Sai together and killed it.

With the switch on (`attack_gang_declared.go`):

- A declared attacker counts against the blockers only if one of them could block it.
  At a Two-Headed Giant table that includes the teammate's attackers, at either
  player of the defending team (CR 805.10d).
- A gang that kills the attacker is weighed even when it needs blockers the declared
  attackers would draw. The defender's gain is charged the damage of the smallest
  attackers it lets by.

`heuristic-without:AttackGangPastDeclared` backs it out.
