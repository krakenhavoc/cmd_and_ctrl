# Living Death, by whose creatures come back (#6923, S75)

From #3615's round 13 lost games: Living Death was cast at a flat 1.80
right after Day of Judgment had filled an opponent's graveyard. Its six
creatures came back into Purphoros and Witty Roastmaster and killed two
seats in one resolution (A 13012 sw). The card now declares a sacrifice
sweep and `returns_graveyard_creatures`, and `Config.PriceMassReturns`
prices the returns (bot.md [Living Death, by whose creatures come
back](../bot.md#living-death-by-whose-creatures-come-back-6923-s75)).
`mass_return_test.go` pins it both ways: refused at 7 life into 17 entry
damage (the undeclared card was cast there), and cast when the bot's own
graveyard holds four 6/6s. `mass-return-6cbdd795-1300-s3` is the A 13012
sw window, replayed on develop `2c5df9b77` with decision logs and Living
Death's view carrying the new declaration. It passes, and the pin misses
it. A graveyard card's view carries no ability rows, so a returning
payoff (Witty Roastmaster) was not counted; Purphoros alone takes the
bot's life there. `Config.RememberEnterPayoffs` (below) now reads it from
the rows the policy saw earlier in the game.

Measured on develop `a50bef6da` plus the change, 2026-12-18 UTC, table A
(mono-red-aggro, simic-ramp, esper-control, mono-black-aristocrats, the
deck with Living Death), the same dump and settings as #6918 above:

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `--baseline heuristic-nomassreturns` | 1000–1015 | 32 | 16 / 16, 50.0% (33.6–66.4), Elo +0 | none: 16 split |

An exact mirror: no deal reached a Living Death decision that changed.
The change is kept for the decision it fixes, with no regression in the
games or the suite.

## A returning payoff the policy saw earlier (#6923, S75)

`Config.RememberEnterPayoffs` (bot.md [Living Death, by whose creatures
come back](../bot.md#living-death-by-whose-creatures-come-back-6923-s75)).
`TestLivingDeathRemembersAReturningRoastmaster` pins it: at 6 life, with
Witty Roastmaster and five other creatures in an opponent's graveyard and
four 6/6s in the bot's, a policy that saw Roastmaster's rows on the
battlefield earlier in the game refuses Living Death (5 damage at 6
life); a fresh policy, or one with the switch off, casts it.

Measured on develop `2414d1280` plus the change, 2026-12-19 UTC, the same
dump and settings as above:

| run | tables | seeds | games | result | deal pairs won both ways |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-noenterseen` | curated A, and mixed M1 (both hold mono-black-aristocrats, the Living Death deck, and mono-red-aggro, the Roastmaster deck) | 73000–73011 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0, no stalls | none: 24 split |
| against the pin, this change | mixed M1–M8 | 72000–72003 | 64 | 39 / 25, 60.9% (48.7–71.9), Elo +77 (−9 to +164) | 9 current, 2 pinned, 21 split |
| against the pin, develop `2414d1280`, same deals | mixed M1–M8 | 72000–72003 | 64 | 39 / 25, the same | 9 current, 2 pinned, 21 split |
| strength suite | | | 1,032 positions | 891, as develop (no new miss); the pin 454 | |

An exact mirror in the head to head: no deal reached a Living Death cast
the memory changed. Against the pin one game of 64 ended on another turn
with the same winner, on M8, which holds no Living Death. Kept for the
decision it fixes, with no regression in games or the suite.
