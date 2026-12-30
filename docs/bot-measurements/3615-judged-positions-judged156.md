# Judged positions, judged156 (#3615, S75)

40 all-heuristic **four-seat** Commander games on develop `815694129`
(roll-up 193). Every table ran `--rotate --lockstep --block-grace 0
--turn-budget 40 --oracle-text --pressure --decision-log
--decision-log-mode all --decision-log-max-mib -1 --no-tally`, with
`GOMAXPROCS=1` and decks from the `work/s82-cards` dump. The dump's 35
`reversible_card` printings were flattened to their front face, its 2,411
art-series rows were dropped, and its 27 doubled `X // X` names were cut
to one. The tables were dealt from the 32 precon and wide decks with a
seeded shuffle (seed 156). No earlier round used seeds 1560xxxx. All 40
games ended `last_standing`, with 0 stalls.

| table | seeds | decks | rounds |
|---|---|---|---|
| F1 | 15600100–103 | selesnya-tokens, mkc-revenant-recon, lcc-blood-rites, mardu-vampires | 9–21 |
| F2 | 15600200–203 | dsc-jump-scare, lcc-ahoy-mateys, dsc-miracle-worker, dsc-endless-punishment | 11–12 |
| F3 | 15600300–303 | otc-grand-larceny, mkc-deadly-disguise, m3c-tricky-terrain, dsc-jump-scare | 9–18 |
| F4 | 15600400–403 | blc-squirreled-away, dsc-jump-scare, dsc-endless-punishment, atraxa-superfriends | 11–16 |
| F5 | 15600500–503 | otc-grand-larceny, blc-animated-army, mkc-deep-clue-sea, mkc-deadly-disguise | 11–15 |
| F6 | 15600600–603 | atraxa-superfriends, mardu-vampires, dimir-ninjas, m3c-creative-energy | 9–23 |
| F7 | 15600700–703 | mkc-blame-game, blc-family-matters, dsc-jump-scare, otc-most-wanted | 10–13 |
| F8 | 15600800–803 | dsc-miracle-worker, lcc-explorers-of-the-deep, azorius-counters, blc-animated-army | 12–13 |
| F9 | 15600900–903 | lcc-blood-rites, blc-peace-offering, dsc-jump-scare, otc-grand-larceny | 9–16 |
| F10 | 15601000–003 | lcc-veloci-ramp-tor, m3c-creative-energy, dsc-endless-punishment, mardu-vampires | 10–14 |

judged153–155 judged seeds 1535xxxx and 1541xxxx and the variant tables.
This round is new deals on a newer develop, so no window overlaps theirs.

## Method: decisive turns

For each game, the decisive turns are each losing seat's last two rounds
and the winner's last round. For 38 of the 40 games (the last two F10 games
finished after the extraction), every priced window of those turns was
rendered with the board, the deciding seat's hand and command zone, every
seat's life, the top five priced candidates and the pick. Forced windows,
the bot's own upkeep and draw waits, and passes with nothing above +1 were
dropped. Two scans then picked windows to read in full:

1. a pass while a real move was priced above +4, with no hold or wait as
   the reason;
2. a pick more than 4 below the window's top price, with no plan or hold
   as the reason.

That flagged 38 windows. Nearly all were instants and flash creatures
held for an opponent's turn, or casts waiting for the main phase. Each was
judged, and so were 34 decisive turns read end to end against what a
strong player would do (cast, hold, attack, block, target, tap). Where a
pick needed explaining, `boteval redecide` replayed it (every replay
matched its log).

## The misses

| issue | position | outcome |
|---|---|---|
| **#10317** (new, tier 2): noncreature casts into an opponent's Gleeful Arsonist at low life, none of the damage priced | `judged-d56c3b7d-1373-s0`. Seed 15600202 (F2), round 8. dsc-miracle-worker at 11 life, under a 2-power Gleeful Arsonist ("whenever an opponent casts a noncreature spell, it deals damage equal to its power to that player"). It cast Sol Ring (11 → 9), Fate Unraveler, Bident of Thassa (+3.00, 9 → 7) and Cemetery Tampering (+1.50, 7 → 5), then Retreat to Coralhelm (+0.90) at 3 the next round (3 → 1), and died that round. The position is the Tampering window at 7 life | **fixed** (`feat/bot-r11-judged156-1`) |

That's 3 wrong windows from 1 cause in the 34 decisive turns read in full
(the round 8 and round 9 casts of one seat).

