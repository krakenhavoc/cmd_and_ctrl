# An energy X draw draws what the hand can hold (#8946, S75)

Sphinx of the Revelation's "{W}{U}{U}, {T}, Pay X {E}: Draw X cards." was offered
at one X, all the energy the seat had, and its row declared no draw. So it was a
flat activation price at any X. In data130's seed 13010201 the creative-energy deck
had 19 energy and an empty hand. It drew 19 cards, cast two, and discarded 10 in its
cleanup step, so the energy that would have drawn 10 more the next turn was gone.

- **The moves.** `legal.Options.OfferX`, the hook Toxic Deluge and Thieving Skydiver
  use ([#6711](6711-a-sweep-whose-x-is-paid-in-life.md),
  [#8259](8259-a-steal-bounded-by-x-is-cast-for-the-x-it-needs.md)), is now asked
  about an activation too, but only one whose X is paid in energy and nothing else
  (`legal/activation_x_offer.go`). Each X it names inside the move's open range is
  offered as the same activation with that `x_value`, label and energy. The mana
  cost has no {X}, so the mana pays for every X.
- **The price.** The row declares `DrawsIsX`, which the catalog now allows on an
  activated row. So the room-aware draw price (`draw_value.go`) reads the X: each
  card up to the hand's room is a card in hand, and each past it is a quarter of one.
  Past the room, a card is worth exactly the energy it costs, so every X from the
  room up prices the same.
- **The pick.** With `Config.EnergyXDrawsToRoom` (on, `energy_x_draw.go`) the
  heuristic names the X that fills the hand to its room: the hand size, less the
  cards held, plus the one card played before this turn's cleanup (two on an
  opponent's turn). Each card past the room costs 0.01, which only breaks the tie,
  as the Skydiver's spare mana does. So the bot takes the room and keeps the rest of
  the energy.

The catalog has three `PayXEnergy` rows, and only the Sphinx draws. `BaselineConfig()`
turns the switch off, and `heuristic-without:EnergyXDrawsToRoom` seats today's
heuristic without it. That seat still sees the row's `DrawsIsX`, which is catalog
data.
