# A counter priced by what it saves (#6717, S75)

`Config.PriceCounterSaves` (`counter_saves.go`) prices a counter by what
it saves. The round-9 lost games had three counters a blind judge called
wrong, two of them the decisive decision of a lost game:

- **Removal already aimed at the same permanent.** Counterspell on
  Withering Torment, one of three removal spells an opponent aimed at the
  bot's Tatyova: Swords to Plowshares and Path to Exile still took it.
  A target of the bot's that the other pending removal takes anyway
  (stack_doom.go's read, with the countered spell left out,
  `savedByNothing`) adds nothing to the counter's price, and does not
  count as a spell that takes the bot's commander.
- **A late mana rock at an empty-handed table.** Force of Negation, hard
  cast, on Thought Vessel for a seat with eight lands and no cards. A
  rock for a caster with `LandsWanted` mana sources is priced at 0.3 of
  its board value (`lateRock`, cardValue's late land), and the kept
  counter's reserve still applies when every opponent's hand is empty, at
  the share one draw each is (a quarter), where before it did not apply.
- **A pay-unless counter while the caster cannot pay.** Spell Pierce
  passed over Doubling Season while its caster had one mana open. Twelve
  pay-unless counters declare `counter_unless_pays` (Spell Pierce 2, Mana
  Leak 3, Force Spike 1, ...). One aimed at a permanent spell, a sweep or
  a spell at the bot's side whose caster has fewer untapped mana sources
  than the tax (`openManaOf`) is not kept: later spells come with the
  mana to pay.

`heuristic-flatcounters` turns it off in the arena; `BaselineConfig`
leaves it off. Measurements are in
[the measurement](../bot-measurements/6717-a-counter-priced-by-what-it-saves.md).
