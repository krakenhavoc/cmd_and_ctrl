# Pings toward a kill (#6610, S75)

Walking Ballista's "Remove a +1/+1 counter from this creature: It deals
1 damage to any target" was never used in 99 windows of 24 logged games:
aimed at a player, a ping is priced at the counter it spends, and the
kill search counted casts only. A ping row is an activated row of the
bot's own whose declared target entry deals damage (or life loss), that
costs no mana, life or energy, and is paid with counters from its own
source (once per counter) or a tap of an untapped source that may tap
(once). With `Config.PingKills` (on), `pinger.go`:

- pings an opponent whose life its pings reach, in any window it holds
  priority, with the reason `ping kill: …`; in its own combat after
  blockers are declared it adds what its unblocked attackers will deal,
  so a blocked Ballista pings before it dies;
- in the kill search, counts the pings for the one seat closest to dead,
  with the creatures that pay for them with counters kept out of the
  attack;
- in a drain line, counts a free sacrifice outlet that pings (Goblin
  Bombardment) for its damage once per creature sacrificed, and aims the
  outlet at the seat the drain kills first.

Mystic Confluence's bounce mode now declares that it answers a creature
(as Unsummon does), so returning the bot's own creature is priced as the
loss it is: returning its own Sun Titan three times was the mode proxy,
3.00, above drawing three (2.40), outside any kill line.

Outside a kill, each counter was still priced on its own: the damage at
the player against one counter's power and toughness. Close to death a
seat's life is dear, so a 7/7 Ballista fired all seven counters at a
seat on 8 and left it on 1, with no creature left (#7362). With
`Config.PingsKeepTheBody` (on, `ping_body.go`), a ping at a player paid
with the +1/+1 counters of the bot's own creature is held unless it is
the `ping kill` above or the creature is dying anyway (#6682's
`DoomedCounters`). A ping at a creature or a planeswalker keeps its
price. Off is the arena's `heuristic-pingsspendbody`.

`BaselineConfig()` turns the pings off; `heuristic-nopings` seats today's
heuristic without them. The measurement is in
[the measurement](../bot-measurements/6610-pings-toward-a-kill.md).
