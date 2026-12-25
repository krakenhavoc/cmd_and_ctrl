# Beastmaster Ascension's anthem in the bot's own swing (#6724, S75)

Beastmaster Ascension puts a quest counter on itself for each creature
its controller attacks with, and with seven or more its controller's
creatures get +5/+5. In `judged-1aa7416f-1626-s3` the Ascension had six
counters and the bot five untapped creatures against a seat on 7 with
three blockers: the attack makes every attacker at least 6/7 and kills,
but the bot read its 1/2 Spiders as they stood and cast Austere Command
on its own board. The trigger now declares
`{fires: creature_attacks, counter_anthem: {kind: quest, threshold: 7,
pump: {power: 5, toughness: 5}}}` (ADR 0241's amendment of 2026-12-21),
and with `Config.CounterAnthems` (on, `counter_anthem.go`)
`lethalCombatWith` adds the pump to the bot's attackers when the
source's counters are below the threshold and the creatures it declares
bring them to it. It is applied before the attack pumps, as its
controller would order the triggers so Goreclaw reads the bigger power.
A token put onto the battlefield attacking adds no counter but gets the
pump; an Ascension already at seven adds nothing, since the view's power
shows it; and, as with the attack pumps, it counts only while the attack
is still to come. With the kill seen, `SweepAfterKill` holds the wrath
and the bot plays its land. `BaselineConfig()` turns it off;
`heuristic-nocounteranthems` seats today's heuristic without it.
