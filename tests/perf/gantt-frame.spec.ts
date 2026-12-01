// Gantt frame-time budget (SPEC 12.3, tasks KS-120..KS-127).
//
// The budget is read from budgets.json. Each scenario drives the page with
// real input events and records the gap between animation frames with
// requestAnimationFrame. p95 must stay under budget on the reference machine.
//
// Scrolling, zooming and dragging do not exist yet, so those scenarios are
// marked fixme. Remove the fixme when the matching task lands; do not relax
// the budget to make a scenario pass.

import { expect, test, type Page } from "@playwright/test";
import { readFileSync } from "node:fs";

const budgets = JSON.parse(readFileSync(new URL("./budgets.json", import.meta.url), "utf8"));
const g = budgets.gantt as {
  first_paint_ms: number;
  scroll_frame_p95_ms: number;
  scroll_frame_max_ms: number;
  zoom_frame_p95_ms: number;
  drag_frame_p95_ms: number;
};

async function waitReady(page: Page): Promise<void> {
  await page.waitForFunction(() => window.__keystone?.ready === true, null, { timeout: g.first_paint_ms * 10 });
}

/** Records frame gaps while `drive` runs and returns them in ms. */
async function recordFrames(page: Page, drive: () => Promise<void>): Promise<number[]> {
  await page.evaluate(() => {
    const w = window as unknown as { __frames: number[]; __rec: boolean };
    w.__frames = [];
    w.__rec = true;
    let last = performance.now();
    const tick = (now: number) => {
      w.__frames.push(now - last);
      last = now;
      if (w.__rec) requestAnimationFrame(tick);
    };
    requestAnimationFrame(tick);
  });
  await drive();
  return page.evaluate(() => {
    const w = window as unknown as { __frames: number[]; __rec: boolean };
    w.__rec = false;
    return w.__frames.slice(1);
  });
}

function percentile(xs: number[], p: number): number {
  const s = [...xs].sort((a, b) => a - b);
  return s[Math.min(s.length - 1, Math.floor((p / 100) * s.length))] ?? 0;
}

test("first paint of 10,000 activities", async ({ page }) => {
  const t0 = Date.now();
  await page.goto("/");
  await waitReady(page);
  expect(await page.evaluate(() => window.__keystone?.rows)).toBe(10000);
  expect(Date.now() - t0).toBeLessThan(g.first_paint_ms);
});

test.fixme("vertical scroll through the whole schedule (KS-121)", async ({ page }) => {
  await page.goto("/");
  await waitReady(page);
  await page.mouse.move(800, 450);
  const frames = await recordFrames(page, async () => {
    for (let i = 0; i < 300; i++) await page.mouse.wheel(0, 120);
  });
  expect(percentile(frames, 95)).toBeLessThan(g.scroll_frame_p95_ms);
  expect(Math.max(...frames)).toBeLessThan(g.scroll_frame_max_ms);
});

test.fixme("horizontal pan across the timeline (KS-122)", async ({ page }) => {
  await page.goto("/");
  await waitReady(page);
  const frames = await recordFrames(page, async () => {
    for (let i = 0; i < 200; i++) await page.mouse.wheel(120, 0);
  });
  expect(percentile(frames, 95)).toBeLessThan(g.scroll_frame_p95_ms);
});

test.fixme("zoom from days to quarters and back (KS-123)", async ({ page }) => {
  await page.goto("/");
  await waitReady(page);
  const frames = await recordFrames(page, async () => {
    await page.keyboard.down("Control");
    for (let i = 0; i < 40; i++) await page.mouse.wheel(0, i < 20 ? 120 : -120);
    await page.keyboard.up("Control");
  });
  expect(percentile(frames, 95)).toBeLessThan(g.zoom_frame_p95_ms);
});

test.fixme("drag a bar with live rescheduling (KS-131)", async ({ page }) => {
  await page.goto("/");
  await waitReady(page);
  const frames = await recordFrames(page, async () => {
    await page.mouse.move(700, 120);
    await page.mouse.down();
    for (let i = 0; i < 60; i++) await page.mouse.move(700 + i * 4, 120);
    await page.mouse.up();
  });
  expect(percentile(frames, 95)).toBeLessThan(g.drag_frame_p95_ms);
});
