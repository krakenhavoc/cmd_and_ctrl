// CR 805.4d (#9448): under shared team turns "at the beginning of each
// player's upkeep, that player ..." triggers once for each player of the
// active team. The triggers share one label, so the server names the player
// each is for in `about_player`, and the client writes that after the label.

interface Named {
  id: string;
  name: string;
}

/** aboutPlayerName is the name of the player a trigger is for, or null. */
export function aboutPlayerName(
  aboutPlayer: string | undefined,
  seats: readonly Named[],
): string | null {
  if (!aboutPlayer) return null;
  return seats.find((s) => s.id === aboutPlayer)?.name || null;
}

/** withAboutPlayer is a trigger's label with the player it is for, as the log words it. */
export function withAboutPlayer(
  label: string,
  aboutPlayer: string | undefined,
  seats: readonly Named[],
): string {
  const name = aboutPlayerName(aboutPlayer, seats);
  return name ? `${label} (for ${name})` : label;
}
