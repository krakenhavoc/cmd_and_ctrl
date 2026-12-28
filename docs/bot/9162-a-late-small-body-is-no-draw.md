# A late small body is no draw (#9162, S75)

A surveil prices each card as the bot's next draw, and an unknown card is worth 1.00
(`ScryKeep`). A 1/1 was worth 1.45 however late it was. So on turn 13, with thirteen
sources, a Surveil 3 kept Elvish Mystic on top.

**The rule.** With `Config.LateSmallBodies` (`late_small_body.go`), a surveil prices a
small plain creature as a late land (0.30) when both of these are true:

- the bot's sources reach the lands it wants;
- no card in its hand is within two mana of being castable.

These are the conditions a plain rock already had (#7331). While the bot still wants
mana, a mana creature keeps its price.

**What counts as a small plain creature.** Power and toughness of 2 or less, and nothing
else but mana abilities. Any other ability, a keyword, or another way to pay for it rules
it out. Of the 7,241 catalog creatures with a power and toughness of 2 or less, 215 count.
18 of those do something the view doesn't show, such as a choice as they enter or a draft
ability.

**Only a surveil reads it.** A surveil's cards say what their abilities do. A scry's, a
clash's and an explored card's do not, and there Solemn Simulacrum looks like a plain 2/2.

`BaselineConfig()` turns it off. `heuristic-without:LateSmallBodies` seats today's
heuristic without it.
