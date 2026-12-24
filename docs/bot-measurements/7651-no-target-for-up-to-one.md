# "Up to one target" answered with none (#7651)

The move list for a trigger's "up to one target" prompt now ends with an
answer that names no target. `Config.DeclineUpToPicks` (`decline_up_to.go`)
prices it at nothing, so the bot takes it only when every candidate is priced
below nothing. `heuristic-without:DeclineUpToPicks` never takes it.

`TestUpToOneTargetPromptOffersNoTarget` and
`TestUpToOneTargetAnsweredWithNoTarget` (Hazel's Brewmaster) fail without the
new answer.
`TestUpToOneTargetIsDeclinedOnlyWhenEveryPickHurts` holds the declines and the
picks that must stay: an unread clause over the bot's own creature, and any
clause with a candidate worth something.
`TestAnUpToPickPricedAtNothingIsStillTaken` holds the tie.

Develop `becc201f0` plus the change, decks from the `all-cards` dump with its
35 `reversible_card` printings flattened:

| measurement | seeds | games | result |
|---|---|---:|---|
| `boteval strength --tables precon --seeds 4` against `heuristic-without:DeclineUpToPicks` | 1000–1003 on each of 6 tables | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| four of today's seats on the blc precon table, lockstep, rotated, every decision logged | 7651000–7651005 | 6 | the no-target answer was on offer 6 times and never taken |

The strength suite is 2175 of 2637 before and after (pin 787), no new miss.
Its positions are frozen move lists, so none holds the new answer.

Every pair split, so no game's winner depended on the switch. The games show no harm and no gain. They hold
no decline, so what they say about the new answer is that the bot kept making
the picks it made before.
