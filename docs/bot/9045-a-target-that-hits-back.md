# A target that hits back (#9045)

Giggling Skitterspike deals damage equal to its power to each opponent when
it attacks, blocks or becomes the target of a spell. Its row declared only
the attack. In judged111's seed 11110303, round 10, the bot on 8 life cast
Cryptic Command with a bounce at a 6/6 Skitterspike. The trigger took 6, and
the crack-back killed the bot.

A "becomes the target" row now declares `target_punish`: how much it takes,
from whom, whose becoming a target fires it, and whether an ability or its
own controller can. With `Config.PriceTargetPunishers` (`target_punish.go`,
one wrapper around `valueOf`) every cast, activation and trigger's pick is
charged that life at the bot's life price (`LifeCostValue`), once for each
target that fires a row. The trigger resolves before the spell or ability
does, so a move whose charge is all the bot's life is refused whatever it
would have done. The leftover-mana rule (`dearOwnCastLife`) and the lethal
search read the same number.

Eleven cards declare it: Ashenmoor Liege, Bonecrusher Giant, Forsaken Wastes,
Giggling Skitterspike, Leyline of Combustion, Livewire Lash, Retromancer,
Tectonic Giant, Tethered Skirge, The Howling Abomination and Thunderbreak
Regent. A trigger that takes something other than life declares nothing yet
(Venerated Rotpriest's poison, Lava Runner's land, Scalelord Reckoner's
destroyed permanent), nor does one that counters the spell (Reality Smasher,
Frost Titan). Ward keeps its own price and is not charged here.

`BaselineConfig()` turns it off; `heuristic-without:PriceTargetPunishers`
seats today's heuristic without it.
