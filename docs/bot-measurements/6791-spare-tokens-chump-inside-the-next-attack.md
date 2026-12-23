# Spare tokens chump inside the next attack (#6791, S75)

`Config.BlockNextAttack` (`block_next_attack.go`): when the life a combat
leaves (life less what connects) is no more than the combat power now
attacking the bot, a block whose new blockers are all creature tokens
(no commander) prices the damage it saves as a desperate block does
(`desperateSaved`, on the life curve). In Dn-9027
(`judged-422b22be-2040-s3`) the bot stopped after three Warrior chumps
at 53 life against ten attackers: 44 through left 9, and the block price
read that as survivable. It now keeps chumping with its twenty spare
Warriors. A creature card still chumps only under `BlockChumpLife`.
`heuristic-nonextattack` turns it off.

The window's label named only "Block Elenda with a Warrior". Elenda,
Edgar and Marauding Blight-Priest already had a chump each, so a further
Warrior on Bartolomé del Presidio or Pawn of Ulamog (the largest
unblocked attackers) now also passes, as the judge's own reasoning reads
("then Edgar and the other large ones"). `judged-13d84be7-1437-s0` (a
Fractal token chumps a 7/7 Karn at 16 life) passes too. The judged
blocks go from 22 to 24 of 32 (75%, 58–87), and the suite from 748 to
750 of 914 on develop `9531ed853`.

Not done here (the rest of #6791): the attackers' death and lifegain
triggers (Cordial Vampire growing on the bot's own chump, Marauding
Blight-Priest's drain) are still not read before a combat is called
survivable; a tap-for-value activation (Captivating Vampire) does not
price the blockers it taps; and `AttackKeepsBlockers` does not see a
crack-back that takes the bot to low life.

| run | seeds | games | result | deal pairs won both ways |
|---|---|---:|---|---|
| head to head, `--tables all --baseline heuristic-nonextattack` (develop `fc6fbe719` plus #6797/#6796 and this) | 1000–1007 | 80 | 39 / 39, 50.0% (39.2–60.8), 2 draws | none: 39 split |
| `boteval strength --seeds 24` against the pin, with this and #6637's change on top | 1000–1023 | 144 | 92 / 52, 63.9% (55.8–71.3), Elo +99 (+40 to +158); with #6797/#6796 alone 93 / 51, develop 86 / 58 | 24 current, 4 pinned, 44 split |

The head to head is an exact mirror: no such combat came up on these
deals. The change is kept for the judged window it fixes, with no
regression.
