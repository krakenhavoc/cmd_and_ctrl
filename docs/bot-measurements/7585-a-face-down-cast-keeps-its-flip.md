# A face-down cast keeps the turned-face-up trigger (#7585, S75)

`Config.FaceDownKeepsFlip` (`face_down_flip.go`; off =
`heuristic-without:FaceDownKeepsFlip`). In judged50 (seed 7720304, round 3,
dsc-jump-scare) the bot cast Ainok Survivalist face up for {1}{G} with three
lands open. The face-up and the megamorph cast both priced at +1.55, and the
cheaper is listed first. A creature already face up never triggers its own
"when this is turned face up" (CR 708.8), and Mind Stone, Wizard Class and
Tenuous Truce were there to destroy.

The server now sends `turned_up_targets` on a morph, megamorph or disguise
offer: what the card's own trigger could target now. A face-down cast whose
list names only opponents' permanents is worth 0.3 more. A list that names
one of the bot's own permanents earns nothing, since the wire doesn't say
whether the trigger harms its target.

The window is in the suite as `judged-3ded498a-440-s2`, copied from
`feat/bot-r11-judged50-1`. Its view was captured before the field existed,
so the field was added to the frozen view: the three artifacts and
enchantments opponents control. `TestFaceDownFlip7585Position` and
`TestFaceDownCastKeepsTheFlipTrigger` fail with the switch off.

Measured on develop `639a9ca08` (roll-up 57) with this change and #7587's,
lockstep, rotation, turn budget 60, Wilson 95% intervals.

| run | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:FaceDownKeepsFlip`: dsc-jump-scare, mkc-deadly-disguise, mkc-blame-game, blc-family-matters | 758500–758505 | 12 | 7 / 5 |
| the same: dsc-jump-scare, mkc-deadly-disguise, m3c-tricky-terrain, mkc-revenant-recon | 758500–758505 | 12 | 5 / 7 |
| **both tables** | | 24 | **12 / 12, 50.0% (31.4–68.6); pairs 1 / 1 / 10 split** |

Strength suite: 2163 of 2637 with both changes and their two positions, no
new miss. No games against the pin were played. 24 games can't show a small
effect either way. The change is kept because it fixes the judged window with
no regression in the suite.
