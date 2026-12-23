# Buff Auras on the bot's own creatures (#6612, S75)

All That Glitters declared no `Purpose.Aura`, so all 4 of its casts in
the judged games went on an opponent's creature. A sweep of the catalog's
enchant-creature Auras found 100 that only help their host and declared
nothing; each now declares `AuraBenefit`. With the declaration, a buff
on the bot's own creature was priced at the host's whole worth.
`Config.ShareAuraBenefit` prices it at a quarter, so
`judged-90f1fdbc-372-s1` passes (Inspiring Overseer over All That
Glitters on Thalia).

Same 14 games as the judging (table B, seeds 9600–9613, lockstep, rotation,
all four seats `heuristic`, decision logs), 2026-12-15 UTC, decks from the
`work/s82-cards` dump:

| build | All That Glitters casts | on its own creature |
|---|---:|---:|
| develop `43f689f79` | 4 | 0 |
| this change | 3 | 3 |

On the three curated tables, 32 deals each (seeds 1000–1031), two seatings:

| run | games | current / other | share (95% CI) | Elo (95% CI) | pairs won both ways |
|---|---:|---|---|---|---|
| against `heuristic-fullaurahost` | 192 | 96 / 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 0 (all 96 split) |
| against `heuristic-pinned` | 192 | 107 / 85 | 55.7% (48.7–62.6) | +40 (−9 to +89) | 33: 22 current, 11 pinned |

The curated decks hold one of the 100 Auras, All That Glitters in
boros-voltron, so neither change moves a win on these deals. Each is kept
because it removes a clearly wrong decision. The suite passes 276 of 309,
one more than develop (the judged area goes from 18 to 19), with no new
misses.
