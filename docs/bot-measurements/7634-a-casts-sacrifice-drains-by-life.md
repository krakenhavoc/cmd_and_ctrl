# A cast's sacrifice drains by life (#7634, S75)

`Config.CastDeathDrainByLife` (`cast_death_drain.go`): what the deaths a cast
pays for drain is priced at the life each seat is on.

On `judged-9c0352b2-1793-s1` the last opponent is at 5 and Cauldron of Essence
is on the battlefield. The judge wants Deadly Dispute, sacrificing the 3/3
Elephant token or Meteor Golem. The bot cast Elvish Mystic. A `death_payoff`
row credited a sacrifice 0.60 whatever it drained, while the same life lost to
a targeted spell is read off the seat's life curve. At 5 life that is 3.48,
plus 0.12 for the life gained.

Prices with the Cauldron's drain declared on a copy of the view:

| move | drain not declared (the frozen view) | declared, switch off | declared, switch on |
|---|---:|---:|---:|
| Deadly Dispute, the Elephant | -2.00 | -1.40 | **+1.60** |
| Deadly Dispute, Meteor Golem | -2.75 | -2.15 | +0.85 |
| Elvish Mystic | +0.10 | +0.10 | +0.10 |
| Deadly Dispute, Titania | -5.09 | -4.49 | -1.49 |
| Deadly Dispute, Sheoldred | -6.71 | -6.11 | -3.11 |

The other two reasons listed on the issue were left alone:

- **The Treasure.** It is already counted, at `TokenWeight` (0.50). What it
  buys here is Elvish Mystic, worth 0.10, so saying that the token is a
  Treasure would add nothing. With the Dispute gone, Golgari Rot Farm tapped
  and a Treasure in its place, the bot does cast the Mystic.
- **The body.** The Elephant keeps its board value (3.70). #4991 lowered the
  price of spare tokens and lost games.

The credit is only for a cast. An activated outlet can wait until its drains
kill, so it keeps the flat 0.60. The bot's commander keeps it too.

Tests: `cast_death_drain_test.go`, and
`suite/issue7634_deadly_dispute_test.go`, which runs the judged board with the
drain declared on a copy. The switch is off in the baseline.

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:CastDeathDrainByLife`, mono-black-aristocrats, orzhov-aristocrats, mono-white-weenie, simic-ramp | 9300–9311 | 24 | 12 / 24 |
| the same, dsc-endless-punishment, dsc-miracle-worker, dsc-death-toll, dsc-jump-scare | 9300–9311 | 24 | 12 / 24 |
| both, `GOMAXPROCS=1`, both seatings | | 48 | 24 / 48, 50.0% (36.4–63.6), all 24 deals split, 0 stalls |

Suite: 2392 of 2751 before and after (pin 821), no new miss. The frozen view
predates the Cauldron's declaration, so the position stays a known miss. Of
2793 positions one decision changed: `judged-454512ca-1705-s3` (last opponent
at 9, three drain rows) went from Undead Butler, which its judge rejects, to
Deadly Dispute sacrificing Bloodghast. The judge wants Wurmcoil Engine
sacrificed, so it is still a miss. Prices also moved, without a change of
decision, on `others-only-d638d5c8-1379-s3`: Altar's Reap sacrificing Woe
Strider, one of its accepted moves, from -2.61 to +2.67.

What this cannot show: the switch acts only with a sacrifice-cost spell in hand,
a declared drain on the battlefield and a seat in the danger zone (10 life or
less), so a short run may never reach it.

**The games barely exercise it.** In 48 games the switch raised the price of 49
offered casts, all on turn 11, by 0.03 each. They show no harm and say nothing
about the case it was written for, a last opponent close to dead.
