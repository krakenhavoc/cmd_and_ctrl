# The five activation fixes together (#7620, #7622, #7624, #7626, #7628, S75)

Each fix was measured on its own (the files named after each issue). These
runs seat all nine switches on against all nine off:
`PriceStunRows`, `LifeLossDrawsAfterCombat`, `SpendDoomedLoyalty`,
`PlanCastPayoffsFirst`, `RockFundsActivation`, `ManaSourceWaitsForUse`,
`ReadLifeGainLock`, `ShieldCommanderAfterCombat` and `PlanOneShotRefunds`.

| tables | first seed | games | on wins | 95% CI |
|---|---|---|---|---|
| curated, three tables | 7690000 | 96 | 48 (50.0%) | 40.2–59.8 |
| precon, six tables | 7691000 | 48 | 23 (47.9%) | 34.5–61.7 |

No stalls. No difference is detectable. That is no evidence of a gain, and
these samples would not show a small loss either. The case for the switches
is the judged positions and their unit tests.
Precon ran after the branch moved onto a newer `develop`; curated ran before.

The #7622 pair went 9–15 against the pin on the curated tables, and 11–13 on
the same deals with both switches off: 21 of 24 deals ended the same.
