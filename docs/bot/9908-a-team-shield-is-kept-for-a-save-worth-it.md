# A team shield is kept for a save worth it (#9908, S75)

A spell that shields the bot's whole side (Heroic Intervention, Teferi's Protection,
Flawless Maneuver, Dawn's Truce) was cast whenever its save cleared the card
(`shieldCastValue`, #6596). A counterspell has a reserve (`keepsCounter`) and so does an
instant answer (`keepsAnswer`); a shield had none. In seed 288205, turn 14, group-hug cast
Heroic Intervention to save Spider tokens worth about 3.8, while the last opponent held
five cards.

With `Config.KeepShields` (`shield_keep.go`) a shield whose save is below
`KeepShieldThreat` (4.0, the counter's bar) × `threatsToCome` is priced as a shield that
saves nothing while an opponent holds a card, so it stays in hand. It is never kept when
it saves the bot's commander, against a sweep on the stack (the card it is kept for), nor
for a lethal save. Heroic Intervention for Titania
(about 5.0) or Avenger of Zendikar (about 7.5) is still cast.

`heuristic-without:KeepShields` turns it off; `BaselineConfig` leaves it off.
[Measurement](../bot-measurements/9908-a-team-shield-is-kept-for-a-save-worth-it.md).
