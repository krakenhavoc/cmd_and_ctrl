# A spell mode that ventures is priced at its room (#8338, S75)

`Config.PriceModeVentures` (`venture_value.go`, in `config_permanents.go`; off in
`BaselineConfig` and as `heuristic-without:PriceModeVentures`).

**What was wrong.** #8338's `PriceVentures` prices a venture declared on the card,
an activated row or (since bot175-2) an attack, hit or death trigger. A modal
spell that ventures in only one mode had nowhere to declare it: the catalog
refused `Ventures` on a spell's mode. You Find a Cursed Idol's "Steal Its Eyes"
(a Treasure and a venture) was priced as its Treasure alone, whatever room the
venture would reach.

**What it does now.** A spell's mode may declare `Ventures`
(`effects.CheckPurpose` accepts it on `PurposeOnSpellMode`), and You Find a Cursed
Idol's third mode does. With the switch on, a cast's ventures are its chosen
modes' when one of them declares any, read as `castPurposeViews` reads the rest
of a modal cast. Each is priced at `VentureWeight` of the room `venture.go` would
pick next, as a card's venture is. A cast that names no venturing mode keeps the
card's own declaration.

`mode_ventures_test.go` pins it: "Steal Its Eyes" is worth one venture more with
the switch on, and "Smash It" the same either way.
`ventures_declared_test.go`'s `TestVentureModesAreDeclared` holds that only the
third mode declares it.

Measured in [../bot-measurements/8338-a-venture-mode-is-priced.md](../bot-measurements/8338-a-venture-mode-is-priced.md).
