Partly reviewed: the header and the table comment follow strategies/testing__web-ui.md; the rest is not yet checked against bjornstack's tenets and strategies.
# Browser spec

A Playwright spec for a page with three sliders, a results card, and URL
plus localStorage persistence. Copy the structure; the bodies of the
observer, driver, and opener are left out because they are page-specific.

```js
// water-mixer.browser.spec.js
//
// Wiring only: each interaction on the page once, end to end in a real
// browser, plus what only a browser shows (focus, scroll, layout,
// persistence). Each visual state is pinned in the view's unit tests;
// the rules about the numbers in the solitary tests of mixing.js and
// remembered-settings.js.
//
// Follows testing__web-ui#browser-test-per-interaction and
// testing__web-ui#rest-as-unit-rows.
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

// --- Tests: one per interaction, one comparison per named step ---

test.describe("moving the sliders", () => {
  test("shows the new mix", async ({ page }) => {
    await test.step("the mix follows the sliders", async () => {
      await openMixer(page);
      await setMixer(page, greenTea());
      await expect.poll(() => readMixer(page)).toEqual(greenTea());
    });
    await test.step("the mix is kept across a reload", async () => {
      await page.reload();
      await expect.poll(() => readMixer(page)).toEqual(greenTea());
    });
  });
});

// One test that drives the three components on one page; their per-component cases are unit tests.
// The three pill clicks in turn; each step of that test compares with one.
const after750Pill = () =>
  mixer({
    total: 750,
    sliders: sliders({ total: 750 }),
    highlighted: highlighted({ total: "750 mL" }),
    results: results({ boiling: 530, cold: 220, boilingExact: 529, coldExact: 221 }),
    remembered: rememberedEverywhere({ ml: 750 }),
  });
const afterGreenTeaPill = () =>
  greenTea({
    total: 750,
    sliders: sliders({ total: 750, target: 70 }),
    highlighted: highlighted({ total: "750 mL", target: "Green tea · 70°" }),
    results: results({
      boiling: 490, cold: 260, boilingExact: 485, coldExact: 265,
      mixingFor: "Mixing for 70 °C", hotPct: 64.71, labelPct: 64.71, barLabel: "70 °C",
    }),
    remembered: rememberedEverywhere({ ml: 750, temp: 70 }),
  });
const afterThreePills = () =>
  greenTea({
    total: 750,
    room: 10,
    sliders: sliders({ total: 750, target: 70, room: 10 }),
    highlighted: highlighted({ total: "750 mL", target: "Green tea · 70°", room: "Cold · 10°" }),
    results: results({
      boiling: 500, cold: 250, boilingExact: 500, coldExact: 250,
      mixingFor: "Mixing for 70 °C", hotPct: 66.67, labelPct: 66.67, barLabel: "70 °C",
    }),
    remembered: rememberedEverywhere({ ml: 750, temp: 70, room: 10 }),
  });

test.describe("keeping the pills, sliders and readouts in sync", () => {
  test("clicking a pill in each field sets all three and highlights them", async ({ page }) => {
    await openMixer(page);
    await test.step("the 750 mL pill sets the total", async () => {
      await page.getByRole("button", { name: "750 mL" }).click();
      await expect.poll(() => readMixer(page)).toEqual(after750Pill());
    });
    await test.step("the Green tea pill sets the target", async () => {
      await page.getByRole("button", { name: "Green tea · 70°" }).click();
      await expect.poll(() => readMixer(page)).toEqual(afterGreenTeaPill());
    });
    await test.step("the Cold pill sets the room", async () => {
      await page.getByRole("button", { name: "Cold · 10°" }).click();
      await expect.poll(() => readMixer(page)).toEqual(afterThreePills());
    });
  });
});
```