**Looked at, not filed:**
- **Seed 15600103 (F1), round 9.** lcc-blood-rites at 6 life used Arch
  of Orazca's draw (+1.20) in its main phase and left Crowded Crypt
  (+14.00, five corpse counters) unused. Vandalblast destroyed the Crypt
  before the bot's next window. The Crypt's Zombies are decayed and can't
  block, so `decayedTokensWait` (#10172) holds the activation for the end
  step before the bot's turn. The Arch's 5 mana then left too little for
  it in that window. That costs a turn's tempo, not a clearly wrong
  play.
- **Seed 15600203 (F2), round 10.** dsc-endless-punishment's Bloodtracker
  took two counters for 2 life each, at 13 life. Its counters draw cards
  when it leaves, so this is arguable.
- **Seed 15600301 (F3), round 8.** Primordial Mist (+6.48) over Beast
  Within (+11.04). Beast Within is an instant, held for an opponent's
  turn. Not a miss.
- **Seed 15600103 (F1), round 11.** Deadly Tempest (+29.93) waited for
  the second main phase so its creatures could swing first. Then it was
  cast at +56.34 and took the seat at 5 to 2. Good play.
- **Seed 15600402 (F4), round 11.** Nissa's +1 before Feed the Swarm
  (+7.70). Sequenced: both went off and the attack won. Not a miss.
- **Seed 15600202 (F2), round 8.** Bident of Thassa at 9 life is still
  priced +1.16 with the fix (the life price of 2 at 9 is 1.84). Arguable
  at that life, and not part of the position.

## The fix

**#10317, `feat/bot-r11-judged156-1`.** Gleeful Arsonist's cast trigger
declared no purpose, so `castPunishLoss` (`cast_punisher.go`, #8273,
`Config.PriceCastPunishers`), which read only Kaervek-style targets that
take the cast's mana value, did not see it. The row now declares
`fires: opponent_cast`, `cast_spells: noncreature` and the new
`CasterDamagedByPower` (`game.Purpose`, `PurposeView`
`caster_damaged_by_power`): the caster is dealt damage equal to its
source's power. `CastSpells` may now narrow an `opponent_cast` row as
well as a `you_cast` one (the effects guard allows it on both).
`castPunishLoss` adds each such row's power when the cast is of its kind
(`castKindMatches`). So the life charge, the last-life refusal and
`dearOwnCastLife` read it. Creature casts are not charged, and neither
are casts under the bot's own Arsonist. There is no new Config field: the
charge rides the existing `PriceCastPunishers`.

The frozen view in `judged-d56c3b7d-1373-s0` was patched to carry the
purpose a live view now sends. The logged row had none.

## Measurements

**The suite** (`TestStrengthSuite` on the branch, develop's 3071 positions
with this round's one): **2885 / 3072, 0 new misses**, judged 2455 / 2642,
pinned 946 / 3072. Develop's code misses the new position: it cast
Cemetery Tampering in the logged game, and the position's `at_capture`
records that.

**Head to head** (a local measurement-only field, `ZZArsonist`, gated the
heuristic charge and was seated as `heuristic-without:ZZArsonist`; never
committed). Two seats with the change against two without, on F2's decks
(the Arsonist's dsc-endless-punishment with three noncreature-heavy
decks). Each deal was played in both seatings, with the same seeds:
`--rotate --lockstep --block-grace 0 --turn-budget 40 --oracle-text`.

| table | seeds | games | with the change | share (Wilson 95%) | pairs with / without / split |
|---|---|---|---|---|---|
| F2 decks | 15603100–107 | 16 | 8 | 50.0% (28.0–72.0%) | 0 / 0 / 8 |

In every deal the same chair won in both seatings, on the same turn. So
the change was inert on these eight deals: it fires only when an
Arsonist with power is out and the bot weighs a noncreature cast that the
charge prices below its alternatives. The run is underpowered: it was cut
to 16 games to fit the time box. It removes a clearly wrong decision and
shows no regression in games or the suite.

**Not done (before READY):** `boteval strength --tables curated` against
the pin. The full `go test ./...` on develop `815694129` didn't finish
inside the time box: 59 packages passed, and 4 card-test packages
(`cards/effects/tests/so`, `st`, `to`, `u`) were terminated mid-run when I
stopped a test run to free memory. On the branch, `aiseat/heuristic`,
`aiseat/suite` (`TestStrengthSuite`) and `protocol` passed.
