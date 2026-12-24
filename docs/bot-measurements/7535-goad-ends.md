# #7535: "the goad ends" is no removal (`GoadEndsNoThreat`)

**What changed.** `goad_ends.go`: an opponent's legacy "goad — the goad ends"
delayed trigger (a triggered item with no ability text whose label ends "the
goad ends") is no threat to the creatures it lists. `targetedByAnOpponent`
(`sacrifice.go`, read by `dyingAnyway` and the fog-as-removal check),
`itemDooms` (`doomed_first_sight.go`) and `threatsTo` (`answers.go`) skip it.
On in `DefaultConfig`, off in `BaselineConfig` and
`heuristic-without:GoadEndsNoThreat`.

**The window.** judged48 `judged-87dad49b-751-s0` (seed 7585101, table 1,
round 5, heuristic2's upkeep): with Agitator Ant's trigger on the stack, the
bot's Walking Ballista fired all three counters at a player on 36, the last
killing it, as "counters dying anyway". It passes now and leaves
`known-misses.txt`. `TestTheGoadEndsIsNoRemovalAtTheBallista` fails with the
switch off; a card-named label ("Alela, Cunning Conqueror — the goad ends")
is read too, and any other trigger at the Ballista is still removal.

**Head to head**, `boteval strength --baseline heuristic-without:GoadEndsNoThreat`,
develop `a5a6f1cf6` plus the change, curated dump from `work/s82-cards` (35
`reversible_card` printings flattened), lockstep, rotation, turn budget 60,
seeds 7595000–7595015, both seatings:

| table | games | with | without | share | 95% CI |
|---|---:|---:|---:|---:|---|
| m3c-creative-energy, mkc-deadly-disguise, lcc-explorers-of-the-deep, otc-desert-bloom | 32 | 16 | 16 | 50.0% | 33.6–66.4% |
| mkc-blame-game, otc-desert-bloom, m3c-creative-energy, dsc-jump-scare | 32 | 16 | 16 | 50.0% | 33.6–66.4% |
| **all** | 64 | 32 | 32 | 50.0% | 38.1–61.9% |

Pairs 0 / 0 / 32 split, 0 stalls: no deal was won by the same side in both
seatings. The window is rare (an Ant goading a counters creature, then the
goader's upkeep), so the games cannot show a strength change; the change
removes a clearly wrong decision.

**Suite.** On `feat/bot-r11-judged48-1` (which holds the position): 2076 →
2077 / 2527 (pin 761); only `judged-87dad49b-751-s0` changes.

**Against the pin**, `boteval strength --seeds 8 --seed 7597000` (curated, 48
games), one binary with the switch on and off
(`--current heuristic-without:GoadEndsNoThreat`): 33 / 48 on both, 68.8%
(54.7–80.1%), Elo +137, pairs 10 / 1 / 13 split. All 48 games have the same
winner on the same turn.
