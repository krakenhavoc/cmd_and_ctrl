# A discard cost sees the reanimation in hand (#8544, S75)

`Config.DiscardCostSeesGains` (`discard_cost_gains.go`, read by
`discardsCost` and by `CostFuelPrice` for a `TargetCandidate.Discard`; off =
`heuristic-without:DiscardCostSeesGains`). On in `DefaultConfig`, off in
`BaselineConfig`. The switch is in `config_hand.go`.

| run | games | on wins | share (95% CI) | deals alike in both seatings | suite |
|---|---:|---:|---|---|---|
| head to head, two seats on vs two `heuristic-without:DiscardCostSeesGains`, both seatings, `--rotate --lockstep --block-grace 0`, turn budget 40: a local Karador reanimator list (not committed, like #8528's: Survival, Putrid Imp, Exhume, Living Death, Entomb, Buried Alive and about 20 targets), `mkc-revenant-recon`, `golgari-reanimator`, `m3c-graveyard-overdrive`, seeds 19600300–319 | 40 | 20 | 50.0% (35.2–64.8%) | 19 / 20 | — |
| `boteval strength --tables curated --seeds 8` vs the pin `7f9090ce8b6f`, develop `de9ffbc72` | 48 | 29 | 60.4% (46.3–73.0%), Elo +73 | — | 2737 / 2931 |
| the same, branch | 48 | 29 | 60.4% (46.3–73.0%), Elo +73 | — | 2737 / 2931, 0 new misses |

0 stalls and 0 draws. The deck that won a deal won it in both seatings, so
the head to head is noise. Survival was used 2 times in 491 offers and
Putrid Imp 6 in 461, with the switch on and off alike. In these deals the
bot rarely held a castable Exhume or Living Death beside a creature card
to bin (Exhume was offered 16 times in 40 games). One deal's Living Death
came at a different time (offered 9 times with the switch on, 2 with it
off, cast once either way). The branch played develop's 48 games against
the pin. Kept because it removes a clearly wrong decision, a reanimator's
outlet never used for its plan, and changes nothing else measured. The
games can't show a gain at this frequency.

Tests: `aiseat/heuristic` `discard_cost_gains_test.go`. Survival discards
Sheoldred with Exhume in hand and an empty graveyard, and not with the
switch off or with Exhume gone. The same holds for Living Death. An
opponent's Archon and Grave Titan cut the credit. Asked as a discard, the
fuel order puts Sheoldred before an Elvish Mystic, and asked as an exile it
doesn't. `legal` `activation_discard_order_test.go`: a discard cost asks
the fuel order with `Discard` set.
