# The land drop priced by the plays it leaves (#6765, S75)

`Config.LandDropBySpend` ([bot.md](../bot.md#the-land-drop-priced-against-the-turns-mana-6625-s75)).
Round 10's judged land windows (#6765) played a tapped land on a turn
whose spells needed the untapped one. Three causes, one switch: a
tapland was "idle" when any untapped land on offer cast nothing, even
with a Mountain beside it that cast Grumgully (`judged-dc1b6652-409-s0`);
a fetch that finds a tapped land was never the slow land an unlocking
Swamp goes before (`judged-a50cd815-217-s3`, Terramorphic Expanse over
the Swamp that casts Mind Stone); and a land that pays for a second
spell beside one already castable read as buying nothing
(`judged-6192784d-2204-s3`, Temple of Triumph at 5 life). The same
pricing fixes `judged-1109f082-418-s1` (#6655: the Mountain pays for
Storm-Kiln Artist and Chain Lightning) and `judged-d6dc0fba-638-s1`
(the Swamp before Bojuka Bog for Teysa).

Develop `fc6fbe719` plus the change, `boteval strength`, two seatings,
rotated, lockstep, turn budget 60, 2026-12-18 UTC, no stalls:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---|---:|---|---|---|---|
| against `heuristic-landspendoff`, tables A–E | 1000–1015 | 160 | 76 / 82, 2 draws | 48.1% (40.4–55.8) | −13 (−67 to +41) | 1 / 3 / 74, 2 with a draw |
| against `heuristic-landspendoff`, precon tables | 1000–1007 | 96 | 52 / 44 | 54.2% (44.2–63.8) | +29 (−40 to +98) | 4 / 0 / 44 |
| this change against the pin, curated | 1000–1023 | 144 | 86 / 58 | 59.7% (51.6–67.4) | +68 (+11 to +126) | 19 / 5 / 48 |
| develop against the pin, same deals | 1000–1023 | 144 | 86 / 58 | 59.7% (51.6–67.4) | +68 (+11 to +126) | 18 / 4 / 50 |

The curated tables A–C come out even against the switch off (16 / 16
each); the wide tables lean one way and the precon tables the other, all
inside the noise. Against the pin it scores the same 86 / 58 as develop
on the same deals. The change is kept for the decisions it fixes, with no
regression in the games or the suite: 753 of 914 against develop
`633c0de8c`'s 748,
the five windows above now pass, and no other position changes. Still
known misses on #6765: `judged-640ed4c9-235-s3` (its frozen view predates
#6824's checkland fields), `judged-9148a977-243-s1` (Myriad Landscape now
for Adeline on curve next turn, a two-turn plan), `judged-2031b6dd-1843-s3`
(an artifact land for the Construct) and `judged-af32aa6c-300-s1`
(Tatyova before Three Visits).
