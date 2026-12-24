# What five held spells do (#7974)

Five judged positions that [#7616](7616-casts-a-hold-put-off-for-nothing.md)
left missed because a card's effect was not declared or priced. Four are
fixed. Their frozen views predate the declarations, so the suite still counts
them as misses, and `TestDeclaredCastsAreMade` (`suite/issue7974_test.go`)
replays each with the declaration stamped on.

| position | declared | switch | with the declaration |
|---|---|---|---|
| `judged-4790f403-1731-s2` | Faerie Mastermind `fires` `opponent_second_draw`; Howling Mine and Rites of Flourishing `draw_step_draws` 1 | `FlashForSecondDraws` | Faerie Mastermind, in its own end step |
| `judged-9fd6b6f6-1521-s1` | Rishkar's Expertise `draws_counted` `greatest_power`, `free_cast_from_hand_max_mv` 5 | `FreeHandCastFirst` | the Expertise, which casts Stroke of Midnight free |
| `judged-eef18a84-1481-s2` | Swarmyard Massacre's sweep counts and spares Insects, Rats, Spiders and Squirrels, plus the two it makes | none (`CountSweeps` reads it) | the Massacre, -6.67 before and +11.60 now |
| `judged-ad052ef7-1252-s3` | Flawless Maneuver `free_with_commander` | `CommanderFreesHolds` | Adeline |
| `judged-fd60a5c5-983-s0` | nothing | none | still a miss, below |

Cards with the same clause got the same declaration: the other four
Expertises, the other four of the free-with-a-commander cycle, six more
draw-step permanents, four more second-draw
triggers, Season of Gathering's draw mode, and 22 sweeps that spare a creature
type and said only that they were partial.

## Not priced: a draw that finds the third land

In `judged-fd60a5c5-983-s0` the bot has two lands, none in hand and its drop
unused, and passes with Deadly Dispute (sacrificing Skullclamp) at -1.50. A
price was tried on the strength suite and dropped: in the bot's own main
phase, with a drop left and no land in hand, a draw spell gained the chance of
a land among its cards (`drawnLandShare`) times `LandValue`.

| applied with | decisions changed |
|---|---|
| two lands or fewer, at the full or half `LandValue`, spells only | this position alone |
| three lands or fewer, full `LandValue`, spells only | this one, and `judged-d4e01848-821-s1` from agree to disagree (it casts Thrill of Possibility, discarding Path to Exile, in place of a Skullclamp equip) |
| two lands or fewer, full `LandValue`, activated abilities too | this one, and `judged-cb24ff97-822-s3` and `judged-e9b379f8-913-s3` from agree to disagree (each cashes in Commander's Sphere) |

The narrow form is fitted to one position, and each wider one loses a position
or more. The order rules that read the same want (`DrawForLandFirst`,
`DrawFindsLandDrop`) stay as they are.

## What this can't show

No games were played for this change. The suite's frozen views hold none of
the new fields, so its unchanged count says only that nothing moved without
them, not what the declarations change in games.
