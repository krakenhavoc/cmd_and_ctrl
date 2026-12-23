# A modal trigger's undeclared bullets read from their text (#7306, S75)

`Config.ModeBulletsReadText` (`mode_bullet_text.go`) prices a mode_pick
bullet that declares no purpose and no target by its printed text when
every sentence is a plain one (a Treasure, a draw, scry, a creature token
of a printed size, "you gain/lose N life"), with the answer's life
charged once on its total. Found by data33 (#3615): Black Market
Connections took Sell Contraband alone at 33–37 life (precon seed 733501
A, seat 1, turns 4–7). Off is `heuristic-modebulletsblind`.

Measured on develop `ff841eeed` (roll-up 36). Decks from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened;
lockstep, rotation, `BlockGrace` off, turn budget 60.

| run | games | result |
|---|---:|---|
| head to head against `heuristic-modebulletsblind`, two tables of four precons each holding Black Market Connections (dsc-death-toll, lcc-blood-rites, m3c-graveyard-overdrive, otc-most-wanted; dsc-endless-punishment, m3c-eldrazi-incursion, dsc-miracle-worker, mkc-blame-game), seeds 735000–735015 | 64 | 35 / 29, 54.7% (42.6–66.3), Elo +33; pairs 3 / 0 / 29 split |
| against the pin, data33's six cross-set precon tables, seeds 733000–733007, branch | 96 | 48 / 48, 50.0% (40.2–59.8); develop the same 48 / 48; 92 of 96 games the same winner, 2 flips each way |
| `boteval strength --seeds 8`, branch and develop | 48 | 29 / 19 on both, 60.4% (46.3–73.0), Elo +73; all 48 games the same winner on the same turn |

The suite is 1363 / 1586 on both (pin 559), with no new miss.
`TestBlackMarketConnectionsBuysTheCardAtHighLife` and
`TestBulletTextLeavesAnUnreadSentenceAlone` fail with the switch off;
`TestBlackMarketConnectionsPaysTheLeastLifeFacingLethal` keeps the
Treasure alone at 5 life facing a 6/6. `TestAScryBulletIsChosen` turns the
switch off for its `PriceRiders`-off half, since the life bullet beside
the scry is now read.
