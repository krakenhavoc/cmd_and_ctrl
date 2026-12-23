# A counter at an edict engine (#6696, S75)

`Config.PriceEdictEngines` (`edict_engine.go`, described in [bot.md](../bot.md))
prices a counter at an opponent's Grave Pact by the creatures its edicts
take from the bot. The stack now carries a card's `ability_rows`
([protocol.md](../protocol.md)), so the counter can read the triggered row.

`judged-048b60bb-2057-s2` (round 9, turn 38: Grave Pact cast beside Dictate
of Erebos and Teysa Karlov with twenty creatures behind them, and the bot
holding Force of Negation with Mana Drain to pitch) passes and leaves
`known-misses.txt`. Its frozen view's Grave Pact on the stack gains the
triggered row a live view now sends (additive, no other field touched).
`TestForceOfNegationAtGravePactPosition` fails with the switch off;
`TestForceOfNegationCountersAFedGravePact` and
`TestForceOfNegationKeepsItsCardsOffAnUnfedGravePact` pin the price.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, lockstep, rotation, turn budget 60, Wilson 95%
intervals, no stalls, develop `2fa3864fc` (roll-up 22) plus the change,
2026-12-21 UTC.

| measurement | seeds | games | result | deal pairs: current / baseline / split |
|---|---|---:|---|---|
| head to head against `heuristic-noedictengines`, curated A–C | 139000–139023 | 144 | 72 / 72, 50.0% (41.9–58.1), Elo +0 | 0 / 0 / 72 |
| `boteval strength` against the pin, curated A–C | 139200–139207 | 48 | 24 / 24, 50.0% (36.4–63.6), Elo +0 | 3 / 3 / 18 |
| strength suite | | 1143 positions | 1017, the pin 477 (develop 1016); no new miss | |

Against the pin, every game had the same winner on the same turn as
`heuristic-noedictengines` on the same deals. Develop's binary on those
deals went 23 / 25: the stack's new `ability_rows` reach both sides'
policies, and 3 of the 48 games differ from develop with the switch on
or off. Seed 139200 on table A (first seating) went to today's seat on
turn 9 where develop's pin won on turn 12; two other games kept their
winner and ended on another turn. The head to head is a mirror: Grave Pact and Dictate of Erebos
are in mono-black-aristocrats and orzhov-aristocrats, which meet the
counter decks on tables A and C, but no game reached the window. The
change is kept for the judged decision it fixes.
