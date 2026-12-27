# A Background priced by the commander it goes on (#8402)

2026-12-27 UTC, develop `3c55b1051` plus the branch. Switch:
`Config.PriceCommanderGrants` ([ADR 0251](../decisions/0251-what-a-background-gives-a-commander-creature.md)).
Card data: the `work/s82-cards` dumps joined, plus one card from Scryfall's API.

No curated, wide or precon arena deck plays a Background, so the head to head
uses the audit's three decks, built locally: Sarevok, Deathbringer with Noble
Heritage on orzhov-aristocrats, Karlach, Fury of Avernus with Tavern Brawler on
mono-red-aggro, and Abdel Adrian, Gorion's Ward with Inspiring Leader on
mono-white-weenie, each with one basic land fewer. wubrg-dragons is the fourth
seat. `boteval arena --rotate --lockstep --oracle-text --autopass`, today's
heuristic in two chairs against `heuristic-without:PriceCommanderGrants` in the
other two. Every seed is played twice with the sides swapped, so each side
plays every deck on every deal.

| version | seeds | games | switch on | switch off | share (Wilson 95%) |
|---|---|---:|---:|---:|---|
| first: an idle Background's cast at half price | 1521000–1521047, 1522000–1522047 | 192 | 90 | 102 | 46.9% (39.9–53.9) |
| shipped: an idle Background's cast at the flat price | 1523000–1523047, 1524000–1524047 | 192 | 96 | 96 | 50.0% (43.0–57.0) |

No game stalled. The first version was dropped because its discount held a
Background back on the turns before the commander, which are the ones to cast it
on. The bots offered Tavern Brawler 419 times and cast it 90 times, against 311
and 97 with the switch off. The two rows use different deals, and neither differs
from even by more than chance, so they don't show that one version beats the
other.

| shipped version | offered, on / off | cast, on / off |
|---|---:|---:|
| Noble Heritage | 186 / 305 | 99 / 96 |
| Tavern Brawler | 211 / 297 | 100 / 98 |
| Inspiring Leader | 355 / 377 | 93 / 91 |

Fewer offers for as many casts means the Background goes down sooner.

`boteval strength --seeds 4` against the pin, run on the first version: 14 of 24,
58.3% (38.8–75.5), Elo +58, and the same 14 of 24 with the switch off. The
suite had 0 new misses, and the suite's Go test passes on the shipped version.
The versions differ only for a card with a `commander_grant`, which those decks
don't have.

**Kept** for the right prices, not for wins: the games show no gain. They also
can't show how the six other declared Backgrounds play, since no deck here has
them; the unit tests cover their shapes.
