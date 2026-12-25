# A cast under an opponent's Kaervek (#8273, bot128)

`Config.PriceCastPunishers` (`cast_punisher.go`; off =
`heuristic-without:PriceCastPunishers`) charges the bot's cast the mana value
an opponent's Kaervek the Merciless may deal it, and refuses a cast that costs
its last life. Kaervek's row now declares `fires: opponent_cast`. The entry is
[`../bot/8273-a-cast-under-an-opponents-kaervek.md`](../bot/8273-a-cast-under-an-opponents-kaervek.md).

**Found in** 32 all-heuristic four-seat games on develop `c07379fcd`, seeds
12800000 + 100·t + 0…7, lockstep, rotation, `--block-grace 0`, turn budget 40,
`GOMAXPROCS=1`, decision log `all`. In seed 12800203, round 9, heuristic1 on 7
life cast Beast Whisperer into heuristic3's Kaervek (4 damage, down to 3) and
then Myr Battlesphere (+7.51), whose 7 killed it. Passing kept it alive with its
board.

| measure | develop `2850c6081` | branch |
|---|---|---|
| head to head vs `heuristic-without:PriceCastPunishers`, `dsc-endless-punishment, jund-landfall, golgari-reanimator, lcc-blood-rites` (12810000–015) and `dsc-endless-punishment, mono-red-aggro, mardu-vampires, azorius-counters` (12810100–115), both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1` | — | 33 / 64, 51.6% (39.6–63.4). Deals won by the same side in both seatings: 1 for the change, 0 for develop, 31 split. 30 of 32 deals played the same game either way. 0 stalls |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 14 / 23 decided, 60.9% (40.8–77.8), Elo +77, pairs 5 (4/1) / 6 split / 1 draw | identical game by game |
| strength suite | 2645 / 2856, 0 new misses | the same |

Kept because it removes a clearly wrong decision with no regression: a cast that
an opposing Kaervek can turn into the caster's death. The games can't show a
win-rate change. Kaervek's controller usually aims the trigger at creatures, and
the window that killed a seat came up once in 8 Kaervek games.
