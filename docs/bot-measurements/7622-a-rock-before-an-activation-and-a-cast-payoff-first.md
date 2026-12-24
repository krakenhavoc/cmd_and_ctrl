# A rock before the activation it pays for, and a cast payoff first (#7622, S75)

Three judged positions where the bot's first move of the turn weakened the
rest had three causes. Two have a switch, both on in `DefaultConfig` and off
in `BaselineConfig`:

- `RockFundsActivation` (`rock_funds_activation.go`). The turn plan holds only
  casts, so Ransom Note's {2} was paid from Sol Ring and a Mountain and left
  Arcane Signet stranded. The rock goes first when the mana pays for both in
  that order only.
- `PlanCastPayoffsFirst` (`plan_cast_payoff.go`). §4's order casts the draws
  and then the rest by value, so a permanent that pays on each spell the bot
  casts went after them. It goes before the members it pays on.

| position | result |
|---|---|
| `judged-dd718204-901-s2` | passes: Arcane Signet, then Ransom Note |
| `judged-bd04429d-2070-s2` | still a miss. The frozen view's row says only "Reveal the top X cards and cast one free". Sunbird's Invocation now declares `cast_payoff` with `free_cast` and `from_hand`; with that added to the view, the bot casts it first (`TestInvocationBeforeTheSpellsItPaysOn`) |
| `judged-bbfde25a-920-s3` | still a miss, and not an order. Oversimplify is priced (+12.52) as a clean exile of all creatures, because its `sweep` does not say that each player gets a Fractal as big as the power they lost. With Island played and Kodama of the East Tree castable (+7.53), the bot still casts Oversimplify, so a land-first rule would pass the position and leave the mistake one window later |

Games are lockstep with rotation, turn budget 60, on develop `cdb6d8717` plus
the change. "Both off" is `heuristic-without:RockFundsActivation+PlanCastPayoffsFirst`.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against both off: izzet-spellslinger, blc-family-matters, blc-animated-army, mkc-blame-game | 762200–762215 | 32 | 18 / 14, 56.2% (39.3–71.8), Elo +44; pairs 2 / 0 / 14 split; 0 stalls |
| curated tables against the pin | 762300–762303 | 24 | 9 / 15, 37.5% (21.2–57.3), Elo −89 |
| the same deals, both off against the pin | 762300–762303 | 24 | 11 / 13, 45.8% (27.9–64.9), Elo −29 |
| strength suite | | 2637 positions | 2173, the pin 787, no new miss |

Deal for deal against the pin, 21 of the 24 games end the same way on the same
turn. Two go from a win to a loss and one win comes a turn later. That shows the
change reached those games, not that it lost them.

What it changes: 8 more games of today's heuristic in all four chairs of the
head-to-head table (762400–762407) were logged, and each main-phase window was
decided again with both switches off. 6 of 9116 windows differ. All six are
`PlanCastPayoffsFirst`, and all six cast the payoff first: Kessig Flamebreather
three times, Fiery Inscription twice, and Guttersnipe before Treasure Cruise.

The games can't show either rule's worth. Fewer than one window a game changes,
and every interval holds 50%. `RockFundsActivation` never fired in the 8 logged
games, so its only evidence is the position and its unit tests, and no game here
is known to have reached Sunbird's Invocation's declaration.

`judged-0cb874c7-1535-s2` (Guttersnipe before Faithless Looting) stays a miss.
The mana model spends Volcanic Island on Guttersnipe's generic cost and keeps
Exotic Orchard, which made no red there, so it can't promise Looting's {R}.
