# A hold-up keeps its turn (#6770, S75)

`holdUp` (`holdup.go`, #6596) keeps an instant's mana open in the bot's own
main phase when the hold is worth `Config.PassThreshold` more than the best
development the turn's mana could buy. It decided that again in every
sorcery-speed window, and charged the margin each time.

In data79's seed 7979304 (table `otc-grand-larceny, mkc-blame-game,
blc-family-matters, lcc-ahoy-mateys`, rotated), round 7, the
`blc-family-matters` seat had 7 mana, Intellectual Offering ({4}{U}) and
Arthur, Marigold Knight in hand. Precombat it said `hold up: 5 mana for
Intellectual Offering (+5.72) over cast permanent (+5.42)`. In the
postcombat main phase the hold was priced at +5.60 against the same +5.42,
under the 0.25 margin, so it cast Arthur and spent the Offering's mana. The
Offering was offered in 22 windows of that run and cast in none.

With `Config.HoldUpKeepsTurn` (`holdup_turn.go`; off is
`heuristic-without:HoldUpKeepsTurn`; `BaselineConfig` leaves it off):

- `holdUp` remembers, per seat and turn, the card each hold it chose kept
  mana for.
- A later main-phase window of the same turn holds that card while the hold
  is worth more than the development at all. The margin was paid when the
  hold was first chosen.
- A new turn, or another card, pays the margin again.

`TestAHoldUpIsKeptInTheSecondMainPhase` replays both windows of that turn on
one Policy. A single frozen window can't show it, because the memo comes from
the earlier window, so this is a unit test rather than a strength position.

The measurement is in
[../bot-measurements/6770-a-hold-up-keeps-its-turn.md](../bot-measurements/6770-a-hold-up-keeps-its-turn.md).
