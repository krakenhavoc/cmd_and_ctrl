# A creature isn't dying while its ward trigger is to come (#9176, S75)

`Config.DoomWaitsForWard` (`heuristic/doom_ward.go`; the switch is in
`config_stack.go`; off = `heuristic-without:DoomWaitsForWard`). On in
`DefaultConfig`, off in `BaselineConfig`.

## The game

dsc-endless-punishment, seed 9200103. An opponent cast Pongify at the bot's
Valgavoth, Harrower of Souls (ward—pay 2 life). With the ward trigger still on the
stack above Pongify, the bot sacrificed Valgavoth to Ayara for a card as "dying
anyway".

## What it does

A spell or ability dooms nothing while a trigger that may counter it is above it on
the stack. The bot gets priority again after that trigger resolves, so whatever it
would make now it can still make then. If the ward was paid and the removal is still
there, the creature is doomed again. A removal that can't be countered is not waited
for.

The ward trigger has no target, so the view did not say what it was aimed at.
`StackItemView` has a new optional field, `counters_item`, from the engine's own
`CounteredItemForEffect` ([../protocol.md](../protocol.md)). It covers printed,
granted and face-down ward, and Kira's counter.

## Checks

`TestAWardedCreatureIsNotDyingUntilTheWardIsPaid` runs a real engine: Swords to
Plowshares at Winter, Cursed Rider, with Viscera Seer beside it.

| stack | switch off | switch on |
|---|---|---|
| ward trigger above Swords | sacrifices Winter | keeps Winter |
| ward paid, Swords alone | not checked | sacrifices Winter |

The reported game was also replayed from its seed with the switches on. The bot
passed with the ward trigger on the stack. The opponent then paid the 2 life, and
the bot sacrificed Valgavoth with Pongify still there. So in that game the wait cost
nothing and did not save Valgavoth.

## Suite and games

| run | result |
|---|---|
| `boteval strength --no-games`, this switch and #9177's off | 2769 / 2960 |
| the same, both on | 2769 / 2960, the same misses |
| head to head, both on against both off | 24 / 48, 50.0% (Wilson 95% 36.4–63.6); all 24 deals split; 0 stalls |

The suite can't exercise this switch: its stored views were captured before
`counters_item` existed. The games are the ones in
[9177-a-food-eaten-against-lethal-combat.md](9177-a-food-eaten-against-lethal-combat.md),
which measured both switches together. They show no regression and can't show a gain
this rare.
