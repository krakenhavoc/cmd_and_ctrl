# A hit that counts the graveyard goes before a cast that shrinks it (#7631, S75)

Black Widow, Daring Operative's hit makes each opponent lose life equal to the
creature cards in the bot's graveyard. With three there and nobody able to block
her, the bot cast Morbid Bloom on one first (`judged-83f374c6-1536-s0`). Her
trigger now declares what it counts (`lose_life_each_opponent_counted`,
[ADR 0241](../decisions/0241-how-often-a-trigger-fires.md)). With
`Config.GraveyardDrainFirst` (`graveyard_drain_first.go`) a cast in the first main
phase that targets a creature card in the bot's own graveyard waits for the second
one when the attack planner's dry run sends an attacker that counts those cards and
expects it to connect. A creature whose size is that count (Old Stickfingers,
`size_counts`) holds the cast the same way. The plan's next other cast, the land
drop or the attack takes its place. A cast that may help the attack, or that puts
the card onto the battlefield or casts it, is made as before. `BaselineConfig()`
turns it off; `heuristic-without:GraveyardDrainFirst` seats today's heuristic
without it. [Measurement](../bot-measurements/7631-instants-spent-for-nothing.md).
