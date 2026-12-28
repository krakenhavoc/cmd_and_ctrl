# Held removal let go before combat for too little (#7631, S75)

Four instants went at sorcery speed for +0.47 to +1.20 with
`Config.HoldInstantRemoval` (#6596) on.
There were three causes, each with its own switch (on; off in
`BaselineConfig()`, and `heuristic-without:<Switch>` seats today's heuristic
without it):

- `Config.OpenedAttackMeetsReturn` (`opened_attack_return.go`). The attack a
  pick opens was read with the pick gone and nothing in its place, so Beast
  Within was let go at a 3/1 for an attack its 3/3 Beast then blocks. The gain
  is now what is left of it with the declared tokens or face-down 2/2s untapped
  on that side. A return that can't stop the attack (a land, life, a ground
  token under fliers) changes nothing.
- `Config.WeakPickKeepsCard` (`held_pick.go`). No hold covers a noncreature
  pick, so any over the bar let the card go, and `KeepBestPick` then moved the
  cast to the pick that was held: Abrade at Commander's Sphere (+1.20) became
  Abrade at a 2/2 (+2.62). In the bot's own turn such a pick no longer lets the
  card go when it is worth no more than `holdRemovalShare` of the card's best
  held pick. A better one still does, and so does a best pick worth
  `KeepAnswerThreat`: a real threat is removed now, as before.
- `Config.UpToRemovalNeedsPick` (`up_to_removal.go`). Unexplained Absence's
  targets are all "up to one", and a cast that names none kept the mana-value
  price of what the spell does. A spell that only removes what it targets is now
  worth less than the card when it targets nothing.

A held card is still cast in the end step before the bot's turn, or at an
attacker. [Measurement](../bot-measurements/7631-instants-spent-for-nothing.md).

`Config.OwnPickKeepsHold` (#9467, `own_pick_hold.go`) closes a fifth way out.
Unexplained Absence may also name one of the bot's own permanents, and no hold
covers a cast that does, so "Swiftfoot Boots and Esix" went into the turn plan
while "Esix" alone was held. The hold rules now read a cast without the picks of
the bot's own that it removes and could have left out. A permanent the stack
already takes still lets the cast go, since the face-down 2/2 must come first.
Such a pick also no longer hides that the rest is one removal at one token
(`TokenRemovalShare`), and the return for the bot's own creature is counted
when the cast also takes something else. As with a token, a 2/2 replaces no mana
rock, Equipment or commander.
[Measurement](../bot-measurements/9467-its-own-permanent-frees-no-held-exile.md).
