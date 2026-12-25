# Opponents' taxes

An opponent's Rhystic Study or Smothering Tithe can ask the bot to pay
between two spells of its plan. When paying would leave the next spell
unaffordable, the bot weighs the tax against that spell. See
[An opponent's tax against the turn plan](an-opponents-tax-against-the-turn-plan-adr-0136-2026-10-09.md)
above, and the ADR's
[amendment](../decisions/0136-planning-the-turns-mana.md#amendment-2026-10-09-an-opponents-tax-against-the-plan).
To do this, the policy remembers the plan it chose until the phase
ends.
