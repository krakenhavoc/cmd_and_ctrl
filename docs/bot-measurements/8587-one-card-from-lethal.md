# An opponent one card from a lethal swing (#8587, S75)

`Config.OneDrawFromLethal` (`one_draw_lethal.go`; off =
`heuristic-without:OneDrawFromLethal`) is a consumer of
[ADR 0247 §3](../decisions/0247-draw-aware-evaluation.md), #8474 piece 2: the
"lethal on board waiting for one card" half that look5's drain-loop work
(`feat/bot-r11-look5-1`) left. It is on in `DefaultConfig` and off in
`BaselineConfig`. The fields are in `config_lethal.go`, after
`LethalClockFloor`. It adds no seam, no wire field and no catalog change.

**What changes.** #6660's `CommanderSwingLethal` priced the creature that makes
a seat's next swing lethal only when it was a commander. Nothing priced a swing
that a burn spell, a pump or a hasty body would finish. Now, for an opposing
creature, its seat's next all-in swing at the bot is counted as
`commanderMakesSwingLethal` counts it (every creature that seat has, grown,
with its declared attack tokens, against the bot's blockers, `crackBackPower`),
with the creature and without it:

| the swing with it | without it | removal priced at least |
|---|---|---:|
| reaches the bot's life | does not | `LethalClockFloor` (10) |
| short by at most one card's reach | short by more | 10 × min(1, chance / 0.5) |
| anything else | | no floor |

The chance reads public information only:

| what the view shows | reach | chance | floor |
|---|---:|---:|---:|
| a burn spell, pump or hasty body seen in that hand (`KnownByYou`) | what its purpose declares | 0.85 | 10 |
| nothing seen, hand 5, library 60, a red or green commander (or none visible) | 3 | 1 − 0.94⁶ = 0.31 | 6.2 |
| the same under a commander with neither red nor green | 3 | 1 − 0.97⁶ = 0.17 | 3.3 |
| short by 4 or more, nothing seen | | 0 | 0 |

The base rates (6 and 3 cards in 99 that add 3 to a swing from hand) are rough
Commander figures in the style of ADR 0246's counter density.

**Fair play.** `TestOneDrawLethalReadsNoHiddenCard`
(`heuristic/one_draw_lethal_internal_test.go`): an opponent's unseen hand cards
carried with their purposes (two Lightning Bolts), and library cards carried in
the view, leave the chance and both removal prices unchanged at every gap from
1 to 6. `TestRemovalReadsNoUnseenBolt` (`one_draw_lethal_test.go`) holds that
an unseen Bolt does not move a removal pick.

**In a window.** `TestRemovalTakesTheCreatureOneCardFromKillingTheBot`: four
seats, the bot at 10 holds Murder; seat 1 has a 4/4 and a 3/3 (7, three short),
seat 2 a 6/6 (four short alone).

| seat 1's hand | switch | decision |
|---|---|---|
| Lightning Bolt seen | on | Cast Murder targeting Ravenous Beast (the 4/4) |
| Lightning Bolt seen | off | Cast Murder targeting Hill Giant |
| unseen | on and off | Cast Murder targeting Hill Giant |

Two existing unit tests were adjusted so they still pin what they were written
for, and the judged positions they come from choose as before with the switch
on and off: in `TestACommanderWhoseHitKillsByLifeIsNotCapped` the stand-in
Lyra is no longer a flier (a 5/5 flier at a bot on 2 with no flier to block is
a lethal swing of its own); `TestRemovalGoesBeforeGreavesGivesShroud`'s off side
also turns this switch off (at 7 life Atraxa's 4 in the air is one card short,
which prices her removal now as well).

**Head to head.** `boteval strength --current heuristic --baseline
heuristic-without:OneDrawFromLethal --no-suite`, on develop `7a5b0cf71` plus
this change, lockstep, rotation, turn budget 60, each deal in both seatings,
with the flattened `work/s82-cards` dump (35 `reversible_card` printings
flattened, art-series rows dropped).

| tables | seeds | games | switch on wins | share (95% CI) | Elo | pairs: same policy won both / split / with a draw | stalls |
|---|---|---:|---:|---|---|---|---:|
| curated (3 tables) | 1000–1047 | 288 | 144 | 50.0% (44.3–55.7) | +0 (−40 to +40) | 0 / 144 / 0 | 0 |
| precon (6 tables) | 1000–1015 | 192 | 96 | 50.0% (43.0–57.0) | +0 (−49 to +49) | 0 / 96 / 0 | 0 |

No deal's result moved. On the curated tables every deck won as often on both
sides and the mean turn of a win was 10.5 on both; on the precon tables it was
11.9 against 12.0, so the switch reached some games without changing who won.

**Against the pin.** `boteval strength --seeds 4` against `heuristic-pinned` at
`7f9090ce8b6f`: develop `7a5b0cf71` and this branch played the same 24 games,
14 of 24 (58.3%, 38.8–75.5%), Elo +58 (−79 to +196), pairs 6 (4/2) and 6
split, 0 stalls. The suite scored 2756 / 2952 on both, with 0 new misses.

**Kept** because it is neutral in games and fixes a price that was plainly
wrong: a creature that leaves a seat a seen Lightning Bolt from killing the bot
was priced as its body.

**What the games can't show.** The arena seats rarely let a seat's hand be
seen, so the known-card branch, the one that moves picks, seldom fires there.
