# A block reads the attackers' damage amplifiers (#7750, S75)

`Config.BlockIncomingAmps` (`block_incoming_amps.go`). In seed 7930207, round 9,
the bot on 36 life took no blocks against 18 power under a third seat's Gisela,
Blade of Goldnight, and died to exactly 36.

An opposing attacker aimed at the bot or its permanents now deals its power with
its controller's amplifiers applied (Angrath's Marauders, Torbran, Fiery
Emancipation), and with any a third seat controls whose doubling reads any source.
Gisela declares that as `any_source` on her `damage_bonus` (additive). The bot's
own Gisela and a teammate's don't double damage at the bot. When the bot also
halves what it is dealt, it takes the smaller of the two orders (CR 616.1). A card
is still priced as it is.

Bloodletter of Aclazotz doubles the life lost, not the damage, so it makes no
attacker hit a blocker harder. While its controller is the active player, the bot
counts the points it can lose before it is dead: 30 life reads as 15 (`blockLife`).
That is the defender's side of seed 9969104, where the bot fell from 30 to 4.

`BaselineConfig()` turns it off; `heuristic-without:BlockIncomingAmps` seats
today's heuristic without it.
[Measurement](../bot-measurements/7750-incoming-amplifiers.md).
