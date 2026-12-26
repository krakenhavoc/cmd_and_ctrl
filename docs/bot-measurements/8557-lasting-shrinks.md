# #8557: a -1/-1 counter is removal only when it kills (bot195)

**Change.** The catalog now declares what a "put N -1/-1 counters on target
creature" row does to its pick: `effects.LastingShrink(slot, n)`, a lasting
harm whose `Pump` is −N/−N. `checkLasting` accepts that Pump on a lasting harm
and nothing else: power and toughness equal, both negative, no keyword. Eleven
rows that declared `AnswerRemove` and no target entry now carry it:

- Yawgmoth, Thran Physician, Fevered Convulsions, Vedalken Anatomist, Serrated
  Arrows and Gore Vassal (abilities);
- Scar, Instill Infection, Grim Affliction, Virulent Wound, Blight Rot (four
  counters) and Blur of Blades (spells).

The rows left out pick several targets with different counts (Incremental
Blight, Splendid Agony), add damage beside the counter (Puncture Bolt), are
modal or random (Attempted Murder, Six-Sided Die, Torment of Venom), or put
the counters on every creature (Carnifex Demon).

`Config.PriceLastingShrinks` (new `lasting_shrinks.go`, read in
`target_purpose.go` just before `lastingMarkValue`; the field is in
`config_general.go` after `PriceLastingMarks`; off =
`heuristic-without:PriceLastingShrinks`) prices each pick:

| pick | price |
|---|---|
| an opponent's creature the counters kill (CR 704.5f, 704.5g) | `cardTargetValue`, the removal price |
| an opponent's creature they only shrink | the power and toughness lost (`CreatureValue` before less after), × `RemovalConfidence` |
| the bot's own creature | `-shrinkLoss` |

With the switch off, `lastingMarkValue` skips such an entry, so a pick keeps
the removal price it had before the row declared anything. `ShrinksAreDeaths`
(`kill_drains.go`) reads the declared counters too, so a kill still credits
the death drains.

**The window.** `judged-f4c94d59-1029-s0` (judged97, 9700304 round 6,
orzhov-aristocrats) is queued on `feat/bot-r11-judged97-2` and isn't in develop
yet, so this branch is stacked on that one. Its frozen view gets the entry the
server now sends: the two Yawgmoth rows gain `targets: [{slot 0, lasting harm,
pump −1/−1}]`. The suite is told what the row says, as `judged83` positions
are.

| | develop + #8554 | this branch |
|---|---|---|
| the counter on Covetous Dragon (6/5, lives as a 5/4) | **+3.31**, chosen | below pass |
| the counter on the Pest it kills | −5.78 | −5.98 |
| choice | sacrifice Teysa for the counter on the Dragon | **Cast Doomed Traveler** (+0.65), accepted |

The known-miss file is deleted. `TestOutletChargesTheCommander8554` now reads
the Covetous Dragon move's price, not the chosen move's (the bot no longer
chooses it); it still shows the recast's charge.

| measurement | result |
|---|---|
| tests | `TestLastingShrinkKillsOnlyWhatItKills` (declared: the counter goes on the 1/1 it kills, not the 6/5; off or undeclared: the 6/5), `TestYawgmothCounterIsNotRemoval8557` (on: Doomed Traveler; off, or the entry stripped: the sacrifice for the counter on the Dragon), `TestLastingPumpGuard` (the catalog guard's new cases) |
| head to head, two chairs on against two off (`heuristic-without:PriceLastingShrinks`), both seatings, the same deals, `--lockstep --block-grace 0`, turn budget 40 | `orzhov-aristocrats, izzet-spellslinger, mono-red-aggro, wubrg-dragons`, deals 9800000–023: on 24 / 48, **50.0% (Wilson 36.4–63.6%)**, 0 stalls, 0 draws. All 24 deals split: the same chairs won both seatings |
| `boteval strength --seeds 4` against the pin `7f9090ce8b6f` | 15 / 24, 62.5% (42.7–78.8%), Elo +89, 0 stalls. The same run on the base (`feat/bot-r11-judged97-2`, `a9afd5a89`) gives 14 / 24, 58.3% (38.8–75.5%), Elo +58. One game differs: table 2 seed 1000 (swapped=false) goes to current at turn 14 |
| strength suite | 2739 / 2933: `judged-f4c94d59-1029-s0` passes. 0 new misses |
| smart-pass agreement | `internal/legal/testdata/smart_pass_agreement.json` regenerated: only the Yawgmoth rows' added `targets` entry changes |

The games show no difference beyond noise. What the change fixes is a clearly
wrong decision: a 6/5 was priced as killed by a −1/−1 counter.
