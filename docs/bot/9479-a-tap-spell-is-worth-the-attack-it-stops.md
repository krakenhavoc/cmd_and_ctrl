# A tap spell is worth the attack or the block it stops (#9479, S75)

Pressure Point ("Tap target creature. Draw a card.") was priced as removal of its pick:
+8.70 at a 5/5, at any life total, and still +7.39 when the 5/5 was already tapped.

**That is still how the bot prices it.** The better price below ships off, because it lost
games in the arena, 37 won of 96, at a table of decks full of these spells: see the
[measurement](../bot-measurements/9479-a-tap-spell-is-worth-the-attack-it-stops.md).

With `Config.PriceTapSpells` (`tap_spells.go`) on, a spell whose target entries only tap is worth
what the tap stops:

- **On the bot's own turn**, before blocks, the attack that opens without that blocker,
  over the best attack open at another seat. A teammate's creatures count when they have
  attacked, or when the teammate is a bot.
- **On another player's turn**, before attackers, a share of the creature, or what the
  attack at the bot costs less without it when that is more. So it is worth more on a low
  life total, up to three quarters of the creature's removal price.
- **Otherwise** nothing: a tapped creature, a defender, one just cast, one already
  attacking, a third player's turn, after combat, or a second tap of the same creature
  while the first is on the stack.

A tap of the teammate's creature costs what tapping the bot's own does. The rest of the
card (a draw, a scry, a Clue) is priced once, by its purpose.

22 cards with a spell that only taps creatures now declare the tap, and a coverage test
keeps the declarations and the printed text in step.

With the switch off that declaration is not read on a cast, so it changes no decision.

Not covered: a tap that is one mode of a modal spell, taps of lands and artifacts, spells
that also keep the creature tapped, and reflexive taps. Those keep their old price.

`heuristic-with:PriceTapSpells` plays it in the arena; `DefaultConfig` and `BaselineConfig`
leave it off.
