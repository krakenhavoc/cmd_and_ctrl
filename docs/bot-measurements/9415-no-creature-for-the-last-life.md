# No creature that takes the bot's last life (#9415, S75)

2026-12-28 UTC, develop plus PR #9393 (`7eb4a4be8c`) and the branch. Switch:
`Config.RefuseFatalEntries` (`heuristic/entry_punisher.go`, in `config_life.go`;
off = `heuristic-without:RefuseFatalEntries`). On in `DefaultConfig`, off in
`BaselineConfig`.

## What changed

Blood Seeker, Suture Priest, Gideon the Oathless, Rampaging Ferocidon and
Poisonbelly Ogre now declare `fires: opponent_creature_enters` and
`enterer_loses_life: 1` ([ADR 0241](../decisions/0241-how-often-a-trigger-fires.md)).
The bot refuses a creature spell, a creature land, or a cast or activation that
makes a declared number of creature tokens, when the triggers it sets off take all
its life. "You may" is read as "will". A loss it survives is not charged.

It still makes the move when its own cast triggers kill the punisher's controller
first, when a noncreature spell removes the punisher or gains the life first, when
the creature stops the loss itself (Platinum Angel), and under a Torpor Orb.

Not covered: Trespasser's Curse, which watches one enchanted player; tokens counted
off the board; and creatures put onto the battlefield by a prompt, a reanimation or
a trigger already on the stack.

## The issue's window

Seed 9400001, turn 10: 1 life under Blood Seeker. The window is
`heuristic/testdata/9415-gonti-into-blood-seeker.json.gz`, with the Seeker's new
declaration added to its row.

| | the bot plays |
|---|---|
| switch off | Gonti, Canny Acquisitor (+7.32), and dies |
| switch on | The Mending of Dominaria (+5.50) |

In the whole game replayed with this and #9414's switches on, the two games of
`--seed 9400000` have no creature cast at 2 life or less under an opponent's Seeker.
Turn 9 already plays out differently there, so the window itself does not come up.

## Suite and games

The strength suite is 2773 of 2964 on the base, with this and #9414's switches on,
and with them off, with the same misses. Its frozen views predate the declaration,
so it can't exercise the rule.

The games are shared with #9414: see
[9414-a-ward-answered-as-the-cast-was-priced.md](9414-a-ward-answered-as-the-cast-was-priced.md#games).
They show no difference.
