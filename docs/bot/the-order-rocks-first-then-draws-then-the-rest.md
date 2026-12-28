# The order: rocks first, then draws, then the rest

The plan decides which spells to cast. The order decides which one to
cast now (§4):

1. **Mana first:** a rock, a hasty dork, or a ramp spell whose lands
   enter untapped, so its mana is there for the rest. A permanent that
   grants extra land drops (Oracle of Mul Daya, Exploration) counts as
   mana here, so a land that a later draw finds can still be played.
   Among these, the cheapest goes first.
2. **Then draws and tutors, cheapest first.** The card drawn is in hand
   when the next window plans the rest, so it can still change the
   plan. This is "draw before deploying": with five Swamps, Night's
   Whisper and Bastion of Remembrance, the bot casts Night's Whisper
   first.
3. **Then the rest, highest value first.**

The order does not change any price. A board wipe the plan casts goes
before the other spells, because its price assumes the board as it is
now.

**A cast payoff goes before the spells it pays on** (#7622, #7654,
`Config.PlanCastPayoffsFirst`, on). `plan_cast_payoff.go` gives it the
earlier place: Guttersnipe before Faithless Looting, which would otherwise
set off nothing (`judged-0cb874c7-1535-s2`). When the plan's worst-case
payment refuses that order, `plan_payoff_payment.go` tries it once more with
the later spells' colours set aside first, as `KeepManaSources` keeps them.
The set and its value stay the same. That second try is skipped for a plan
with a sweep, or with a spell that untaps lands.

**Arcane Bombardment's free copy is priced into the cast that sets it
off** (#7895, `Config.PriceGraveyardCopyCasts`, on,
`graveyard_copy_payoff.go`, judged60). Its trigger declares
`cast_payoff: {spells: instant_or_sorcery, first_each_turn, graveyard_copy}`.
The turn's first instant or sorcery adds the mean free-cast price
(`castFromGraveyardValue`) of the instant and sorcery cards in the bot's
graveyard, since the pick is random. The cards exiled with Bombardment on
earlier turns are copied as well but left out, so that is a floor. A payoff
whose source the log shows triggering this turn, or with an instant or
sorcery of the bot's already cast this turn, adds nothing. In
`judged-de7e1a83-1994-s3` the bot was at 9 life with Bombardment out and
six instants and sorceries in its graveyard, Chain Reaction among them, and
it never cast the Ponder in its hand. `heuristic-without:PriceGraveyardCopyCasts`
turns it off; `BaselineConfig` leaves it off.

**An instant answer worth casting only for that copy waits** (#9299,
`Config.HoldCastFuel`, on, `cast_fuel_hold.go`). Every player's turn has a
first spell, so the end step before the bot's turn makes the same copy, and
until then Aetherize can still answer an attack. It goes at once when the hand
has more such instants than there are opposing turns left to cast them in, when
the bot can't cast in those turns, when its cleanup would discard the card or
the stack is taking Bombardment, and when the copy would probably help this turn
(most of the graveyard draws, finds a card or makes mana, with mana or a land
drop left to use it) and the opponents' creatures can't take half its life. An
instant that answers nothing is not held. `heuristic-without:HoldCastFuel` turns
it off; `BaselineConfig` leaves it off.
[Measurements](../bot-measurements/9299-cast-fuel-waits.md).

**A draw for the land drop goes before a cast it can pay for** (#7654,
`Config.DrawForLandFirst`, on, `draw_for_land.go`). With a land drop left
and no land in hand, the bot may have a draw spell and another cast that
its mana can't pay for together. The draw goes first when a land it finds
would pay for the cast and the draw's price, plus the chance of that land
times the cast's price, beats the cast alone. The library is hidden, so
each card drawn is taken as a land 36% of the time, and three quarters of
those as untapped when the cast needs the land's own mana and not only
the board's landfall mana. Night's Whisper now goes before Bristly Bill,
Spine Sower with three lands open and Nissa, Resurgent Animist out
(`judged-2feafcdf-1095-s1`). A cast that makes mana, finds lands or draws
keeps its place, and a draw that also discards is not used.

`BaselineConfig()` turns both off.
