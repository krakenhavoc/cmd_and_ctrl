# An overload card keeps its single-target mode on its own bar (#8438, S75)

`Config.KeepOverloadAnswers` (`keep_overload.go`), read in
`keep_answers.go`'s `keepsAnswer`. Off:
`heuristic-without:KeepOverloadAnswers`.

**What was wrong.** `keepsAnswer` (#6626, sorceries since #8227) keeps a
removal card while its pick is priced below `KeepAnswerThreat` divided among
the answers in hand: two answers keep each other cheap, because either one
takes the next threat. A card whose overload declares a sweep is not one of
two interchangeable answers, because nothing else in hand does what its
overload does. In bot165's audit, a Path to Exile, an Infernal Grasp and an
Utter End beside Cyclonic Rift cut the Rift's bar to 1.0. The Rift then went
at an opponent's Sol Ring on turn 2 (seed 165101, atraxa-superfriends).
Pongify beside Vandalblast let the Vandalblast take a Palladium Myr on turn 2
(165101, izzet-spellslinger).

**What it does now.** A cast that leaves unpaid an alternative cost whose
purpose declares a sweep (`forgoesSweep`: the single-target mode of Cyclonic
Rift, Vandalblast or Damn) counts as the only answer in hand, so its pick has
to be worth the whole `KeepAnswerThreat`. In the Vandalblast window the bot
casts Firebrand Archer instead.

**Unchanged.** The overload cast itself, a damage pick, a pick that opens
this turn's attack, an opponent's item on the stack, and a table where no
opponent holds a card. A pick worth the full bar is still taken. Damn at
Knight of the White Orchid (+4.86, seed 165002) is still cast.
