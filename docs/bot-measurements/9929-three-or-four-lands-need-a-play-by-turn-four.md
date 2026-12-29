# #9929: three or four lands need a play by turn four on the free mulligan

bot298, #3615 round 11, section A. Branch `feat/bot-r11-bot298-1` on develop
`fbb733bd6` (roll-up 144).

## What changed

`Config.KeepMidNeedsCast` (`mulligan_mid_cast.go`) is on in `DefaultConfig`
and off in `BaselineConfig`. On the free mulligan, the keep rules asked for a
castable spell only at the land floor (`KeepNeedsCast`: two lands, a spell by
two mana) and at the ceiling (`KeepFloodNeedsCast`: five lands, a spell by turn
four). With the switch on, a hand of three or four lands that make mana must
hold a nonland spell of mana value four or less whose coloured pips its lands
make, the ceiling's turn-four bar. A three-land hand counts on its fourth land
by then. A hand without one takes the free mulligan. A mulligan that costs a
card is unchanged.

## Why

bot298's mulligan audit: `TestMulliganAudit` base runs (`MULLAUDIT_NOCF=1`,
`MULLAUDIT_GAMES=4`, `MULLAUDIT_SEED=298000`) on the precon, curated and wide
tables, 44 four-seat games, 176 seat-games and 131 keeps on the free mulligan.
Three of those keeps cast nothing before turn five off their own lands, and all
three seats lost:

| seed, seat | deck | kept on develop | on the branch | won: develop / branch |
|---|---|---|---|---|
| 298002 s1 | blc-squirreled-away | Forest ×4, Nested Shambler {B}, Plaguecrafter {2}{B}, Kodama of the East Tree {4}{G}{G} | mulligan, then three lands, Chatterfang, Gourmand's Talent, Karn | no / yes |
| 298003 s0 | blc-family-matters | Mountain, Plains, Spectator Seating, Prismari Command {1}{U}{R}, Rapid Augmenter {1}{U}{R}, Storm of Souls, Ugin, the Ineffable | mulligan, then one land (shipped), then six | no / yes |
| 305003 s3 | mono-green-stompy | Forest ×4, Kalonian Hydra, Verdurous Gearhulk, Ghalta | mulligan, then one land (shipped), then six | no / no |

Rerunning the same 44 games on the branch changes those three first windows
and no others (3 of 176). Tests: `mulligan_mid_cast_test.go` (all three shapes
ship, a green four-drop beside three or four Forests keeps, a black four-drop
beside Forests doesn't, and a mulligan that costs a card keeps).
`TestMulliganFloodKeeps`' four-land case now runs with the switch off, since
that hand is this rule's to ship.

## Measurements

| measurement | result |
|---|---|
| head to head, `heuristic` against `heuristic-without:KeepMidNeedsCast`, precon tables, seeds 29800000–011, every deal in both seatings, lockstep, turn budget 60 | **71 / 144, 49.3% (Wilson 41.3–57.4%)**, Elo −5; pairs: same policy won both 0 (switch on) / 1 (switch off), split 71; 0 stalls |
| the one deal that swung (29800004, table 0) | blc-family-matters shipped Island, Island, Mountain beside Stroke of Midnight {2}{W}, Murmuration {4}{W}, Storm of Souls and Junk Winder, drew one land, and kept six. It is the rule doing what it says; one pair of 72 is noise |
| the rule firing in those 72 deals (mulligan audit, same seeds and seating) | 2 seats: 29800004 s1 (above) and 29801002 s1 (lcc-veloci-ramp-tor shipped Forest, Plains, Llanowar Reborn beside Marauding Raptor {1}{R}, Regal Behemoth, Austere Command and Zacama, and won) |
| `boteval strength` against the pin `7f9090ce8b6f`, curated, `--seeds 4` | 14 / 24, 58.3% (38.8–75.5%), Elo +58; pairs 2 / 0 / 10 |
| strength suite | 2804 / 2993 (combat, targeting, mana, multiplayer and choice all 100%; judged 2384 / 2573), **0 new misses** |

No difference shows in games, as expected: the rule changed 3 of 176 opening
windows in the audit and 2 seats in 72 deals. It is kept for the wrong keeps it
removes, with no regression in games or the suite.

The audit's other findings are filed: #9935 (a fetch land that names its land
types read as any colour in the opening-hand checks) and #9936 (five lands and
two spells kept on the free mulligan, which needs a counterfactual
measurement).
