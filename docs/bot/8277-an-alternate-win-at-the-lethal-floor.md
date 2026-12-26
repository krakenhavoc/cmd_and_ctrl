# An alternate win at the lethal floor (#8277, S75)

`Config.PriceAltWins`, with `AltWinNearShare` (0.1) and `AltWinMetFloor` (1.5)
(`alt_win.go`, in `config_lethal.go`; off in `BaselineConfig` and as
`heuristic-without:PriceAltWins`). The owner decided on 2026-12-25 that a win
that holds now, or is one step away, is priced at the lethal-threat level.

**What was wrong.** The heuristic could not see an alternate win (CR 104.2b).
Nothing in the view said a card wins the game, so removal, counters and the
table threat model priced Felidar Sovereign by its body. In bot129's probe (four
seats at 40, 4 cards in hand each) an opponent's Felidar Sovereign at 44 life,
which wins at that seat's next upkeep, was priced 7.12 as a removal target, and
removal went at a Shivan Dragon (10.39).

**The declaration.** A card that wins when a condition holds declares what the
condition counts: `game.Purpose.WinsGame`, a `game.WinCondition`, carried in the
view as `PurposeView.wins_game` (`WinConditionView`). It is an additive field,
refused off the card, on an unknown kind, or without the number, counter, type
or colour its kind reads. The card's own trigger or replacement still does the
win, and the engine never reads the declaration. `Priced` ignores it. The kinds
are on-disk names:

| kind | counts | declared by |
|---|---|---|
| `life_at_least` | its controller's life | Felidar Sovereign 40, Test of Endurance 50 |
| `self_counters_at_least` | counters of one kind on the card | Simic Ascendancy (growth 20), Helix Pinnacle (tower 100), Darksteel Reactor (charge 20), Azor's Elocutors (filibuster 5), Chance Encounter (luck 10) |
| `graveyard_creatures_at_least` | creature cards in its controller's graveyard | Mortal Combat 20 |
| `controls_at_least` | permanents of a type or subtype | Hellkite Tyrant (Artifact 20), Epic Struggle (Creature 20), Revel in Riches (Treasure 10) |
| `controls_named_at_least` | permanents with the card's name | Biovisionary 4 |
| `hand_exactly` | cards in its controller's hand | Triskaidekaphile 13 |
| `power_at_least` | the greatest power among its controller's creatures | Mayael's Aria 20 |
| `devotion_covers_library` | devotion, the card's own pips counted, against the library | Thassa's Oracle (U) |
| `draw_from_empty_library` | the library's size | Laboratory Maniac, Jace, Wielder of Mysteries |
| `second_cast` | the casts of the card its controller has made | Approach of the Second Sun |

**What the bot does now.** It grades each opposing card's win from the view:

- **met:** the condition holds now. Removal at the permanent, or a counter at
  the spell as it enters, is worth at least `AltWinMetFloor` × `LethalClockFloor`
  (15): it beats every seat, not only the bot.
- **one step away:** within `AltWinNearShare` of the threshold, at least 1
  (Felidar Sovereign at 36 or more, Simic Ascendancy at 18, a library of one under
  Laboratory Maniac, Thassa's Oracle one card short). Worth at least
  `LethalClockFloor` (10), as a commander one hit from killing the bot is.
- **far:** no floor, and the card keeps the price it had.

A spell on the stack is counted as if it had entered: its own type, name, power
and pips count, and it has no counters. Thassa's Oracle and a second Approach win
as they resolve, so on the battlefield they read far. Approach's casts are read
from the game log as the bot sees them and remembered for the game, because the
log holds only the last 200 events; whether the second was cast from hand is not
read.

In the probe the Sovereign at 44 is now the removal's pick (13.80 against the
Dragon's 9.19, the move's own cost included). At 37 it rises from 5.44 to 8.80,
still below the Dragon: the near floor is the lethal floor, and a big flier is
priced about there too. At 30 it is unchanged. Counterspell at Thassa's Oracle
with devotion 4 and a library of 3 is worth 15.00 (3.53 off) and is cast.

**Not covered.** The table threat model's leader does not read the win yet, nor
does the bot protect or race toward its own alternate win. Platinum Angel-style
"can't win" effects are not read against the floor. Other cards whose text wins
the game (Coalition Victory, Barren Glory, Maze's End and others) declare
nothing yet and are priced as before.

Measured in
[`../bot-measurements/8277-an-alternate-win-at-the-lethal-floor.md`](../bot-measurements/8277-an-alternate-win-at-the-lethal-floor.md).
