# A Labyrinth only for an attacker aimed at the bot (#8302, S75)

`Config.CombatRemovalAimsAtMe` (`combat_removal_pick.go`, in `config_attack.go`;
off in `BaselineConfig` and as `heuristic-without:CombatRemovalAimsAtMe`).

**What was wrong.** Labyrinth of Skophos's row says "{4}, {T}: Remove target
attacking or blocking creature from combat." It declares no purpose, so its pick
was priced as removal, by the attacker's threat, whoever that attacker was
attacking. In data96's games, 2 of the 3 Labyrinth activations took out an attacker
aimed at another seat:

- On seed 9696600, round 8, heuristic2 was on 14 life. It faced exactly 14 (Felix
  Five-Boots and Shadowmage Infiltrator, neither blockable) with Selfless Squire
  in hand. It spent all four mana removing Nighthawk Scavenger (+12.69), which was
  attacking a seat on 4, and died to the 14.
- On seed 9696502, round 12, it removed Fate Unraveler, attacking a seat on 8
  (+6.87).

**What it does now.** The row declares `removes_attacker`
(`game.Purpose.RemovesAttacker`, refused off an activated row; not a priced
amount, so `Priced` ignores it and the row keeps its price elsewhere). The bot
declines that row's pick of an opponent's attacker aimed at another player, or at
a permanent the bot doesn't control, as an empty activation. An attacker aimed at
the bot or its permanents, a blocker, and the bot's own creature keep the old
price. Replayed on seed 9696600, the bot now casts Selfless Squire in that window
and survives the round.
#8255 (`Config.MazeAimsAtMe`) is the same rule for Maze of Ith's row, which
declares `shields_attacker`.

Measured in
[`../bot-measurements/8302-a-labyrinth-only-for-an-attacker-aimed-at-the-bot.md`](../bot-measurements/8302-a-labyrinth-only-for-an-attacker-aimed-at-the-bot.md).
