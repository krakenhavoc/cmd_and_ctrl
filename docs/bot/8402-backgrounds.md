# A Background is worth what it gives a commander (#8402, S75)

`Config.PriceCommanderGrants` (on, `commander_grant.go`,
[ADR 0251](../decisions/0251-what-a-background-gives-a-commander-creature.md))
prices a Background by the commander creature its grant goes on, from the
card's declared `commander_grant`.

- **A commander creature the seat owns is out:** the flat price plus the grant
  over two turns. If an opponent controls that creature, the grant is
  subtracted.
- **None is out:** the grant is scaled by how soon the nearest one in the
  command zone can be cast, tax included. With none castable in two turns the
  cast keeps the flat price.
- **Removal** aimed at an opposing Background reads the same, with the
  trigger's yield at half. One with no commander creature in reach is worth
  half the flat price. A team pump is left to the anthem price it already
  had.

A Background that declares no grant keeps the flat price; ADR 0251 lists which.
`heuristic-without:PriceCommanderGrants` seats today's heuristic without it.
