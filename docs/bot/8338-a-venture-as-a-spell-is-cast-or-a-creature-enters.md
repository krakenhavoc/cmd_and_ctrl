# A venture as a spell is cast or a creature enters (#8338, S75)

`Config.PriceVentureCastTriggers` (`venture_triggers.go`, in `config_permanents.go`;
off in `BaselineConfig` and as `heuristic-without:PriceVentureCastTriggers`). It
widens [the triggered venture rows](8338-a-venture-at-the-room-it-enters.md) that
bot175 priced on an attack, a hit or a death.

**What was wrong.** Two venturers fire on the bot's own plays, not on combat.
Varis, Silverymoon Ranger ventures once a turn as its controller casts a creature
or planeswalker spell. Radiant Solar ventures as it or another nontoken creature
enters under its controller's control. The catalog refused `Ventures` beside
`Fires` `you_cast` or `creature_enters`, so Varis was priced as a 3/3 reach for
three. Radiant Solar was priced with one venture (its own entering, on the card)
however many creatures it would see enter.

**What it does now.** A triggered row may declare `Ventures` beside `you_cast` or
`creature_enters` (`effects.venturesFire`). Varis declares `{Fires: you_cast,
CastSpells: creature, OncePerTurn, Ventures: 1}`. No `CastSpells` kind is
"creature or planeswalker", and the bot casts far more creatures. Radiant Solar's
enters trigger declares `{Fires: creature_enters, Ventures: 1}`; its own entering
stays on the card. With the switch on, the creature's cast is worth one venture
(at `VentureWeight` of the room `venture.go` would pick next) for each spell the
row fires on that the bot expects to cast over the window:

- `you_cast`: the spells of the row's kind in hand (`expectedSpellCasts`), at most
  `engineTurns` for a once-a-turn row;
- `creature_enters`: the creature cards in hand it expects to cast
  (`expectedCreatureCasts`).

`venture_cast_triggers_test.go` pins it: Varis is worth two ventures with three
creature cards in hand, one with one creature card, and none with only a sorcery.
A Radiant-Solar-shaped row is worth two ventures with two creature cards in hand.
`venture_cast_triggers_declared_test.go` holds the two declarations, and that the
catalog accepts `Ventures` on these frequencies but still refuses it on an
end-step row.

Measured in [../bot-measurements/8338-a-venture-as-a-spell-is-cast-or-a-creature-enters.md](../bot-measurements/8338-a-venture-as-a-spell-is-cast-or-a-creature-enters.md).
