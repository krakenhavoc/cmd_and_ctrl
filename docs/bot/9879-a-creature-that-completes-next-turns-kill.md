# A creature that completes next turn's kill (#9879, S75)

A creature's cast was priced as a body. Ogre 3/3, Orc 3/3 and Hawk 2/2
(flying) faced a seat on 4 behind three 1/1 ground creatures. The bot cast a
5/5 (+5.33), or Teferi (+4.60), over a 2/2 flier. On the next turn the 1/1s
block the ground creatures whatever joins them, so only the fliers connect.
Hawk alone deals 2. Hawk and the new flier deal 4, which kills the seat.

With `Config.CastSetsUpKill` (`set_up_kill_cast.go`), a creature cast in the
bot's own main phase is worth `SetUpKillBonus` (6) more when it turns the
bot's next swing at a live opponent from short to lethal. The swing is the
one the attack's next-turn kill already reads (`nextSwing` and `killTracks`
in `attack_next_kill.go`): every creature untapped and no longer summoning
sick, the team pump the bot can pay for, and the seat's best blocks, on the
life, poison and commander-damage tracks. A board that already kills that
seat gets nothing more, and so does a body that kills nobody more. Only the
battlefield is read, which every seat sees.

It is part of the #8362 look-ahead series (look20). `BaselineConfig()` turns
it off, and `heuristic-without:CastSetsUpKill` seats today's heuristic
without it.
