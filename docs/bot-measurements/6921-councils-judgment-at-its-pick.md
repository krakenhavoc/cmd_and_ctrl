# Council's Judgment at its pick (#6921, S75)

Council's Judgment names no target, so the removal price never reached it:
0.60, the cast floor, in all 21 windows of #3615 round 13. The card now
declares `picked_removal`, and with `PricePickedRemoval` the cast is worth
the removal price of the permanent the bot would vote for, and its ballot
goes there. `RemovalSeesAttackGrowth` prices Kalonian Hydra, whose attack
trigger now declares `doubles_team_counters`, at its next attack's size.
`judged-928ec494-1080-s1` is B-13020-sw R8 replayed: the bot casts
Council's Judgment at the Hydra (+15.40) over Loyal Warhound (2.98).
`judged-2511ce8f-1811-s3` (Aurelia at 19 commander damage), its frozen
view given the card's new declaration, passes too.

Head to head on table B, `heuristic` against `heuristic-nopickedremoval`,
seeds 13000–13047, both seatings: 46 / 50 (47.9%, 38.2–57.8), Elo −14
(−84 to +55); same policy won both seatings in 2 deals for the change and
4 against. The four were replayed: the change's decisions in them were
Council's Judgment cast at Adeline on turn 3, at Usher of the Fallen and
at Terastodon, and its ballots following the cast; no wrong pick was
found, so they are read as noise.
