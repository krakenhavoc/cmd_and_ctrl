# A creature card its own Liliana can reanimate stays in the graveyard (#7625, S75)

`Config.KeepBoardReanimationTarget` (`board_reanimator.go`; off =
`heuristic-without:KeepBoardReanimationTarget`). With one experience counter
Meren of Clan Nel Toth returns a card to hand. The bot took Ghalta, Stampede
Tyrant, which it could not cast soon, although Liliana, Death's Majesty at six
loyalty could put it onto the battlefield next turn.

A return to hand was already charged for the reanimation spell in hand that
loses its target (`KeepReanimationTarget`). The switch charges it for an ability
of the bot's own permanents too, when mana, a tap or loyalty pays for it next
turn. The charge is 0.6 of the loss, because the opponents get a turn to remove
the permanent or the card. An ability that needs a sacrifice or counters, or that
returns the creature for one turn, is not counted.

Liliana's −3 and 24 more activated or loyalty abilities now declare that they
reanimate. The declaration is not behind the switch, so both sides of these games
had it.

Measured on develop `1440797d87` with this change, lockstep, rotation, turn
budget 60, seeds 1000–1011, Wilson 95% intervals.

| head to head against `heuristic-without:KeepBoardReanimationTarget` | games | result |
|---|---:|---|
| selesnya-tokens, azorius-counters, golgari-reanimator, mardu-vampires | 24 | 12 / 12 |
| golgari-reanimator in all four seats | 24 | 12 / 12 |
| **all** | 48 | **24 / 24, 50.0% (36.4–63.6)** |

The games say nothing about strength. golgari-reanimator is the one arena deck
with both Meren and Liliana. A logging build played the same 48 games and
charged a return twice, both times for Myr Battlesphere on turn 10. Both seatings
of every deal had the same winning seat on the same turn. The effect of the new
declarations on their own was not measured.

Strength suite: 2644 of 2856 before, 2645 after, with no new miss. The position
gained is `judged-401bbda2-1038-s2`. Its frozen view predates the declaration, so
the −3 was given what the catalog declares today.

The change is kept because it extends a rule the bot already has, and the case
it adds is the one the judge named. It rests on that one position.

**Not built.** `judged-b299375a-1676-s1` (Conduit of Worlds) stays a miss. The bot
no longer activates Conduit there: it casts Mortivore, then Elvish Mystic. The
judge's line, Thrill of Possibility discarding Mortivore, needs Disa the
Restless's first trigger declared. A price for "you can't cast additional spells
this turn" would serve one activated ability, Conduit's own, which is offered in
one of the suite's 2856 positions.
