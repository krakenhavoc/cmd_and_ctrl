# A tapped land weighed over two turns (#6765, S75)

`Config.LandDropTwoTurns` ([bot.md](../bot.md#the-land-drop-priced-against-the-turns-mana-6625-s75)).
Two of #6765's land windows were left for a plan that looks ahead: the
one-turn spend search played the untapped land whenever it made this
turn's plays bigger. That pushed the tapped land onto a later turn that
needed its mana more. `judged-9148a977-243-s1`: Plains over Myriad
Landscape, and Adeline a turn late. `judged-be9d728a-548-s0`: Swamp over
Goldmire Bridge. Both orders spend the same mana value over two turns
(4 and 4, 7 and 7), and in each the tapped-land order casts the
commander a turn earlier. That is the rule. Two broader versions were
dropped. Playing the tapped land on any equal spend lost three suite
windows where the untapped land is right: `judged-1109f082-418-s1` (no
commander), `judged-287e7f5a-334-s0` (the fastland casts Veyran now) and
`judged-6192784d-2204-s3` (at 5 life; the rule is now off below
`DangerLife`). Playing it on any larger two-turn spend broke #6776's
unit tests: a one-drop on turn 1 would wait for a two-drop on turn 2,
since the search counts no draw. `TestTaplandNowPutsTheCommanderOnCurve`
pins the rule, the same hand without a commander, and the life floor.

Decks from the `work/s82-cards` dump with its 35 `reversible_card`
printings flattened, `boteval strength`, two seatings, rotated, lockstep,
turn budget 60, 2026-12-18 UTC, develop `c5fa6470f` plus the change:

| run | seeds | games | current / other | share (95% CI) | Elo (95% CI) | deals won both ways (current / other / split) |
|---|---|---:|---|---|---|---|
| against `heuristic-landoneturn`, tables A–E | 1000–1007 | 80 | 40 / 40 | 50.0% (39.3–60.7) | +0 (−76 to +76) | 0 / 0 / 40 |
| this change against the pin, curated | 1000–1007 | 48 | 32 / 16 | 66.7% (52.5–78.3) | +120 (+18 to +223) | 8 / 0 / 16 |
| develop against the pin, same deals | 1000–1007 | 48 | 32 / 16 | 66.7% (52.5–78.3) | +120 (+18 to +223) | 8 / 0 / 16 |

An exact mirror in both runs: the window did not come up on these deals.
(The broader version that also took a larger two-turn spend scored
37 / 37 head to head over 74 games and 31 / 17 against the pin.) The
change is kept for the two decisions it fixes, with no regression. The
strength suite passes 848 of 1014, against develop's 846, and no
position is lost.
