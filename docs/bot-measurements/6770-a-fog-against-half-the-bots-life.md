# A fog against half the bot's life (#6770, S75)

`Config.FogSavesHalfLife` (`half_life_fog.go`, defined in
[bot.md](../bot.md)), the owner's decision of 2026-12-24: the bot casts Take
the Bait against an attack that isn't lethal and costs it about half its life.

`judged-982a753d-1523-s0` passes and leaves `known-misses.txt`. At 38 life the
largest attack is read as 20, so Take the Bait's four mana are worth +1.12,
more than Mastery of the Unseen's manifest (+0.50), and the bot casts Laser
Screwdriver, whose own mana keeps the four open. `TestFogIsCastAgainstHalfTheBotsLife`,
`TestFogsManaIsHeldForHalfTheBotsLife` and `TestMasteryLeavesTakeTheBaitsMana`
fail with the switch off.

Lockstep, against `heuristic-without:FogSavesHalfLife`.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head, curated three tables (no such fog in them) | 1000–1003 | 24 | 12 / 12, every table 4 / 4 |
| arena, mkc-blame-game, group-hug, mono-green-stompy, mkc-deadly-disguise, chairs swapped, turn budget 60 | 678000–678015 | 32 | 17 / 15; one deal of 16 has a different winner |
| strength suite, switch off then on | | 2751 | 2396, 2397; the window above is the only pick that changes |

The games cannot tell the change from noise. In the 32 arena games the decision
logs show no fog cast at half life. They show Take the Bait's mana held in
seven windows of one game, all against a lethal board, which the bot could not
do before because the card is not on offer in its main phase.
