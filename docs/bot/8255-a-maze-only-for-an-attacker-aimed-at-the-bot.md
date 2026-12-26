# A Maze only for an attacker aimed at the bot (#8255, S75)

`Config.MazeAimsAtMe` (`maze_pick.go`, in `config_saves.go`; off in
`BaselineConfig` and as `heuristic-without:MazeAimsAtMe`).

**What was wrong.** Maze of Ith's row says "Untap target attacking creature.
Prevent all combat damage that would be dealt to and dealt by that creature this
turn." It declares `Answers: prevent`, and its pick was priced as harm, by the
attacker's threat, whoever that attacker was attacking. In bot124's games, 4 of
16 Mazes protected a rival seat:

- Creeping Bloodsucker at a seat on 11 life (seed 12400001, round 8)
- Benthic Anomaly at a seat on 16 (seed 12400302, round 8)

**What it does now.** The row (`UntapAttackerToAndByRow`) also declares
`shields_attacker` (`game.Purpose.ShieldsAttacker`). The bot now declines an
opponent's attacker aimed at another player, or at another player's planeswalker
or battle, as an empty activation. Spent there, the Maze would stop that player's
damage and untap the attacker so it can block the bot. It would also stay tapped
for the rest of the round. An attacker aimed at the bot, its planeswalker or its
battle keeps the old price, and so does the bot's own attacker (Ebony Horse).
[#7448's shield reading](7448-a-prevention-shield-helps-what-it-picks.md) only
matches a shield that prevents damage *to* its target, so it never caught this row.

Measured in
[`../bot-measurements/8255-a-maze-only-for-an-attacker-aimed-at-the-bot.md`](../bot-measurements/8255-a-maze-only-for-an-attacker-aimed-at-the-bot.md).
