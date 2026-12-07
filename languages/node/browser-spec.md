Unreviewed: copied as-is from workflow:test-design at 6614cf315bd6ced0b3b9509d13947380512b2cd2; not yet checked against bjornstack's tenets and strategies.
# Browser spec

A Playwright spec for a page with three sliders, a results card, and URL
plus localStorage persistence. Copy the structure; the bodies of the
observer, driver, and opener are left out because they are page-specific.

```js
// water-mixer.browser.spec.js
//
// Wiring and rendering only: each visual state once, each interaction
// path once, persistence once. The rules about the numbers are pinned in
// the solitary tests of mixing.js and remembered-settings.js.
import { test, expect } from "@playwright/test";

// --- Factories: one per nested group, flat overrides at every layer ---

function mixer(overrides = {}) {
  return {
    total: 500, target: 75, room: 15, vessel: "None",
    sliders: sliders(),
    highlighted: highlighted(),
    focused: null,
    results: results(),
    remembered: remembered(),
    ...overrides,
  };
}
function sliders(overrides = {}) {
  return { total: 500, target: 75, room: 15, ...overrides };
}
function highlighted(overrides = {}) {
  return { total: "500 mL", target: "Oolong · 75°", room: "Temperate · 15°", ...overrides };
}
function results(overrides = {}) {
  return {
    boiling: 350, cold: 150, boilingExact: 353, coldExact: 147,
    mixingFor: "Mixing for 75 °C", compensation: null, warning: null,
    hotPct: 70.59, labelPct: 70.59, barLabel: "75 °C",
    ...overrides,
  };
}
function settings(overrides = {}) {
  return { ml: 500, temp: 75, room: 15, vessel: 0, ...overrides };
}
function remembered(overrides = {}) {
  return { url: settings(), stored: settings(), ...overrides };
}
// URL and storage are observed separately; this saves spelling overrides twice.
const rememberedEverywhere = (s = {}) =>
  remembered({ url: settings(s), stored: settings(s) });

// --- Scenarios several tests share: named after the scenario ---

const greenTea = (overrides = {}) =>
  mixer({
    target: 70,
    sliders: sliders({ target: 70 }),
    highlighted: highlighted({ target: "Green tea · 70°" }),
    results: results({
      boiling: 320, cold: 180, boilingExact: 324, coldExact: 176,
      mixingFor: "Mixing for 70 °C", hotPct: 64.71, labelPct: 64.71, barLabel: "70 °C",
    }),
    remembered: rememberedEverywhere({ temp: 70 }),
    ...overrides,
  });

// --- Observer, driver, opener ---

function readMixer(page) {
  // One page.evaluate that returns the whole state in the factory shape.
  // Floats are rounded here so plain equality works.
  return page.evaluate(() => { /* read DOM, URL and storage */ });
}
async function setMixer(page, state) {
  // Applies only the inputs (total, target, room, vessel) through the UI
  // and ignores everything else, so one value drives and describes a test.
}
async function openMixer(page, { params, stored } = {}) {
  // Seeds localStorage via addInitScript and navigates with the params.
}

// --- Tests: the invariant first, then one comparison per test ---

test.describe("opening the mixer with no saved state", () => {
  test("a clean load matches the defaults", async ({ page }) => {
    await openMixer(page);
    await expect.poll(() => readMixer(page)).toEqual(mixer());
  });
});

test.describe("rendering a mix", () => {
  test("shows the rounded amounts and the exact amounts when they differ", async ({ page }) => {
    await openMixer(page);
    await setMixer(page, greenTea());
    await expect.poll(() => readMixer(page)).toEqual(greenTea());
  });
});

// A table: the same component in three places.
const fields = [
  { name: "target temperature", slider: "targetTemp", pill: "Green tea · 70°", afterPill: greenTea() },
  // ... total water, cold water temperature
];
for (const f of fields) {
  test.describe(`keeping the ${f.name} pills, slider and readout in sync`, () => {
    test("clicking a pill sets the slider and readout and highlights the pill", async ({ page }) => {
      await openMixer(page);
      await page.getByRole("button", { name: f.pill }).click();
      await expect.poll(() => readMixer(page)).toEqual(f.afterPill);
    });
  });
}

test.describe("remembering the settings", () => {
  test("lets URL parameters override localStorage", async ({ page }) => {
    await openMixer(page, { stored: settings({ temp: 80 }), params: { temp: 70 } });
    await expect.poll(() => readMixer(page)).toEqual(greenTea());
  });
});
```

