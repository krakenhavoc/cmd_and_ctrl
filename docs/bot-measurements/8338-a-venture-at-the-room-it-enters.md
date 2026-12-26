# A venture at the room it enters (#8338, bot141)

bot141 (#3615, round 11 A) measured `Config.PriceVentures` on develop
`06163a87d` (roll-up 96), the fix at the branch's first commit. See
[`../bot/8338-a-venture-at-the-room-it-enters.md`](../bot/8338-a-venture-at-the-room-it-enters.md).

| measurement | result |
|---|---|
| unit tests (`venture_value_test.go`) | Veteran Dungeoneer's cast with no dungeon is its body plus half of Tomb of Annihilation's 3.5 at 40 life (+1.75), and nothing with the switch off. From Goblin Lair it is half of Dark Pool's 3 (Storeroom has no creature of the bot's to take its counter). From the bottommost room it is a new dungeon's. Dungeon Map's row from Cave Entrance goes from `ActivateBase` to half of Goblin Lair's 2.5 |
| declarations (`cards/effects/tests/u/ventures_declared_test.go`) | the 12 cards and 6 activated rows declare `Ventures: 1`. A triggered row and a negative count are refused |
| `boteval strength --seeds 4 --parallel 2` (curated tables) against the pin `7f9090ce8b6f`, develop `06163a87d` vs the branch | identical game for game: 16 / 24 (66.7%, 46.7–82.0%), Elo +120, pairs 5 / 1, 6 split, 0 stalls |
| strength suite | 2675 / 2878 on both (pinned 884), with 0 new misses |

No arena deck plays a venture card (none of the 18 is in a curated, wide or
precon list), so there is no head to head to run: the unit positions are the
evidence. CLB's precons (Draconic Dissent, Exit from Exile, Party Time, Mind
Flayarrr) would be the table once a lineup plays them. Kept because it prices
what the card does where it was priced as nothing, with no change in any game
or suite position.
