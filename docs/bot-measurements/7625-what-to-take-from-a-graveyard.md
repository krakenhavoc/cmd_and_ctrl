# #7625: what to exile or take from the graveyard

**What changed.** Winter, Cynical Opportunist's exile pick now counts what the
same trigger can put onto the battlefield next turn from the cards it leaves. A
land taken from the graveyard into the hand is priced by the bot's sources and the
lands it holds, not by its untapped mana.

**Switches.** `ExileKeepsNextPut` and `GraveyardLandsByHand`; off with
`heuristic-without:<Switch>`, joined by `+`.

**Games.** Two chairs a side, lockstep, rotation, each deal played twice with the chairs swapped, no stalls. The box was busy, so a rerun can end some games differently (#7387); that adds noise to both sides alike.
Seeds 7625000 to 7625015, against both switches off.

| table | games | wins | share (95% Wilson) |
|---|---:|---:|---|
| dsc-death-toll, golgari-reanimator, m3c-graveyard-overdrive, mkc-revenant-recon | 32 | 16 | 50.0% (33.6% to 66.4%) |
| dsc-death-toll, golgari-reanimator, blc-squirreled-away, lcc-blood-rites | 32 | 17 | 53.1% (36.4% to 69.1%) |
| both | 64 | 33 | 51.6% (39.6% to 63.4%) |

The whole batch against `heuristic-pinned`, `boteval strength --seeds 8` (curated, seeds 1000 to 1007): 32 of 48, 66.7% (52.5% to 78.3%). That is all of develop's lead over the pin, not the gain of this change.

**Suite.** With the other four issues of the batch (#7621, #7623, #7625, #7627, #7629): 2182 of 2637 before (develop `064990c032`), 2198 after, no new misses.
Fixed here: judged-75806b65-877-s1, judged-8f3ddf9f-1395-s2,
judged-eb12c1ed-2233-s1, and #7643's judged-15383311-1401-s3.

**Why it is kept.** Four judged positions, and nothing measured got worse.

**What the games cannot show.** A gain of a few points: one side won both seatings
of 7 deals, 4 with the change and 3 without. #7643 changes the same exile
pick (`ExilePutsByBoard`). With it merged (develop `d48e9d78af`), the same two tables
on seeds 7625100 to 7625107, both switches here on against off: 16 of 32, 50.0%
(33.6% to 66.4%).
