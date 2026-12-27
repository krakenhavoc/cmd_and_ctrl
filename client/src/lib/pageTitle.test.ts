// #8782: each page names itself, and the site's own name is the front page's.
import { describe, expect, it } from "vitest";

import { pageTitle, SITE_TITLE } from "./pageTitle";

describe("pageTitle", () => {
  it("puts the page before the site", () => {
    expect(pageTitle("stats")).toBe(`Stats · ${SITE_TITLE}`);
    expect(pageTitle("game")).toBe(`Table · ${SITE_TITLE}`);
  });
  it("is the site alone on the front page and on the way through", () => {
    expect(pageTitle("login")).toBe(SITE_TITLE);
    expect(pageTitle("oauthComplete")).toBe(SITE_TITLE);
  });
});
