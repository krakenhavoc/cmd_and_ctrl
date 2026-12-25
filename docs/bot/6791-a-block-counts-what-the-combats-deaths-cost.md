# A block counts what the combat's deaths cost (#6791, S75)

`Config.BlockDeathTriggers` (`block_death_triggers.go`) reads the opposing
`death_payoff` rows before a block calls a combat survivable. Each creature
that dies with the blocks as they stand takes the row's drain (Zulaport
Cutthroat), feeds its life gain into that seat's `fires: life_gain` drains
(Marauding Blight-Priest), and, when it dies in the first-strike step, puts
the row's counters on the attackers still to hit (Cordial Vampire). A
chump's own death is taken off the damage it saves, so the bot chumps a
regular attacker before a first striker that would grow the rest. The
survivable-set search reads the same loss. When finishing would kill, a
block that saves damage is still made. A row that `fires` on
`opponent_creature_dies` counts too (#7692), for the creatures its controller
doesn't control: Sangromancer's 3 life for each chump, which costs the bot
something only beside a `life_gain` drain of the same seat. No judged position
shows it, and no measured game was looked at for it; the unit tests in
`block_opposing_deaths_test.go` are the evidence. A drain of the dead
creature's own controller (Massacre Wurm, Archfiend of the Dross) has no
declared amount yet and is not counted. `BaselineConfig()` turns it off;
`heuristic-deathtriggerblind` seats today's heuristic without it.
