# A cast that takes the crown (#8104, judged72)

judged72 (#3615) scanned every card offered 10 or more times and never
used in its 24 four-seat precon games (develop `99ec60b66`, seeds
7272000 + 100·t + g). **Court of Locthwain was offered 20 times in two
otc-grand-larceny seat-games and never cast.** Its "You become the
monarch" enters row declared nothing, so the cast was an enchantment's
flat +2.00, whoever held the crown.

**The change.** `effects.WhenThisEntersYouBecomeTheMonarch`, the row 32
catalog cards share (eleven Courts, Regal Behemoth, Palace Jailer, Queen
Marchesa and others), now declares `Purpose.BecomesMonarch` (wire
`becomes_monarch`, additive). `Config.PriceCrownCasts` (`crown_cast.go`;
off is `heuristic-without:PriceCrownCasts`) adds #7225's
`CrownCards` cards (2) to the cast of such a permanent while the bot is
not the monarch. It adds nothing once the bot is the monarch, because
becoming it again changes nothing (CR 725.3). The row is not `Priced()`,
so no other reader sees it.

| measurement | result |
|---|---|
| unit tests (`crown_cast_test.go`) | with no monarch or an opponent holding the crown, Court's cast gains more than 1 over the switch off; as the monarch, the price is the same |
| the 20 Court windows replayed offline, their frozen views stamped with `becomes_monarch` as the server now sends it | the bot casts Court in 2 (round 8 over Aminatou's Augury at +3.60, round 9 over Raul, Trouble Shooter at +3.73). The other 18 are unchanged: land drops, Gonti from the command zone, Sower of Temptation, Sol Ring, Cultivate, Drakuseth. Off, the bot never casts it |
| head to head, on vs off, T2's lineup (lcc-ahoy-mateys, mkc-blame-game, otc-grand-larceny, m3c-eldrazi-incursion), seeds 7272700–715, both seatings, lockstep, `--block-grace 0`, turn budget 40, `GOMAXPROCS=1` | on 16 / 32, 50.0% (Wilson 33.6–66.4). Deals the same policy won in both seatings: 0 each. 0 draws, 0 stalls. Noise: one card in a hundred-card deck |
| `boteval strength --seeds 4` (curated tables, flattened `work/s82-cards` dump) against the pin, on develop `99ec60b66` | identical to develop: 16 / 24 (66.7%, 46.7–82.0%), Elo +120, pairs 5 / 1 / 6 split, 0 stalls. Suite 2593 / 2810 (pin 847), no new miss |

Kept because it removes a clearly wrong decision (a strong four-drop never
cast), with no regression in games or the suite. Court's upkeep row
("exile the top card of target opponent's library…; if you're the monarch,
cast a spell from among them free") is still undeclared.
