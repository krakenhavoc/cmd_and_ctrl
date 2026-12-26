# Triggers that watch a tribe (#8385, S75)

`Config.PriceSubtypeTriggers` (`subtype_triggers.go`, in `config_life.go`; off
in `BaselineConfig` and as `heuristic-without:PriceSubtypeTriggers`).

**What was wrong.** Deeproot Waters ("whenever you cast a Merfolk spell, create
a 1/1 blue Merfolk with hexproof") and Sanctum Seeker ("whenever a Vampire you
control attacks, each opponent loses 1 life and you gain 1 life") declared
nothing. Each was priced at a flat proxy whatever the tribe: the Waters at
+0.90 in 35 offers beside 0, 3 or 6 Merfolk, and the Seeker at +3.66 beside 0
Vampires or 10 (bot147's seeds 1471003 T8 and 1472004 T9).

**What it does now.** `game.Purpose.FiresSubtype` (additive, `fires_subtype` on
the wire) narrows a `you_cast` row to spells of one subtype, and a
`creature_attacks` row to attacking creatures of it. It is refused on any other
row.

- **Deeproot Waters** declares `you_cast` with `"Merfolk"` and a 1/1 hexproof
  token. `cast_engines.go` reads it as it reads Monastery Mentor: with the
  Waters out, a Merfolk cast is worth the token. In a turn plan that holds
  Merfolk, the Waters goes first.
- **Sanctum Seeker** declares `creature_attacks` with `"Vampire"`, a loss of 1
  for each opponent and a gain of 1. Its cast is worth one drain for each of the
  bot's Vampires, the Seeker among them, on the share of turns its creatures
  connect (`engineTurns × engineCombatShare`). In the swing, each attacking
  Vampire costs the defender 1 life (`attack_pings.go`). That is life loss, so
  no damage amplifier doubles it.
- **Seven more cast engines** were found undeclared once
  `TestCastEngineRowsMatchThePrintedCard` read a subtype: Gilt-Leaf Archdruid,
  Lys Alana Huntmaster, Worthy Knight, Urtet, Remnant of Memnarch, Rin and Seri,
  Inseparable, Madame Hydra, Jarvis, Earth's Mightiest Butler and Kor
  Spiritdancer (Aura spells). They now declare the same field. Storyteller
  Pixie is listed as undeclared: an Adventure spell is the card's other face,
  and its type line doesn't name it.

With the switch off, the view loses every row that declares a `FiresSubtype`
(`withoutSubtypeTriggers`), so these cards read as they did before.

**Measured** (develop `aedf32e47`, roll-up 114, flattened `work/s82-cards` dump;
two seats on against two off, both seatings, `--rotate --lockstep --autopass
--oracle-text --block-grace 0`, `GOMAXPROCS=1`):

| table | seeds | on | Wilson 95% | won both seatings (on / off) | casts |
|---|---|---:|---|---|---|
| `lcc-explorers-of-the-deep, blc-squirreled-away, mardu-vampires, lcc-ahoy-mateys` | 8385400–415 | 17 / 32 | 36.4–69.1% | 1 / 0 | Waters on 6 of 43 offers, off 4 of 58 |
| `mardu-vampires, lcc-blood-rites, mono-white-weenie, orzhov-aristocrats` | 8385500–515 | 16 / 32 | 33.6–66.4% | 0 / 0 | Seeker on 4 of 5 offers, off 4 of 19 |
| both | | 33 / 64, 51.6% | 39.6–63.4% | 1 / 0 | the same deck won both seatings in 30 of 32 deals |

The games are noise. The decisions moved where the declarations say they
should: the Seeker is cast when it is offered, not held for 19 offers, and the
Waters goes down more often. No curated strength deck plays any of these
cards.

`boteval strength --seeds 4` (pin `7f9090ce8b6f`, `GOMAXPROCS=1`, `--parallel 1`)
plays the same 24 games as develop, each with the same winner on the same turn:
13 / 24, Elo +29, on both. The strength suite is 2718 / 2915 on both, with 0 new
misses.

**Left on #8385.** Champion of Dusk's X life, and the strength-suite position
(Champion of Dusk or Malakir Bloodwitch cast after a castable Vampire).
