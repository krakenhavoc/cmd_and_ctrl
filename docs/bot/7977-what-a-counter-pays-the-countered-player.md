# What a counter pays the countered player (#7977, S75)

Three of the curated decks' counters pay the player whose spell they
counter:

- Swan Song: a 2/2 flying Bird;
- Arcane Denial: two cards at the next upkeep;
- An Offer You Can't Refuse: two Treasures.

Each now declares the payment as its spell target's `returns`, #2679's
removal gift. The fields are the additive `draws` and `treasures`, and a
clause that targets a spell may carry one. With `Config.CounterPaysBack`
(`counter_pays_back.go`), the counter's price is net of the payment, as
that seat would value it:

- the token at its body;
- a card at `Hand`;
- a Treasure at half a `ManaSource`.

In bot74's games, two casts went the other way before the switch:

- 7400403 turn 11: Swan Song on a Lightning Bolt at the bot's face, at
  28 life (+2.40).
- 7400402 turn 14: Arcane Denial on Hero's Blade (+3.45), drawing an
  empty-handed boros-voltron two cards.

`heuristic-without:CounterPaysBack` seats the heuristic without the
switch; `BaselineConfig` leaves it off.
[Measurement](../bot-measurements/7977-what-a-counter-pays-the-countered-player.md).
