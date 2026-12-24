# #7627: targets that do little or nothing

**What changed.** The bot prices a modal trigger's stun as a stun; skips a target
whose owner is dying in this combat; takes the hexproof Equipment off an attacker it can then
answer; prices a goad by the attack and block it stops, not as removal; and casts
removal while its attacking target makes it cheaper.

**Switches.** `StunReadsModeBullet`, `PickSkipsLeavingOwner`,
`StripAttackerShield`, `PriceGoadRows`, `DiscountReleasesRemoval`; off with
`heuristic-without:<Switch>`, joined by `+`.

**Games.** Two chairs a side, lockstep, rotation, each deal played twice with the chairs swapped, no stalls. The box was busy, so a rerun can end some games differently (#7387); that adds noise to both sides alike.
Seeds 7627000 to 7627011. Tables: otc-most-wanted, mkc-blame-game,
mkc-revenant-recon, azorius-counters; and mkc-blame-game, mkc-deep-clue-sea,
otc-most-wanted, mkc-deadly-disguise.

| current side | against | games | wins | share (95% Wilson) |
|---|---|---:|---:|---|
| with the change | `PriceGoadRows` off | 48 | 26 | 54.2% (40.3% to 67.4%) |
| with the change | the other four and `ChargeWardCost` off | 48 | 24 | 50.0% (36.4% to 63.6%) |

The whole batch against `heuristic-pinned`, `boteval strength --seeds 8` (curated, seeds 1000 to 1007): 32 of 48, 66.7% (52.5% to 78.3%). That is all of develop's lead over the pin, not the gain of this change.

**Suite.** With the other four issues of the batch (#7621, #7623, #7625, #7627, #7629): 2182 of 2637 before (develop `064990c032`), 2198 after, no new misses.
Fixed here: judged-76e76d36-1566-s3, judged-bdabb941-2506-s1,
judged-ce272312-546-s3, judged-7bd6bdf4-748-s0 and judged-e2e0dba4-706-s3.

**Why it is kept.** Five judged positions, and nothing measured got worse. Goad was
measured alone because it changes the most play.

**Dropped: `ChargeWardCost`.** It charged a target for a ward paid in life, a card
or a creature, and was on in every game above. It fixed no judged position, and on
develop `49d9f4dbb0` it cost one: judged-727d890c-1866-s1, where 2 life at 30 life
moved the removal from Valgavoth (6.23) to Yawgmoth (6.24). Replayed without
it on that develop, seeds 7621500 to 7621507, three tables: the 17 switches left in
the batch on against off, 24 of 48, 50.0% (36.4% to 63.6%).

**What the games cannot show.** A gain. With goad, one side won both seatings of 2
deals, both times the changed side; without it none did. `PickSkipsLeavingOwner`
fixes no listed position alone.
