# Opening hands, bot28 (#3615, S75)

bot28 audited the heuristic's mulligans and London bottom picks on
develop `e08b568af` (roll-up 51): 132 all-heuristic four-seat games on
the six precon tables, the three curated tables and the two wide
tables, 12 games each, seeds 7555000 + 1000·table + game, lockstep,
rotation, turn budget 60, through `TestMulliganAudit`
(`MULLAUDIT_TABLES=precon,curated,wide`). Decks were dealt from the
`work/s82-cards` dump with its 35 `reversible_card` printings flattened.

| what | count |
|---|---|
| keep or mulligan windows | 714 (186 mulligans) |
| kept hands by size | 495 sevens, 26 sixes, 7 fives |
| London bottom picks | 33 |
| land drops missed on the seat's own turns 2–4 | 148 of 1584 (9.3%) |
| seat-games with no cast on their own turns 1–3 | 25 of 528 |

Most decisions agree with a strong player: zero- and one-land sevens are
shipped, six-land sevens are shipped, and two-land sevens with nothing
to cast by two mana take the free mulligan. Three kinds of decision did
not: a London bottom that put Sol Ring under a Talisman (#7478), one land
with Sol Ring and a second rock shipped when the mulligan cost a card
(#7479), and five lands with nothing under five mana kept on the free
mulligan (#7480, filed only: one window in 714).

## Sol Ring under a Talisman in the bottom pick (#7478)

`Config.OpeningRampByMana` (`opening_ramp_mana.go`) prices kept ramp by
the mana it makes ([bot.md](../bot.md#which-cards-a-keep-puts-on-the-bottom-3615)).
Off, as the arena's `heuristic-rampflatfloor`, seed 7561006 (simic-ramp)
put Sol Ring and Hour of Promise on the bottom and kept Talisman of
Curiosity. `TestOpeningBottomKeepsSolRingOverATalisman` is that hand, with
the switch on and off; `TestOpeningBottomKeepsSolRingWhateverTheOrder`
offers the answers the other way round, and
`TestOpeningBottomOneManaRockKeepsOneDrop` is the guard.

| measurement | seeds | games | result |
|---|---|---:|---|
| the audit game replayed with the switch on | 7561006 (curated table A) | 1 | keeps Sol Ring, Forest, Strip Mine, Field of the Dead and World Shaper; casts a spell on each of its turns 1–6 and wins (the seat lost with the switch off) |
| head to head against `heuristic-rampflatfloor`, blc and m3c precon tables, both seatings, rotated | 7571000–7571011, 7571500–7571511 | 48 | 24 / 24, 50.0% (36.4–63.6); pairs 0 / 0 / 24 split (no window came up, so the games were the same) |
| `boteval strength --seeds 8` (curated) against the pin, develop then the branch | 7570000–7570007 | 48 | identical: 31 / 17, 64.6% (50.4–76.6), Elo +104; pairs 8 / 1 / 15; all 48 games the same winner in the same number of turns |

The suite is 1982 of 2404 on both (pin 732). The games cannot tell the
fix from noise. It is kept because it removes a clearly wrong decision
with no regression.

## One land, Sol Ring and a second rock shipped (#7479)

`Config.KeepCountsFastMana` (`mulligan_fast_mana.go`) counts Sol Ring as a
second land beside a second mana source once the mulligan costs a card
([bot.md](../bot.md#the-mulligan-checks-for-something-to-cast-2693)). Off, as the arena's
`heuristic-shipfastmana`, three hands were shipped after the free
mulligan, where keeping was still seven cards.
`TestMulliganKeepsOneLandSolRingAndASecondRockAtSix` is those three hands
at seven and at six, with the switch on and off; the free mulligan, Sol
Ring with no second source, and judged-d9da91c1-6-s2's Forest and
Llanowar Elves are its guards.

| measurement | seeds | games | result |
|---|---|---:|---|
| the audit games replayed with the switch on | 7557000, 7560000 (precon), 7556009 | 3 | each keeps its seven and casts two spells on its first turn (7557000, 7560000) or from its second (7556009), where with the switch off they kept five, six and five; all three seats still lose |
| head to head against `heuristic-shipfastmana`, lcc and mkc precon tables, both seatings, rotated | 7572100–7572111, 7572200–7572211 | 48 | 24 / 24, 50.0% (36.4–63.6); pairs 0 / 0 / 24 split (no window came up, so the games were the same) |
| `boteval strength --seeds 8` (curated) against the pin, develop then the branch with both bot28 switches | 7570000–7570007 | 48 | identical: 31 / 17, 64.6% (50.4–76.6), Elo +104; pairs 8 / 1 / 15; all 48 games the same winner in the same number of turns |

The suite is 1982 of 2404 on both (pin 732). The games cannot tell the
fix from noise. It is kept because it removes a clearly wrong decision
with no regression.
