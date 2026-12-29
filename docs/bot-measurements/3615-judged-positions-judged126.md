# Judged positions, judged126 (#3615, S75)

34 all-heuristic games on develop `fbb733bd6` (roll-up 144), judged turn by
turn on **graveyard, tutor and sacrifice tables**: tutor and Entomb picks,
reanimation targets, removal targets, all-in attacks, team targeting at
Two-Headed Giant and Emperor tables, and land destruction. Every table ran
`--rotate --lockstep --block-grace 0 --turn-budget 40 --oracle-text --pressure
--decision-log --decision-log-mode all`, `GOMAXPROCS=1`, with decks from the
`work/s82-cards` dump (its 35 `reversible_card` printings flattened to their
front face). No earlier round used 1260xxxx or 1261xxxx. There were 0 stalls
and 0 draws.

| table | format | seeds | decks (wins) |
|---|---|---|---|
| T1 | Commander | 12600100–107 | m3c-graveyard-overdrive 0, dsc-death-toll 5, lcc-blood-rites 0, mono-black-aristocrats 3 |
| T2 | Two-Headed Giant | 12600200–207 | orzhov-aristocrats + m3c-graveyard-overdrive 1, lcc-blood-rites + dsc-endless-punishment 7 |
| T3 | Emperor | 12600300–305 | mkc-deadly-disguise + m3c-graveyard-overdrive + dsc-death-toll 0, lcc-blood-rites + mono-black-aristocrats + esper-control 6 |
| T4 | Commander (Strip Mine decks) | 12600400–411 | mono-black-aristocrats 4, mono-red-aggro 0, simic-ramp 5, esper-control 3 |

The Emperor logs hit the decision log's 256 MiB size cap in game 1, so that
game's last records were dropped. Use `--decision-log-mode escalated` at a
six-seat table.

## The scans

- **Tutor picks.** Demonic Tutor took Wurmcoil Engine (T1, 12600106) and,
  later, Reanimate onto a graveyard holding Plague Belcher (12600105).
  Vile Entomber took Gray Merchant beside Bastion of Remembrance, and Dread
  Return. Entomb took Dread Return at an end step. Two turns later Dread
  Return's flashback sacrificed three creatures under Bastion to return Gray
  Merchant, and the drain took heuristic1 from 22 to 7. I skimmed the 44
  land searches (Cultivate, Kodama's Reach, Rampant Growth, fetches, Myriad
  Landscape), and none stood out. Nothing to file.
- **Removal targets.** I read all 69 targeted spell casts on T1 and T2.
  The removal among them hit the best creature, a commander or the attacker in combat
  (Withering Torment at Valgavoth, Beast Within at Valgavoth for +25.8, Despark
  at Ob Nixilis). Two weak ones were the only spell on offer: Putrefy at a
  Sakura-Tribe Elder, and Infernal Grasp at a Skeleton Crew. Nothing to file.
- **All-in attacks.** There were 24 "all-in for the kill" declarations on T1
  and T2. Each one killed its target that turn; 11 of them ended the game.
  Nothing to file.
- **Team targeting.** I read every move's targets at T2 and T3 for a
  teammate's permanent or a teammate. The only ones were Emperor deploys
  ("Target teammate gains control", CR 809.3c), as intended.
- **Emperor attacks.** At 12600305, Syr Konrad attacked into an untapped
  Moldgraf Monstrosity and then a Demolisher Spawn, "blockers can't profit".
  That is right. Dictate of Erebos was on its board, so a block that killed
  Konrad cost the defender's side a creature each. The same trigger also
  made the controller's **teammate** sacrifice Francisco, Fowl Marauder, an
  engine bug: **#9940** (filed).
- **Land destruction.** On T1, at 12600101 turn 3, the `mono-black-aristocrats`
  seat sacrificed Strip Mine to destroy a Temple of Malady. That left it on
  one land, with three-drops in hand, at a four-player table (+0.48 against
  pass). On T4 Strip Mine was traded for an Island, a Path of Ancestry and a
  Mountain (+0.70 each). The row is priced as a heads-up land-for-land
  trade: **#9926** (filed and fixed, `feat/bot-r11-judged126-1`).

## #9926: the measurement

`Config.LandTradeShare` (land_trade.go). The arena runs head to head: `heuristic` ×2
against `heuristic-without:LandTradeShare` ×2. Every deal was played in both
seatings (chairs on/off/on/off, then off/on/off/on), seeds 12610000–015, on
`mono-black-aristocrats, mono-red-aggro, simic-ramp, esper-control`. The
three Strip Mine decks are at that table.

| | games | on wins | share | Wilson 95% | same side won both seatings |
|---|---|---|---|---|---|
| switch on vs off | 32 | 18 | 56.2% | 39.3–71.8% | on 2, off 0 (14 split) |

| Strip Mine destroys taken | 2 live players | 3 live | 4 live |
|---|---|---|---|
| switch on | 2 | 0 | 0 |
| switch off | 1 | 1 | 4 |

The first version of the switch exempted any land with an unspent trigger or
an activated row. With that version, the on seats still traded Strip Mine for
two City of Brass and a Terramorphic Expanse at four-player tables. The
shipped rule treats a trigger that declares nothing, and a fetch row, as part
of a mana land. The table above is from that rule.

`boteval strength --tables curated --seeds 4` against pin `7f9090ce8b6f`:

| build | wins | share | 95% CI | Elo | suite |
|---|---|---|---|---|---|
| develop `fbb733bd6` | 14 / 24 | 58.3% | 38.8–75.5% | +58 | 2804 / 2993 |
| branch | 15 / 24 | 62.5% | 42.7–78.8% | +89 | 2804 / 2993, 0 new misses |

The games differ on table 0 (`mono-red-aggro, simic-ramp, esper-control,
mono-black-aristocrats`), which holds the Strip Mine decks.

Games for the round: 146 in `games-tally/`. That's 34 judged games, 2 × 32
paired measurement games and 2 × 24 strength games.
