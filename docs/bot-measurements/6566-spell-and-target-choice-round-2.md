# Spell and target choice, round 2 (#6566, #6568, #6572, S75)

The second targeting pass took the strength suite's removal misses one
at a time. Each change is a `Config` switch with an arena name that
turns it off alone, and each was measured head to head: two seats with
the change against two without, `boteval arena --rotate --lockstep
--block-grace 0`, turn budget 60, on the nightly's three curated tables
(A, B and C as in the sections above), every deal played in both seat
orders. The Scryfall dump is from `work/s82-cards`, its 35
`reversible_card` printings flattened to their front face. Intervals
are Wilson 95% over decided games (one winner a game, null 50%).

| Change | Seeds per table | Games | Won with / without | Strength suite |
|---|---|---:|---|---|
| `PriceOwnRemoval` (#6566, kept) | 2000–2023 | 144 | 71 / 73: 49.3% (41.3–57.4) | own-removal misses 3 → 0; 214 → 217 of 236 |
| `TokenRemovalShare` 0.5 (#6568, kept) | 2000–2023 | 144 | 72 / 72: 50.0% (41.9–58.1) | wasted-removal misses 1 → 0 |
| `PriceBeneficialPicks` (#6572, kept) | 2000–2023 (B 2000–2014 in one seat order) | 135 | 68 / 67: 50.4% (42.0–58.7) | no change: the 17 help-opp views predate the flag |

**Removal at its own permanent (#6566).** With no opposing creature on
the table, Go for the Throat's only picks were the bot's own creatures,
each priced at the flat `OwnPermanentTarget`, so it destroyed its own
Consecrated Sphinx and its own 42/42 Miirym, and Despark exiled its own
Sorin. Such a pick is now priced at what losing the permanent costs
(`own_removal.go`). The game result does not move, as expected for 3 of
270 removal windows; the change removes a waste you can count at no
measurable cost, the bar the earlier passes used. `heuristic-noownremoval`
seats today's heuristic with it off.

**One-for-one removal at a token (#6568).** Mortify went at a 1/1
Thopter token, priced 3.79 by its flying body, while the opposing
commander Veyran was a legal target at 3.60. A token that is the one
pick of a spell declaring `remove` now keeps half its price
(`token_removal.go`); the commander comes first, and the token is still
the target when nothing else is worth more. Even, 72 to 72, on the bar
above. Directly: replaying 48,394 logged windows (seeds 1000–1015 on each
table, all four seats `heuristic`) with the share at 0.5 and at 1, 18
choices change, and in 16 of them a removal spell no longer goes at a
token: it is held, or aimed at a nontoken (Infernal Grasp at Avenger of
Zendikar over a Plant, Withering Torment at Syr Konrad over a Zombie).
`heuristic-notokenremoval` seats today's heuristic with it off.

**A +1/+1 counter on an opponent's creature (#6572).** A trigger's
`pick_target` said nothing of which way its pick cuts, so Bristly Bill's,
Duskshell Crawler's and Ivy Lane Denizen's counter was priced as removal
and went on an opponent's best creature (17 strength positions). The
three clauses now declare `Beneficial`, the wire carries it, and the bot
gives the counter to its own creature (`beneficial_pick.go`). The 17
positions stay misses: their frozen views predate the flag, and
`known-misses.txt` says so. Replaying 18,792 logged windows from table C
(seeds 1000–1015, all four seats `heuristic`) with the price on and off,
27 choices change, each a counter moved from an opponent's creature to
one of the bot's own. The first arena run found a loop: the Denizen's
counter on the bot's own Scurry Oak makes a Squirrel, which triggers the
Denizen again, and the game sat in it until the wall clock. The policy
now moves the pick off a target after two in a turn; 16 logged games
then ended with no stall. The head to head is even (one table-B order
stopped at 15 deals on the 30-minute wall; table B holds none of the
three cards). `heuristic-nobeneficialpicks` seats today's heuristic with
it off.
