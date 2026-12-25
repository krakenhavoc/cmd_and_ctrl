# Standing grants, menace and poison in the kill search (#6724, S75)

Three gaps in the kill search, each its own switch, on in `DefaultConfig`
and off in `BaselineConfig()`:

- `Config.KillCountsStandingGrants` (`standing_grants.go`). A team pump was
  read only from a declared purpose (Overrun). Now a permanent whose static
  row gives the bot's creatures or creature tokens a pump or keywords is a
  piece too: Echoing Assault's "Creature tokens you control have menace"
  (`judged-6f25a146-1963-s3`), Archetype of Imagination, which also takes
  flying from the opponents' blockers (`judged-1dffd6a4-1826-s2`). The card
  declares it as `Purpose.StandingGrant` (`standing_grant`); Garruk's
  Uprising and Marshal's Anthem do too. A static with a condition, a count
  or another subset of creatures declares nothing.
- `Config.MenaceNeedsTwo` (`menace_two.go`). One blocker was counted as
  stopping a menace attacker whenever two could block it. Each now takes two
  (CR 702.111b), as a bound that never counts more damage than connects, and
  only with `MenaceBlocks` on. It
  also fixes `judged-7cf76a49-2062-s3`, an attack.
- `Config.KillLineTracks` (`kill_line_tracks.go`). A line that makes ten
  poison or lethal commander damage is a kill, as `KillTracksNow` has it for
  the attack: Overrun on an infect Phyrexian Hydra
  (`judged-3d14927d-942-s1`).

Resculpt, Angelic Ascension, Ravenform, Secure the Scene and Gallows at
Willow Hill now declare the creature token they give the target's
controller, so none of them counts as clearing a blocker. The measurement is
in [the measurement](../bot-measurements/6724-standing-grants-menace-poison-and-sturdy-races.md).

**Haste from an Equipment (#7736).** With `Config.KillEquipsHaste` (on,
`lethal_equip_haste.go`) a haste Equipment is a piece of the kill: cast
from hand it costs its cast and one equip (the card's `equip_cost`,
projected from its equip ability) and hastes the biggest creature the line
casts or the bot already has that cannot attack yet; an equip on offer onto
such a creature is a piece too. A creature the line casts joins at the size
its entry counters make it: the board's `creature_entry_counters`, then each
`creature_enters` row's `entering_counters`, each placement made bigger by
the board's new `extra_plus_one_counters` (Kami of Whispered Hopes' 1).
Doublers are left out. In judged-bbcc57bb-1742-s3 the bot now casts Kami,
then Swiftfoot Boots, and equips the 5/5 beside Grumgully for exactly 9.
`BaselineConfig()` turns it off.
