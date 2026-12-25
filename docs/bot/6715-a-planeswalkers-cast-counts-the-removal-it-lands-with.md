# A planeswalker's cast counts the removal it lands with (#6715, S75)

Owner decision, 2026-12-22 (ADR 0126's amendment of that date). A walker's
cast was its body, its kind and its starting loyalty, so at 9 life facing a
25/23 Ugin was cast over Vraska, Betrayal's Sting, whose −2 takes the
creature. The server now lists `landing_abilities` on a castable walker, and
`Config.PriceLandingAbility` (`landing_ability.go`) adds the best of them:
the opposing target's removal price, as for a removal spell, less the
loyalty spent. A bounce and a steal are not counted.
`BaselineConfig()` turns it off; `heuristic-walkerlandsflat` seats today's
heuristic without it.

A removal that hangs on a sacrifice has no targets of its own to list
(Grist, the Hunger Tide's −2, "you may sacrifice a creature. When you do,
destroy target creature or planeswalker"). `Config.PriceLandingSacrifice`
(`landing_sacrifice.go`, #7652) reads the row's declared `sacrifice_payoff`
on the card and prices it as the activation is once the walker is out: the
best creature to give up, the payoff less its cost, less the loyalty spent.
The larger of the two is added. `BaselineConfig()` turns it off.

Since 2026-12-24 (#7633) `Config.PriceLandingSweep` (`landing_sweep.go`) also
counts a sweep the walker survives (Elspeth, Sun's Champion's −3), priced as on
a spell. The better of the sweep and the targeted removal counts, not both.
`heuristic-without:PriceLandingSweep` seats today's heuristic without it.
