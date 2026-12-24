# The companion waits for spare mana and hand room (#6768, S75)

`Config.CompanionWaits` (`companion_waits.go`,
[bot.md](../bot.md#taking-the-companion-adr-0172-7)) is the cause behind
`judged-42eb26f1-395-s0`, Path to Exile discarded to hand size with
Jegantha kept: on round 3 the bot had paid its three lands to take the
companion into a full hand, so the cleanup owed a discard. Removal's keep
price is unchanged, since two floors for it measured worse. The frozen
discard itself stays a known miss.

| measurement | seeds | games | result |
|---|---|---:|---|
| four seats of wubrg-dragons, the only built-in deck with a companion, decision log on, develop `30d304d08` then the branch | 6768000–6768007 | 8 | develop took it 32 times, 4 of them into a hand of seven, each followed by a discard that turn (Swan Song, Swords to Plowshares, Lightning Greaves, Talisman of Curiosity); the branch took it 28 times, none into a hand of seven, and owed no such discard |
| head to head against `heuristic-without:CompanionWaits`, wubrg-dragons in all four seats, both seatings, rotated, lockstep | 6768100–6768115, 6768200–6768215 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 4 / 4 / 24 split |
| `boteval strength --seeds 8` against the pin, develop then the branch | 1000–1007 | 48 | 26 / 48 on both, 54.2% (40.3–67.4), pairs 5 / 3 / 16; three games differ, all at the wubrg-dragons table and with the same side winning |

The suite is 2053 of 2502 against develop's 2052 (pin 750).
`judged-89d511f4-598-s1` (Nature's Lore and Arcane Signet over the
companion) passes and leaves `known-misses.txt`. `judged-15cb6502-1068-s3`
now holds Go for the Throat rather than spend its mana on Jegantha, and
stays a miss because the judge casts it at once. The games cannot tell the
change from noise. It is kept because it removes clearly wrong decisions
with no regression in the games or the suite.
