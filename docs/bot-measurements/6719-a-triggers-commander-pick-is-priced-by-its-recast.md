# A trigger's commander pick is priced by its recast (#6719, S75)

`Config.CommanderPickByRecast` (`commander_pick.go`): in a target prompt of
the bot's own effect that offers only permanents, an opposing commander
counts at what its recast costs its owner (#7316's price for a combat
damage division), not at #2679's cap, which is about whether to spend a
card. Three known misses pass: `judged-8e917e32-1261-s3` and
`judged-959419c4-2704-s3` (Mirko passed over for a 1/1 mana creature and an
idle enchantment) and `judged-856e1482-1591-s3` (a 7/7 Olivia passed over
for a Cankerbloom). Applied to "any target" prompts as well, it also passed
`judged-433816ea-1059-s2` (Gonti) but lost `judged-d8b11db9-1077-s3` and
`judged-dfaef10e-2945-s2`: those prompts are damage whose amount no row
declares, so they keep the cap. `commander_pick_test.go` holds the pick, a
6/6 still taken over the commander, and the cap kept by a spell and by an
"any target" prompt.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:CommanderPickByRecast` on the precon tables, both seatings, rotated, lockstep | 7610000–7610003 | 48 | 24 / 48, 50.0% (36.4–63.6), Elo +0; pairs 0 / 0 / 24 split |
| `boteval strength --seeds 4` against the pin on the curated tables, develop `3fbdfe47d` then this branch | 7600000–7600003 | 24 | 17 / 24 on both, 70.8% (50.8–85.1), Elo +154; all 24 games the same winner on the same turn |

The suite is 2052 of 2502 (develop 2049, pin 750), with no position lost.
The games cannot tell it from noise.
