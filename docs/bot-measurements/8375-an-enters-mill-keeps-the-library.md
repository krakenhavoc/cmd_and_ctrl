# An enters trigger's self-mill keeps the library (#8375, data101)

data101 (#3615, round 11 A) played 24 all-heuristic four-seat precon games on
develop `f517d34bb` (roll-up 102): lockstep, rotation, `--block-grace 0`, turn
budget 40, 40 life, `--oracle-text`, `--pressure`, `GOMAXPROCS=1`, decision
log `all`, decks dealt from the `work/s82-cards` dump (its 35
`reversible_card` printings flattened, art-series rows dropped, doubled
`X // X` names cut). Seeds are 10110000 + 100·t + 0…3, and every precon sits
at exactly one table. The lineups come from fixed-seed shuffle 16850:

- T1 `lcc-ahoy-mateys, mkc-deadly-disguise, dsc-miracle-worker, dsc-jump-scare`
- T2 `blc-squirreled-away, otc-desert-bloom, dsc-endless-punishment, otc-quick-draw`
- T3 `blc-animated-army, dsc-death-toll, otc-grand-larceny, blc-family-matters`
- T4 `m3c-creative-energy, lcc-veloci-ramp-tor, lcc-explorers-of-the-deep, otc-most-wanted`
- T5 (Planechase) `m3c-eldrazi-incursion, mkc-revenant-recon, mkc-blame-game, lcc-blood-rites`
- T6 (Planechase) `m3c-graveyard-overdrive, blc-peace-offering, mkc-deep-clue-sea, m3c-tricky-terrain`

**The miss.** Seed 10110301, heuristic2 (`dsc-death-toll`, Winter, Cynical
Opportunist), its own precombat main in round 14, at 19 life with a library
of 7 after its draw. It cast Worldspine Wurm, then Deadbridge Chant at +3.00
(`cast permanent`). "When this enchantment enters, mill ten cards" took all
seven, and the seat lost to its next draw at 18 life. Its library by its own
upkeep from round 9: 63, 55, 44, 30, 20, 9.

The same seat's Cemetery Tampering mill was declined at libraries of 20 and 9
("3 cards would leave the library too short (#7175)"). But Deadbridge Chant's
enters row reached the bot as `{"kind":"triggered","label":"Mill ten
cards","enters":true}` with no purpose, and `Purpose.SelfMills` was read only
on an activated row.

**The change.** Two parts:

- Catalog: 15 enters rows that mill their controller a fixed count now declare
  `Purpose.SelfMills` (`effects.TriggerWithPurpose`): Deadbridge Chant 10;
  Laboratory Brute 4; Necromancer's Assistant, Excavation Mole, Venomous
  Hierophant, Billowing Shriekmass, Eerie Soultender, Moldgraf Millipede,
  Glowspore Shaman and Pothole Mole 3; Wailing Ghoul, Snooping Newsie,
  Platypus-Bear, Mire Triton and Ooze Patrol 2. An optional mill (Mineshaft
  Spider), an "enters or dies" helper (Crow of Dark Tidings) and a conditional
  mill (HYDRA Troopers) are left as they were.
- Heuristic: `Config.CastMillsKeepLibrary` (`enters_self_mill.go`, read in
  `moves.go`'s `valueOfCast` after #8076's X-search wait; the field is in
  `config_graveyard.go` after `MillsKeepLibrary`; off is
  `heuristic-without:CastMillsKeepLibrary`) declines the cast when the
  declared mill would leave the library under `selfMillShort`'s floor. A
  face-down cast is left alone.

| run | result |
|---|---|
| unit tests (`enters_self_mill_test.go`) | the Chant is declined at a library of 7 and cast at 60. With the switch off it is cast at 7. An enters row with no declared mill is cast as before. A face-down cast gets no enters-mill refusal |
| catalog test (`tests/cr/deadbridge_chant_self_mill_test.go`) | each of the 15 enters rows declares its count |
| data101's seed 10110301 replayed on the branch (T3, `--games 2 --seed 10110300 --rotate`) | 10110300 is the same game. In 10110301 the Chant waits, and `dsc-death-toll` **wins** at 18 life, where develop decked it in round 15 |
| head to head, two `heuristic` against two `heuristic-without:CastMillsKeepLibrary`, both seatings, rotation off, seeds 10119000–015 (T3's four decks) and 10119100–115 (`m3c-graveyard-overdrive, lcc-blood-rites, dsc-death-toll, mkc-revenant-recon`) | 33 / 64, 51.6% (Wilson 39.6–63.4). 31 of 32 deals split, 1 won by the switch on in both seatings, 0 by it off. 0 stalls |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f`, branch and develop `f517d34bb` | the same game for game (24 of 24): 15 / 24, 62.5% (42.7–78.8), Elo +89, pairs 5 (current 4, pin 1) / 7 split, 0 stalls |
| strength suite | 2688 / 2893 on both, 0 new misses |

Only `dsc-death-toll` among the 24 precons holds one of the 15 cards, so the
games can't separate the two sides. The change is kept because it removes a
clearly wrong decision (a mill that decks the bot) and regresses nothing.

Left out: Professor Onyx's +1 ("look at the top three, put one into your hand
and the rest into your graveyard") declares nothing either. In 10110301 it was
taken at libraries of 18, 9 and 0, at +0.90. Declaring it would reprice the
whole row, so that is left for its own change.
