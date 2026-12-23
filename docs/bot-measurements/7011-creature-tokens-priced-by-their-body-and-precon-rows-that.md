# Creature tokens priced by their body, and precon rows that declared nothing (#7011, #7010, S75)

`Config.PriceTokenBodies` (`token_body.go`) and catalog declarations.
Found by #3615's precon sweep (develop `ed1fd14ef`, 228 games): Migratory
Route's four 1/1 fliers priced 0.80 at the flat `TokenWeight` and were
never cast in 5 seat-games; Wolfwillow Haven's Wolf and Ant Queen's Insect
were the same flat token. Olivia, Opulent Outlaw's counters row declared no
purpose (−0.50, 0 of 85 offers), and so did Bloodtracker's counter and every
"Monstrosity N" row (only `answers: pump`). A token with a declared body is
now priced as a summoning-sick creature of that body, times `TokenBodyShare`
(0.80), never below `TokenWeight`; the three cards declare their bodies
(`creature_token_keywords` is new on the wire). Olivia declares
`team_counters: 2`, Bloodtracker `source_counters: 1`, and
`effects.Monstrosity` `source_counters: N`, priced once (a `monstrous`
creature's row prices under passing). `heuristic-flattokens` turns the token
price off.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, turn budget 60, Wilson 95%
intervals, develop `2414d1280` plus this change. The mixed tables are one
changed precon beside an aggro, a combo/aristocrats and a control curated
deck: blc-family-matters, mono-red-aggro, mono-black-aristocrats,
esper-control; blc-squirreled-away, mono-white-weenie, orzhov-aristocrats,
izzet-spellslinger; blc-animated-army, boros-voltron,
mono-black-aristocrats, esper-control; otc-most-wanted, mono-green-stompy,
orzhov-aristocrats, izzet-spellslinger; lcc-ahoy-mateys, mono-red-aggro,
orzhov-aristocrats, esper-control; mkc-blame-game, mono-white-weenie,
mono-black-aristocrats, izzet-spellslinger.

| measurement | seeds | games | result | deals won both seatings |
|---|---|---:|---|---|
| head to head against `heuristic-flattokens`, precon tables | 61000–61005 | 72 | 36 / 36, 50.0% (38.7–61.3), Elo +0 (−80 to +80) | 0 / 0, 36 split |
| head to head against `heuristic-flattokens`, the six mixed tables | 62000–62003 | 48 | 25 / 23, 52.1% (38.3–65.5), Elo +14 | 1 / 0, 23 split |
| `boteval strength` against the pin, precon tables, this change | 60000–60005 | 71 | 45 / 26, 63.4% (51.8–73.6), Elo +95 (+12 to +178) | 13 / 4, 18 split |
| the same deals, develop against the pin | 60000–60005 | 71 | 43 / 28, 60.6% (48.9–71.1), Elo +75 (−7 to +156) | 11 / 4, 20 split |
| `boteval strength` against the pin, the six mixed tables, this change and develop | 62000–62003 | 48 | 27 / 21, 56.2% (42.3–69.3), Elo +44, both; every game the same winner | 7 / 4, 13 split |
| strength suite | | 1032 positions | 891, as develop (no new miss); the pin 454 | |

The 72nd precon deal (m3c table, seed 60000, unswapped) never finishes, on
develop as on this change: the engine hangs in Ulalek's copy answer (#7021),
so both runs were stopped there and are compared over the 71 that finished.
Two of them changed winner, both on the otc table and both to the current
side.

Use, `boteval arena` with four heuristic seats, 10 games from seed 50000,
rotated, lockstep, this change against develop on the same deals:

| table | card / row | develop: taken / windows (seat-games used) | this change |
|---|---|---|---|
| four blc-family-matters | Migratory Route, cast | 1 / 9 (1 of 5) | 5 / 8 (5 of 6) |
| blc precon table | Wolfwillow Haven's Wolf (squirreled-away; peace-offering) | 0 / 28; 0 / 47 | 1 / 20; 2 / 10 |
| blc precon table | Ant Queen's Insect (squirreled-away) | 1 / 30 (1 of 3) | 8 / 48 (2 of 3) |
| otc precon table | Olivia, Opulent Outlaw's counters | 1 / 123 (1 of 10) | 24 / 31 (10 of 10) |

otc-most-wanted won 5 of those 10 games with the change and 4 without, and
mkc-blame-game (Giggling Skitterspike's monstrosity) 5 and 4. The games
cannot tell the change from noise; it is kept for the clearly wrong prices
it removes (`TestMigratoryRoutePricedByItsBirds`,
`TestOliviaPutsCountersOnTheTeam`, `TestMonstrosityPricedOnce`).
