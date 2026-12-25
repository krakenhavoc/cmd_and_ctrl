# What kills the bot as the stack resolves (#6767, S75)

At 1 life, with its own Bojuka Bog trigger on the stack at a graveyard that
held a Bloodghast, the bot cast Utter End at a Sol Ring, and Syr Konrad's
"a creature card leaves your graveyard" was about to kill it. With
`Config.AnswerGraveyardKill` (`stack_graveyard_kill.go`) an opposing
permanent whose declared `graveyard_leave_payoff` reaches the bot's life when
a row on the stack (`exiles_target_graveyard`) empties its controller's
graveyard is priced as a lethal token maker is, and no hold sets aside an
answer to it. A graveyard exiled by a spell, one card picked out of a
graveyard, and deaths on the stack are not read. A kill of a payoff that
fires on "another creature" is no longer charged that payoff's own drain
(`DrainOthersOnly`, #6918), which refused Mortify at Konrad at 1 life.
With `Config.ExilesSetOffNoDeaths` (`kill_drains.go`) nor is a spell declared
`removes_by_exile`: an exiled creature does not die. That refusal is what
misplayed the frozen position; the first switch matters when a bigger
creature elsewhere outbids Konrad, or a hold would wait. A modal spell's exile
bullet and an ability's exile are still charged. `BaselineConfig()` turns
both off.
