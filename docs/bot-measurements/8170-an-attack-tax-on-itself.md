# An attack tax on itself (#8170, data89) — not queued

data89 (#3615) played 24 all-heuristic four-seat precon games on develop
`11d2682b6` (roll-up 86). Ghostly Prison was priced at a flat +0.80 (+2.00
as a plan's leftover) at any life and against any board, and was never cast in
4 seat-games.

**The change.** A flat generic tax on attacks on its controller declares
`Purpose.AttackTaxOnYou` on the card (wire `attack_tax_on_you`, additive):
Ghostly Prison, Propaganda and Windborn Muse 2; Baird, Steward of Argive and
Archon of Absolution 1. `Config.PriceAttackTaxCasts` (`attack_tax_cast.go`; off
is `heuristic-without:PriceAttackTaxCasts`) prices the cast by the life the tax
keeps from the worst one-opponent attack, as `attackReach` counts it. Under the
tax each opponent attacks only with as many creatures as its mana permanents pay
for, tapped ones included. A lethal attack that the tax turns non-lethal, with
no other seat lethal through it, is worth `shieldLethalSave`.

| measurement | result |
|---|---|
| unit tests (`attack_tax_cast_test.go`) | off, the declared Prison is the bare price; against six 3/3s and 4 lands at 20 life it is well over the bare price, and lower against 12 lands; nothing against no creatures; a lethal save at 3 life when one seat is stopped, far less when another seat kills through the tax |
| data89's 23 own-main-phase windows with Ghostly Prison or Baird, replayed offline with the new declaration stamped | 1 decision changes. Seed 8989205, round 9: at 35 life, facing a seat with 11 creatures and 8 mana permanents, the bot casts the Prison (+3.68) over Bident of Thassa (+3.00). The other 22 are unchanged |
| seed 8989207, round 11 (the issue's first example) | +0.00, since seat 2's 11 mana permanents pay for a lethal attacker at 3 life. The Prison would not have saved the seat |
| head to head on vs off, `dsc-miracle-worker ×2, lcc-veloci-ramp-tor, blc-family-matters`, seeds 8170000–015, both seatings | on 15 / 32, 46.9% (Wilson 30.9–63.6); same policy both seatings on 0 / off 1, split 15. Ghostly Prison offered 24 times and cast in 3 of 5 seat-games on each side, the same |
| head to head on vs off, `blc-peace-offering ×2, m3c-graveyard-overdrive, otc-quick-draw`, seeds 8170100–115, both seatings | on 16 / 32, 50.0% (Wilson 33.6–66.4); every deal split. Baird offered 69 times and cast in 10 of 12 seat-games on each side, the same |

Both head-to-head runs used lockstep, rotation, `--block-grace 0`, turn budget
40, 40 life, `GOMAXPROCS=1` and the flattened `work/s82-cards` dump.

**Verdict: not queued.** The price is right where it moves, but by turn 6 or
so opponents' lands pay {2} for most of their real attackers. So the tax rarely
stops much, and the flat price was rarely far off: 1 window in 23, and no game
in 64. It doesn't beat noise, and there's no clearly wrong decision it removes.
An earlier build counted only untapped mana permanents (`producesMana`). That
priced the Prison at a lethal save almost everywhere on an opponent's board,
which was wrong.
