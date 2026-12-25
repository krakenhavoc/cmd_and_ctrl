# A Class's level is worth what it adds (#7080, S75)

`Config.PriceClassLevels` (`class_level.go`). A Class's "{cost}: Level N"
row declares nothing of its own, and the abilities level N turns on are
not rows of the permanent until it is reached, so the level-up kept the
flat `ActivateBase` whatever it bought. The view now stamps the declared
purposes of the triggers gated at level N on the row (`level_adds`).
The level-up is priced as an engine's cast is (`firingRowYield`): what
one firing does, its creature tokens at their declared body, times the
firings expected over `engineTurns`, a `once_per_turn` row's capped at
one a turn. It never drops below `ActivateBase`. Gourmand's Talent's
level 2 declares its Raccoon; the other Classes keep the flat price
until their gated triggers declare a purpose. `BaselineConfig()` turns
it off; `heuristic-flatclasslevels` seats today's heuristic without it.

`Config.PriceClassLevelEffects` (the second slice) adds what that yield
leaves out. A "When this Class becomes level N" trigger fires once, as
the level-up resolves (`fires: becomes_level`), and is worth that one
firing, a search counted as a card: Wizard Class's level 2 (two draws),
Warlock Class's level 2, Artificer Class's level 2 and Cool but Rude's
level 3 declare it. A repeating row's `team_counters` (Gourmand's
Talent's level 3, a +1/+1 counter on each creature on each turn's first
life gain) are priced as `teamCountersPutValue` prices them, once per
expected firing. `Config.ClassLevelsNotSinks`: a level-up whose
`level_adds` declare what it buys is not a repeatable mana sink, since
each level is gained once, so `SinkManaLast` no longer holds it behind
every cast (as `OneShotCountersNotSinks` does for monstrosity). In game
120200 Wizard Class's level 2, priced 2.40 for its draws, waited behind
a 1.90 Ghirapur Orrery and a 0.50 Station activation. Both switches are
off in `heuristic-noclasseffects`.

`Config.PriceClassLevelCasts` (the third slice, `class_level_casts.go`).
A level whose trigger fires on each spell the bot casts (`fires:
you_cast`, narrowed by `cast_spells`, ADR 0241's amendment) is worth one
firing for each spell of that kind in the bot's hand, at most two a turn
over `engineTurns`. A firing is its tokens (at their declared body), its
damage, its `team_counters` and its `impulse` (half a card each, lost
unless played that turn). Stormchaser's Talent 3, Sorcerer Class 3,
Leader's Talent 3 and Bard Class 3 declare it. Off in
`heuristic-noclasscasts`.

`Config.PriceClassLevelBoard` (the fourth slice, `class_level_board.go`)
prices the levels whose worth is counted from the bot's board, hand and
graveyard. Each frequency is the low end, and a level that adds nothing now
keeps the flat price and waits as a sink.

| level | counted as |
|---|---|
| Alchemist's Talent 3 | the spells its Treasures will pay for over `engineTurns`, each at its mana value to each opponent. The auto-tapper cracks a Treasure only for mana the repeatable sources cannot make, so only spells past those count, with the Treasures left after the level is paid for |
| Alchemist's Talent 2 | one more Treasure for each Treasure |
| Wizard Class 3 | a counter for each draw step's card; no draw spell counted |
| Ranger Class 2 | a counter on half its turns, with a creature to attack with |
| Cleric Class 2 | a counter for each life gain the bot expects |
| Cool but Rude 2 | one discard on half its turns: its own level 1 rummages on an attack |
| Party Dude 2 | a card for each artifact token opponents can sacrifice, at most one a turn |
| Paladin Class 2, Caretaker's Talent 3, Ninja Teen 2 | what the anthem adds to the creatures it reaches now (`level_anthems`); Ninja Teen's menace is not counted |
| Druid Class 2 | an extra land play, as a cast that adds one is |
| Cleric Class 3, Builder's Talent 3, Stormchaser's Talent 2, Does Machines 2 | the best cards of that kind in the graveyard now |
| Caretaker's Talent 2 | the best token the bot controls |

The other levels keep the flat price;
`TestEveryClassLevelSaysWhatItAddsOrWhyNot` lists each with its reason. Off
in `heuristic-without:PriceClassLevelBoard`.
