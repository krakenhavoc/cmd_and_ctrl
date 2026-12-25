# Removal kept for a real threat (#6626, S75)

`Config.KeepAnswers` (`keep_answers.go`, on; off in `BaselineConfig`
and the arena's `heuristic-nokeepanswers`) prices a removal spell's
target against what holding the spell is worth. Three parts:

- **The only answer is kept.** An instant that removes an opposing
  permanent waits, as held removal does (`hold_removal.go`), when what
  it removes is priced below `KeepAnswerThreat` (4.0) divided by the
  instant answers in hand, this one included, while an opponent still
  holds a card. An instant answer is an instant whose statement
  declares `remove`, or whose target entry deals damage or exiles. A
  2/2 commander at 40 (3.1, it comes back for {2} more) and a Mind
  Stone (1.2) are below the bar; Sheoldred, the Apocalypse (9.8) and a
  Purphoros leading the table (4.2) are above it. With two instant
  answers the bar halves. The cast is not kept when it answers an
  opponent's spell or ability on the stack, when a pick is in combat
  against the bot, or when it opens this turn's attack.
- **A draw punisher dies in the upkeep.** WaitForMain holds an instant
  cast in the bot's upkeep for the main phase, because nothing the bot
  can see changes in between. A permanent with a row declared `fires:
  opponent_draw` (Sheoldred, the Apocalypse, Smothering Tithe) fires in
  the draw step, so removal at one is cast in the upkeep. Sheoldred's
  opponent row declares `drawer_loses_life: 2`, which the engine yield
  also prices.
  Since #7828 (`Config.PunisherPickAtBest`, `punisher_pick.go`) the
  upkeep cast is weighed against the same card's other picks, which the
  gate holds for the main phase. When one is priced more than
  `HeldPickMargin` above the punisher pick plus what the draw step's
  trigger would cost the bot (`LifeCostValue` of the life it loses), the
  card is cast at that pick instead, as `KeepBestPick` does for a held
  card: Stroke of Midnight goes at Avenger of Zendikar, not at Scrawling
  Crawler to save 1 life at 26. Holding the card for the main phase was
  tried first, and one of the two held cards was never cast. A draw whose
  loss would kill the bot is still answered at the punisher. Off
  (`BaselineConfig`, `heuristic-without:PunisherPickAtBest`), #6626's
  rule as before.
- **Divided damage kills or buys nothing.** A divided pick of opposing
  creatures and planeswalkers (Ureni's X damage) is priced by the move's
  `distribution`: a target counts only where its share is lethal, so
  no share goes to a 7/7 it cannot kill. The enumerator announces the
  even split, the remainder to the first pick, unless a lethal-first
  split kills more of the targets (#6626, `legal/divide_lethal.go`):
  each creature or planeswalker then takes its lethal damage, cheapest
  first, and the rest goes to a player target or the cheapest survivor.
  Only a division aimed wholly at the opponents is reshaped, since one
  over the seat's own creatures is counters.
- **A sorcery answer is kept too** (`Config.KeepSorceryAnswers`,
  `keep_sorcery.go`, #8227). A targeted sorcery that removes an opposing
  permanent is kept by the same bar: not for a damage pick, not when it
  opens this turn's attack, and not when no opponent holds a card. The
  bar is shared among the sorcery and instant answers in hand. In
  bot120's games Damn's single-target mode went at a 2/2 in round 2
  (seed 12018007). With the switch the bot cast Zulaport Cutthroat
  there, and Damn took Summon: Ixion the next turn. A kept sorcery holds
  no mana open, because `holdup.go` holds only instants.
  `heuristic-without:KeepSorceryAnswers` turns it off, and
  `BaselineConfig` leaves it off
  ([measurement](../bot-measurements/8227-a-sorcery-answer-is-kept-too.md)).
