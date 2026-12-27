import { mount } from "svelte";
import App from "./App.svelte";
import { installErrorCapture } from "./lib/clientErrors";
import { registerServiceWorker } from "./lib/pwa";
import { installPracticeExits, recoverPractice } from "./lib/practiceTable";
import { session } from "./lib/session";
import { followOtherTabs } from "./lib/sessionTabs";
import { installSettingsSync } from "./lib/settingsSync";
import "./app.css";

// Installed before the app mounts so a failure during initial render is
// captured too. Feeds the in-app bug report's activity log (ADR 0017
// §7); costs nothing when no report is ever filed.
installErrorCapture();

// PWA (ADR 0031). Production builds only, and it never reloads the page on
// its own — a waiting worker surfaces as a prompt the player accepts.
registerServiceWorker();

// The tutorial's practice table (ADR 0076 §2.2). Before the app mounts:
// a practice game whose tab died without leaving has its forced settings
// and swapped session put back here, before anything renders with them.
// Then the exits that need a listener (a route change, pagehide) are armed.
recoverPractice();
// Another tab's join or sign-out reaches this one (#8871). Before the
// practice exits, so a tab leaving its practice table first sees what
// another tab stored meanwhile and does not put an older session over it.
followOtherTabs(session);
installPracticeExits();

// A signed-in person's settings, on their account (ADR 0110 §4). After
// recoverPractice, so a crashed tutorial's forced settings are already
// put back before the first download or upload looks at them.
installSettingsSync();

const target = document.getElementById("app");
if (!target) {
  throw new Error("missing #app element");
}

mount(App, { target });
