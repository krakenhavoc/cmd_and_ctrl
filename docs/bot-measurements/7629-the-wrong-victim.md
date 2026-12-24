# #7629: damage, removal and edicts at the wrong victim

**What changed.** The bot prices a departed permanent's trigger by what it does, not
as removal; aims an edict at the player it costs the most; ages an opponent's cumulative upkeep when it
proliferates; casts no removal at what its own spell on the stack takes; and counters
the spell that would shield its own spell's target.

**Switches.** `PriceDepartedSources`, `AimEdictsByLoss`, 
`ProliferateAgesTheirs`, `OwnSpellTakesPick`, `CounterOpposingShields`; off with
`heuristic-without:<Switch>`, joined by `+`.

**Games.** Two chairs a side, lockstep, rotation, each deal played twice with the
chairs swapped, no stalls. The box was busy, so a rerun can end some games
differently (#7387); that adds noise to both sides alike. Seeds 7629000 to 7629011.
Tables: lcc-blood-rites, otc-desert-bloom, atraxa-superfriends, izzet-spellslinger;
and blc-squirreled-away, jund-landfall, dimir-ninjas, mono-black-aristocrats.

| current side | against | games | wins | share (95% Wilson) |
|---|---|---:|---:|---|
| with the change | the other four and `SacrificeKeepsMana` off | 48 | 23 | 47.9% (34.5% to 61.7%) |
| with the change | `AimEdictsByLoss` off | 48 | 24 | 50.0% (36.4% to 63.6%) |

The whole batch against `heuristic-pinned`, `boteval strength --seeds 8` (curated,
seeds 1000 to 1007): 32 of 48, 66.7% (52.5% to 78.3%). That is all of develop's lead
over the pin, not the gain of this change.

**Suite.** With the other four issues of the batch (#7621, #7623, #7625, #7627,
#7629): 2182 of 2637 before (develop `064990c032`), 2198 after, no new misses. Fixed
here: judged-84cbd9a6-1800-s1, judged-299253d8-920-s0 and judged-8f8ac39a-1745-s0,
and judged-bdeb1f2f-556-s0 by the switch dropped below.

**Dropped: `SacrificeKeepsMana`.** It kept a mana creature the bot still needs when it
must sacrifice one, and was on in the games above. #7612's `PriceLandWorth` and
`LandGiveUpColors`, on develop since roll-up 61, fix judged-bdeb1f2f-556-s0 without it.

**Why it is kept.** Three judged positions, and no measurable loss. `AimEdictsByLoss`
fixes no judged position; it is kept on its unit tests alone.

**What the games cannot show.** A gain, or a loss of a few points. One side won both
seatings of 3 deals of the five-switch run, 1 with the change and 2 without; the
edict switch decided no deal.
