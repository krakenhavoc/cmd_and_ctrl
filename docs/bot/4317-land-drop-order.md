# Land-drop order (#4317, S75)

With `Config.OrderLandDrops`, a bounce land ranks behind other land drops
when the bot controls no land it can return. With another land in play it
keeps the ordinary land score. This orders the lands already on offer;
it does not change mulligans or refuse the only land available.

A known untapped land earns a small sequencing bonus when it unlocks an
ordinary printed mana cost in hand and a known tapped land is also on offer.
A competing untapped land or an unknown entry alone does not justify the bonus.
With no spell waiting, or when every offered land enables a spell, the
original score and ordering remain. The turn planner's mana model checks
colours, restricted sources and filter lands. Additional costs and X are
excluded; targets, taxes, discounts and global entry replacements are not
predicted. The real enumerator still decides which spells can be cast
after the land is played.

The bot reads structured `purpose.land_entry` and
`purpose.returns_land_on_entry` metadata, plus basic-land types, rather
than names or oracle text. Unconditional self-tap constructors mark their
own entry; no own catalog replacement marks an untapped entry. A
conditional entry leaves the fact absent and gets no speculative entry bonus.
`heuristic-nolandorder` turns off only this ordering in the arena.
