# #7912: Garruk's Wurms by the lands, Liliana's sweep spares Zombies

**Change.** Garruk, Primal Hunter's −6 declares `tokens_counted: lands_you_control`
(a new `TokenCount`, activated rows only), 6/6. Under `Config.PriceLandCountedTokens`
(`land_counted_tokens.go`) each Wurm is a 6/6 token's `CreatureValue`, times the lands
the bot controls; off (`heuristic-without:PriceLandCountedTokens`) the row keeps the
flat activation price. Liliana, Death's Majesty's −7 declares `spares_subtype: Zombie`
in place of `partial` (a declaration only, no switch; both sides of the head to head
have it).

**Head to head**, two seats each, both seatings, rotation, lockstep, `--block-grace 0`,
turn budget 40, `GOMAXPROCS=1`, cards from the `work/s82-cards` dump with its 35
`reversible_card` printings flattened (the face's name), develop `5cd172783`:

| table | seeds | games | switch on wins | share (Wilson 95%) | deal pairs (on both / off both / split) |
|---|---|---:|---:|---|---|
| atraxa-superfriends, blc-squirreled-away, atraxa-superfriends, blc-family-matters | 7912000–007 | 16 | 8 | 50.0% (28.0–72.0) | 0 / 0 / 8 |
| atraxa-superfriends, blc-peace-offering, blc-animated-army, atraxa-superfriends | 7912100–107 | 16 | 8 | 50.0% (28.0–72.0) | 0 / 0 / 8 |
| **all** | | 32 | 16 | 50.0% (33.6–66.4) | 0 / 0 / 16 |

Decks travel with their contestant under rotation, so on the first table one policy
holds both superfriends decks per seating; superfriends won every game but one, and
every deal split. The decisions it changes: with the switch on, Garruk's −6 was
taken 5 times in 4 deals (7912001 T16, 7912002 T16, 7912004 T15 and T16, 7912104 T19),
priced +113 to +168 with 9–12 lands; with it off, never. Liliana's −7 was taken on
7912107 T9 in both seatings (+21.05).

**Strength**, `boteval strength --seeds 4` (curated) against the pin, develop
`5cd172783` against this change: identical. 15 / 24 (62.5%, 42.7–78.8%), Elo +89,
pairs 7 same (current 5, baseline 2) / 5 split. Suite 2400 / 2751 on both (pin 821),
0 new misses.

**Kept:** it removes a clearly wrong decision (an ultimate worth eight 6/6s left
unused) with no regression in games or the suite. The games can't show a win-rate
change: the ultimate came up only in games the superfriends deck was already winning.

**Left:** emblems (Elspeth, Sun's Champion; Tezzeret, Cruel Captain; Liliana of the
Dark Realms), free casts (Ugin, Eye of the Storms), loyalty mana (The Aetherspark's
−10), Nissa's Forests, Grist's drain, Tezzeret the Seeker's animation and Oko's
exchange have no purpose field that says what they do.
