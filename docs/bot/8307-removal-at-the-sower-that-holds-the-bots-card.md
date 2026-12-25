# Removal at the Sower that holds the bot's card (#8307, S75)

Sower of Temptation reads "When this creature enters, gain control of target
creature for as long as this creature remains on the battlefield." Removing the
Sower gives the creature back. The heuristic didn't see that. It priced the
Sower as a 2/2 flier, and its own stolen creature as any opposing creature. So
in bot134's theft games it aimed removal at its own card while the Sower was a
legal pick:

- seed 13400103, turn 5, seat 0: Swords to Plowshares at its own commander,
  Kamber, the Plunderer;
- seed 13400203, turn 5, seat 0: Abrade's 3 damage at its own Welcoming Vampire;
- seed 13400203, turn 5, seat 1: Oko's +1 made its own commander, Atraxa, an Elk
  for good, with Generous Gift in hand for the Sower.

With `Config.PriceHeldSteals` (`held_steals.go`; off is
`heuristic-without:PriceHeldSteals`; `BaselineConfig` leaves it off):

- **A holder** is an opposing permanent with a row whose label gains control "for
  as long as" (Sower's spent enters row, "Gain control of target creature for as
  long as this remains"; Kellogg, Dangerous Mind's activation), or a steal Aura
  (`Purpose.Steals`) attached to a card the bot owns.
- **What it holds** is the Aura's host, or the bot's most valuable card of the
  row's type that the holder's controller controls. The view doesn't say which
  steal took which card. A steal that lasts for good (Thieving Skydiver's,
  Keiga's) is read as the holder's when both are in play.
- **Removal at a holder** (`cardTargetValue`, and a damage kill in
  `damageCardValue`) adds what comes back: the card's removal from that opponent,
  plus its board value on the bot's side.
- **Removal at the held card itself** is charged that board value. The bot would
  get the card back by removing the holder, and loses it by removing the card.
- **A move that changes its pick but leaves it on the battlefield**, read off the
  label ("loses all abilities", "becomes a": Oko's +1), adds nothing at a holder.
  The steal is the effect of a resolved trigger, and it lasts while the holder
  stays.

In the Oko window, Generous Gift is an instant the bot holds for an opponent's
turn (`HoldInstantRemoval`). So Oko's +1 is still used that turn, now not at
Atraxa, and the Gift's best pick is the Sower. The measurement is in
[../bot-measurements/8307-removal-at-the-sower-that-holds-the-bots-card.md](../bot-measurements/8307-removal-at-the-sower-that-holds-the-bots-card.md).
