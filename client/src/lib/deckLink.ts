// Whether a paste is a deck link, for the button's label. The server decides
// for itself what to read (deck.LinkIn), so this only has to agree on the
// plain case: one link and nothing else, with or without https://.

const DECK_SITE = /^(?:www\.)?(?:archidekt|moxfield)\.com\//i;

/** pastedLinkHost is the site a pasted link is on, or "" for a list. */
export function pastedLinkHost(text: string): string {
  const t = text.trim();
  if (t === "" || /\s/.test(t)) return "";
  if (!/^https?:\/\//i.test(t) && !DECK_SITE.test(t)) return "";
  try {
    return new URL(/^https?:/i.test(t) ? t : `https://${t}`).hostname.replace(/^www\./, "");
  } catch {
    return "";
  }
}
