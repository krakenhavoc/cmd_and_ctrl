# #7621: which permanent a token copy copies

**What changed.** A pick that makes a token copy priced the original permanent.
It now prices the token: at the total size when the effect sets one (Benthic
Anomaly), as a new permanent without the original's counters or its readiness to
attack, under the legend rule, and with what the permanent triggered when it
entered.

**Switches.** `CopyPickReadsSetSize`, `ChosenCopyIsNewToken` and
`CopyPickSeesEnterTrigger`; off with `heuristic-without:<Switch>`, joined by `+`.

**Games.** Two chairs a side, lockstep, rotation, each deal played twice with the chairs swapped, no stalls. The box was busy, so a rerun can end some games differently (#7387); that adds noise to both sides alike.
Seeds 7621000 to 7621011. Tables: m3c-creative-energy, m3c-eldrazi-incursion,
blc-animated-army, selesnya-tokens; and m3c-tricky-terrain, blc-family-matters,
lcc-veloci-ramp-tor, selesnya-tokens.

| current side | against | games | wins | share (95% Wilson) |
|---|---|---:|---:|---|
| with the change | the three switches off | 48 | 24 | 50.0% (36.4% to 63.6%) |

The whole batch against `heuristic-pinned`, `boteval strength --seeds 8` (curated, seeds 1000 to 1007): 32 of 48, 66.7% (52.5% to 78.3%). That is all of develop's lead over the pin, not the gain of this change.

**Suite.** With the other four issues of the batch (#7621, #7623, #7625, #7627, #7629): 2182 of 2637 before (develop `064990c032`), 2198 after, no new misses.
Fixed here: judged-f2fb51b7-1440-s0, judged-ea036c30-1680-s2 and
judged-952f8eab-2569-s2 (the last by a narrow margin).

**Why it is kept.** Three judged positions, and nothing measured got worse.

**What the games cannot show.** Any gain: all 24 deals split between their two
seatings, so the switches decided no game.
