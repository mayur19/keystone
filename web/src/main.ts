// Entry point: load the schedule and draw it.

import { ApiError, fetchProject, fetchSchedule } from "./api.js";
import { Gantt } from "./gantt.js";

declare global {
  interface Window {
    /** Hooks used by the performance harness in tests/perf. */
    __keystone?: { gantt: Gantt; rows: number; ready: boolean };
  }
}

const statusEl = document.getElementById("status")!;
const nameEl = document.getElementById("project-name")!;
const canvas = document.getElementById("gantt") as HTMLCanvasElement;

async function start(): Promise<void> {
  const gantt = new Gantt(canvas);
  window.__keystone = { gantt, rows: 0, ready: false };
  try {
    const [project, schedule] = await Promise.all([fetchProject(), fetchSchedule()]);
    nameEl.textContent = project.name;
    gantt.setRows(schedule.rows, schedule.start);
    gantt.draw();
    window.addEventListener("resize", () => gantt.draw());
    statusEl.textContent = `${schedule.rows.length.toLocaleString()} activities · finish ${schedule.finish} · scheduled in ${schedule.computed_ms.toFixed(1)} ms`;
    window.__keystone.rows = schedule.rows.length;
    window.__keystone.ready = true;
  } catch (err) {
    if (err instanceof ApiError && err.task) {
      statusEl.textContent = `${err.message}`;
    } else {
      statusEl.textContent = `Could not load the schedule: ${(err as Error).message}`;
    }
  }
}

void start();
