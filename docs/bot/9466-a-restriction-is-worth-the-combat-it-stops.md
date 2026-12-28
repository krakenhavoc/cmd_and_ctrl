# "Can't attack or block" is worth the combat it stops (#9466, S75)

Endbringer's "{C}, {T}: Target creature can't attack or block this turn" was priced as
removal of its pick, so the bot tapped its 5/5 each turn at creatures of players it
didn't attack. With `Config.RestrictRowStopsCombat` (`restrict_rows.go`) an activated row
that only declares this restriction is worth what a tap of the creature would stop:

- **On the bot's own turn**, the attack that opens with that creature unable to block,
  over the best attack it has without that. Endbringer itself, tapped by the cost, is not
  in that attack, and a blocker already named by the bot's row on the stack doesn't block.
- **On another player's turn**, before attackers, a quarter of the creature, if that
  player's side controls it and it can attack. Whom it would attack isn't known yet.
- **Otherwise** nothing, and the row is priced below passing.

At a Two-Headed Giant table both players of the active team count as attacking. On the
bot's own turn only its own creatures do, not its teammate's.

It doesn't see an attack that only two restrictions together would open until the first
is on the stack. Two spells with the same text (Off Balance, Change of Heart) keep the
old price. Netter en-Dal's "can't attack this turn" is read as "attack or block", because
the wire doesn't say which.

`heuristic-without:RestrictRowStopsCombat` turns it off; `BaselineConfig` leaves it off.
[Measurement](../bot-measurements/9466-a-restriction-is-worth-the-combat-it-stops.md).
