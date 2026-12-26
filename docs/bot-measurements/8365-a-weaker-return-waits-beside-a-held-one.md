# A weaker graveyard return waits beside a held better one (#8365)

`ManaSourceKeepsBestReturn` (`mana_source_wait.go`) extends #7624's
`ManaSourceWaitsForUse` ([7624](7624-a-mana-source-waits-for-a-usable-card.md)).
Every target of a mana source's "return target card from your graveyard to
your hand" row shares one sacrifice, so a target the bot could cast now
waits too while another target of the same row waits at a higher price.
data100's window (seed 10010503, round 11): Atzocan Seer took back Sunfrill
Imitator (+0.87) with Apex Altisaur's return (+5.34) held for want of mana.
It joins the suite as `judged-d6f6d9fa-2342-s1`.
`mana_source_best_return_internal_test.go` holds the window with the switch
on and off, and the usable return taken when nothing better waits.

Measured on develop `f517d34bb` (roll-up 102), `--rotate --lockstep
--block-grace 0`, turn budget 40, `--oracle-text`, `GOMAXPROCS=1`, the
flattened `work/s82-cards` dump.

| measurement | games | result |
|---|---:|---|
| head to head against `heuristic-without:ManaSourceKeepsBestReturn`, two Atzocan Seer tables (`mkc-blame-game, m3c-eldrazi-incursion, lcc-veloci-ramp-tor, m3c-creative-energy` on Planechase, seeds 8365000–015; `lcc-veloci-ramp-tor, otc-desert-bloom, dsc-death-toll, lcc-ahoy-mateys`, 8365100–115), both seatings | 64 | 33 / 64, 51.6% (Wilson 39.6%–63.4%); same side won both seatings: on 1, off 0, split 31; 31 of 32 deals the same game; 0 stalls |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 24 | 15 / 24, 62.5% (42.7%–78.8%), Elo +89; identical to develop game by game |
| strength suite | 2894 | 2689 (develop 2688: the new position); no other position changes |

The window is rare: in data100's 24 games it came up once, so the games
can't show a strength change. The case for the switch is the window and the
rule itself.
