# A signature spell before its Oathbreaker dies (#8647, S75)

judged104 (#3615 round 11) played Oathbreaker arena tables on develop `7a5b0cf71`:
four `heuristic` seats, `--format oathbreaker --starting-life 20 --rotate
--lockstep --block-grace 0 --turn-budget 40`, with decks from the `work/s82-cards`
dump. The bot held its instant signature spell while an opponent's spell on the
stack killed its Oathbreaker, and the spell was then locked in the command zone.

**Change.** `Config.SignatureSpellBeforeItsOathbreaker`
(`signature_spell_rescue.go`): with an opponent's item on the stack that destroys,
exiles or deals lethal damage to the bot's Oathbreaker, its signature spell is not
held. Without it: `heuristic-without:SignatureSpellBeforeItsOathbreaker`.

**The same seeds, all four seats on one policy** (decision logs). A *response* is a
window with an opposing item on the stack aimed at the bot's Oathbreaker and its
signature spell castable, answered with that cast. A *lost hold* is a castable
signature spell the bot passed on, followed by its Oathbreaker leaving before the
spell was cast.

| table | seeds | games | responses, without | with | lost holds, without | with |
|---|---|---:|---:|---:|---:|---:|
| Elspeth / Tezzeret / Liliana / Chandra | 10430000–015 | 16 | 0 | 2 | 14 | 10 |
| Chandra / Garruk / Elspeth / Kenrith | 10431000–015 | 16 | 1 | 2 | 8 | 7 |

Seed 10430001, round 4, is the reported window. Without the switch Swords to
Plowshares was held at Syr Konrad, the Grim. With it, Swords exiles Syr Konrad
(+9.60) while Elspeth is still on the battlefield. The games diverge after the
first changed window, so the lost-hold columns aren't paired. Most lost holds are
an Oathbreaker that dies in combat or with no castable window between, which this
switch doesn't touch. All 64 games ended with a winner and none stalled.

**Head to head** (two seats with the switch against two without, both seatings on
the same 16 seeds, 10432000–015, rotated): 17 of 32, 53.1% (36.4–69.1%). The same
policy won both seatings on 1 seed (with the switch).

**Free-for-all.** `boteval strength --tables synthetic --seeds 8` against the pin: 8 of 16, 50.0% (28.0–72.0%), Elo +0, 0 stalls, the same as develop `7a5b0cf71`. The strength suite is 2756 / 2952 (judged 2352 / 2548, every other area 100%) with 0 new misses, the same as develop.
