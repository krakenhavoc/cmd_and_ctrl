# Kills that need another card's trigger (#6610, S75)

Three kills the bot missed because the damage came from a trigger. Each
switch is on in `DefaultConfig()` and off in `BaselineConfig()`; the
measurement is in
[the measurement](../bot-measurements/6610-kills-through-another-cards-trigger.md).

- `Config.ForcedDrawKills` (`forced_draw_kill.go`): a cast that makes an
  opponent draw counts, in the kill search, what the draw punishers on the
  battlefield take from it (Blood Pact at a Spiteful Visions player). It
  counts no draw past the seat's library or draw limit, and does not see a
  draw the opponent replaces. `Config.SpellKillFirst` ranks a line whose
  cards kill without the attack above one that needs it.
- `Config.ReflectedDamageKills` (`reflected_damage.go`): with Wrathful
  Raptors or Wrathful Red Dragon out, the swing's damage is at least its
  Dinosaurs' or Dragons' power less the most each blocker can save, its
  toughness less the power it hands back. It is not counted against a
  blocker with first strike or a player with hexproof, shroud or
  protection. The triggers then aim at the attacked seat they can finish.
- `Config.PunisherKillsSeat` (`attack_punisher_seat.go`): a seat that an
  opponent's attack-count trigger kills (Aurelia, the Law Above's 3 at the
  fifth attacker) is sent no attacker when the attack reaches the count
  without it. Never when the damage would kill the bot too.
