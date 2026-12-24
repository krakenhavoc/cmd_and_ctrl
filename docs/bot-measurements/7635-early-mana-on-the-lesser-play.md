# Early mana spent on the lesser play (#7635, S75)

Three judged windows where the bot had a creature to develop with its open
mana and did something else. They have three causes. Two are fixed.

| position | cause | after |
|---|---|---|
| `judged-e073b258-240-s1` (Bonesplitter's equip over Mother of Runes) | a first equip is a flat +0.90 whatever the mana would buy instead; Mother of Runes is +0.47 | passes, `Config.CreatureBeforeEquip` (`creature_before_equip.go`) |
| `judged-b8c02274-514-s1` (Soul Snare over Lonis, Cryptozoologist) | a one-shot permanent's cast is not charged its card (#6666), and Lonis's is: +1.60 against +1.41 | passes, `Config.OneShotCastYields` (`one_shot_yields.go`) |
| `judged-ac717378-377-s2` (a pass over Hooded Hydra face down) | Swords to Plowshares is held up at +3.32 over the face-down cast at +1.10, and the view says nothing of what turning the Hydra up gives | still missed |

`CreatureBeforeEquip` applies to an Equipment that only adds power and
toughness, with two or more opponents, when the mana does not pay for both and
the attack with the pump does not reach an opponent's last life.
`OneShotCastYields` compares the one-shot with the other permanents it would
leave unpaid, the card charged to each. A one-shot that makes mana or finds a
land does not yield.

Lonis also declares the Clue each creature makes, so `PriceEngineYield` prices
its cast in a live game. The frozen view predates that. A test adds the row to
a copy, and it then beats Soul Snare without `OneShotCastYields`.

The judge's note on Soul Snare says it left a mana unused. It did not: an
opponent's Thalia, Guardian of Thraben made it cost {1}{W}, both open lands.
The label holds without that.

Hooded Hydra's hand card carries no `turned_face_up` purpose, no reader prices
one on a morph cast (#7585 is that work), and Kaust's row that turns an
attacker up declares no purpose, only its label.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:CreatureBeforeEquip+OneShotCastYields`, curated, lockstep, rotation, turn budget 60 | 1000–1003 | 24 | 12 / 12, 50.0% (31.4–68.6), Elo +0, no stalls |
| strength suite | | 2637 positions | 2174, develop 2172; no new miss |

All 12 deals split, and each deal's two games ended on the same turn. That is
what games look like when the switches change nothing in them, so these say
nothing about strength, only that nothing broke. The Lonis declaration is in the catalog, so
both sides had it, and no curated deck in these games was checked for it. The
change is kept for the two judged decisions.

The card dump lacked 337 of the curated decks' printings. They were added to a
copy from Scryfall by oracle id, and 10 entries sharing a name with one of them
were dropped (7 `reversible_card`, 3 Ajani's Pridemate tokens).
