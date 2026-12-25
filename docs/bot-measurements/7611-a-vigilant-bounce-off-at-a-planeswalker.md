# A vigilant bounce-off at a planeswalker (#7611)

`Config.WalkerBounceOff` (`attack_walker_bounce.go`) is on in `DefaultConfig`
and off in `BaselineConfig`. `heuristic-without:WalkerBounceOff` seats today's
heuristic with it off.

`judged-41b97135-1738-s3`: the vigilant 1/5 Ms. Bumbleflower can attack a
player on 37 or that player's Garruk, Cursed Huntsman on 2 loyalty. Both of
that player's untapped creatures (Horizon Explorer 2/4, Pitiless Plunderer 1/4)
stop it, and neither kills it. The player attack got #6795's bounce-off price
(+0.10, "nothing to lose"). The walker attack was worth exactly nothing: the
walker price has the defender's best block keep the whole loyalty, and no
bounce-off price reached it. With the switch on, the walker attack passes the
same checks (`bounceOff`, `bounceOffSafe`, vigilance). It is priced
0.10 × (1 + 1/2) = +0.15 and is sent as the attack with nothing to lose.

Develop `99ec60b66` (roll-up 80), the `work/s82-cards` dump with its 35
`reversible_card` printings flattened.

| measure | develop | branch |
|---|---|---|
| strength suite | 2593 / 2810 (pin 847) | 2594 / 2810: `judged-41b97135-1738-s3` passes, 0 new misses |
| `boteval strength --seeds 4` against the pin | 16 / 24, 66.7% (46.7–82.0%), Elo +120; pairs 6 (5 / 1) same, 6 split; 0 stalls | the same; all 24 games had the same winner on the same turn |
| head to head on vs off, two seats each, both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40, `GOMAXPROCS=1`, seeds 9393100–107 and 9393200–207 | — | 16 / 32, 50.0% (33.6–66.4%); pairs 0 same, 16 split; 0 stalls |

The head to head tables were `atraxa-superfriends, selesnya-tokens,
blc-family-matters, blc-squirreled-away` and `blc-animated-army,
otc-most-wanted, mkc-blame-game, m3c-eldrazi-incursion`. Their decision logs
hold 4 bounce-off attacks, all at players, and none at a planeswalker, so the
games measure nothing about the switch. It is kept because it removes a clearly
wrong choice and changes nothing else measured.

Tests: `attack_walker_bounce_internal_test.go`.
`TestVigilantBounceOffGoesAtTheWalker` fails with the switch off.
`TestBounceOffAtTheWalkerNeedsVigilance` is the guard: without vigilance, the
attacker only costs a blocker, so the walker attack is not priced.
