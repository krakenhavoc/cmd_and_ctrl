# A clause that helps is offered the bot's own side first (#7854)

`Config.BeneficialOrdersOwnFirst` (`target_order.go`; off =
`heuristic-without:BeneficialOrdersOwnFirst`). The enumerator tells the
heuristic's `TargetOrder` when the clause it orders is declared `Beneficial`
(`legal.TargetCandidate.Beneficial`), and the bot's own permanents and seat
then come before every opponent's. Rootcast Apprenticeship's counters and
Squirrel clauses now declare it.

Found by judged59 (#3615), seed 7990307, round 11: the bot cast Rootcast with
three artifact sacrifices at a player with no artifact (+1.20). All 12 offers
put every counter on that player's Hydra Broodmaster. The run's decision log
was not at hand, so the window is not in the strength suite.
`TestRootcastHelpsTheBotsOwnSide` rebuilds a board like it on the real engine.

## What else is reordered

Only spells' and activated abilities' clauses are ordered; a trigger's single
pick is never cut by the cap. The other cards with a `Beneficial` clause there:
Ruinous Intrusion ("you control", so nothing changes), Inscription of
Abundance's life bullet, Fertilid, Qarsi Revenant's renew, Kiora's Follower,
Ioreth of the Healing House, Arbor Elf, Kiora, Behemoth Beckoner, Tezzeret the
Seeker, Tezzeret, Cruel Captain and Tyvar, Jubilant Brawler. Each has one
clause per announcement except Ruinous Intrusion and a kicked Inscription. The
bot's own picks keep their order among themselves, so a one-clause ability
still offers every pick of the bot's own that it offered before.

## Casts

12 four-seat games with every seat on, and the same 12 deals with every seat
off: blc-animated-army, blc-peace-offering, blc-squirreled-away and
lcc-explorers-of-the-deep, seeds 7854000–011, rotated, lockstep,
`--block-grace 0`, decision log `all`.

| | Rootcast casts | counters on its own creature | three artifact sacrifices |
|---|---:|---:|---:|
| on | 3 | 3 | 0 |
| off | 4 | 1 | 3 |

Two of the three sacrifices were priced +6.60 and one +1.20. Both runs also
cast Ruinous Intrusion twice, with the same picks, and used Kiora's Follower
three times, each time on a permanent of the bot's own.

## Head to head

`strength --no-suite --current heuristic --baseline
heuristic-without:BeneficialOrdersOwnFirst --seeds 24`, on the same four decks
(three of them hold Rootcast), seeds 1000–1023.

| games | decided | on wins | share | 95% CI | Elo | deal pairs on / off / split |
|---:|---:|---:|---:|---|---:|---|
| 48 | 48 | 26 | 54.2% | 40.3–67.4% | +29 | 2 / 0 / 22 |

There were 0 stalls. No difference is detectable: one card in a hundred
changes few games.

## Suite

2391 / 2751 before and after, with the same misses. A position freezes its
move list, so the suite cannot show a change of order.
