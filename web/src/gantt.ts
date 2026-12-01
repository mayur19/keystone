// Canvas Gantt renderer.
//
// Current scope (see docs/tasks): a static draw of the rows that fit in the
// viewport, with a fixed week time scale. Scrolling, virtualisation, zoom,
// dependency lines, editing and the frame-time budget are tracked by tasks
// KS-120 onwards.

import type { ScheduleRow } from "./api.js";
import { DAY, formatDate, parseTime, weekStart } from "./time.js";

export interface GanttOptions {
  rowHeight: number;
  headerHeight: number;
  tableWidth: number;
  pxPerDay: number;
}

export const defaultOptions: GanttOptions = {
  rowHeight: 22,
  headerHeight: 40,
  tableWidth: 360,
  pxPerDay: 6,
};

interface Bar {
  row: ScheduleRow;
  start: number;
  finish: number;
}

export class Gantt {
  private readonly ctx: CanvasRenderingContext2D;
  private bars: Bar[] = [];
  private origin = 0;
  private readonly opt: GanttOptions;

  constructor(private readonly canvas: HTMLCanvasElement, opt: Partial<GanttOptions> = {}) {
    const ctx = canvas.getContext("2d");
    if (!ctx) throw new Error("2D canvas not available");
    this.ctx = ctx;
    this.opt = { ...defaultOptions, ...opt };
  }

  setRows(rows: ScheduleRow[], projectStart: string): void {
    this.origin = weekStart(parseTime(projectStart));
    this.bars = rows.map((row) => ({ row, start: parseTime(row.start), finish: parseTime(row.finish) }));
  }

  /** Number of rows that fit in the current viewport. */
  visibleRowCount(): number {
    const h = this.canvas.clientHeight - this.opt.headerHeight;
    return Math.max(0, Math.floor(h / this.opt.rowHeight));
  }

  draw(): void {
    const { canvas, ctx, opt } = this;
    const dpr = window.devicePixelRatio || 1;
    const w = canvas.clientWidth;
    const h = canvas.clientHeight;
    if (canvas.width !== Math.round(w * dpr) || canvas.height !== Math.round(h * dpr)) {
      canvas.width = Math.round(w * dpr);
      canvas.height = Math.round(h * dpr);
    }
    ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
    ctx.clearRect(0, 0, w, h);
    const css = getComputedStyle(document.documentElement);
    const color = (name: string) => css.getPropertyValue(name).trim();

    this.drawHeader(w, color);
    const n = Math.min(this.bars.length, this.visibleRowCount());
    ctx.font = "12px system-ui, sans-serif";
    ctx.textBaseline = "middle";
    for (let i = 0; i < n; i++) {
      const bar = this.bars[i]!;
      const y = opt.headerHeight + i * opt.rowHeight;
      ctx.strokeStyle = color("--line");
      ctx.beginPath();
      ctx.moveTo(0, y + opt.rowHeight + 0.5);
      ctx.lineTo(w, y + opt.rowHeight + 0.5);
      ctx.stroke();

      ctx.fillStyle = color("--ink");
      ctx.fillText(bar.row.id, 8, y + opt.rowHeight / 2);
      ctx.fillStyle = color("--muted");
      ctx.fillText(truncate(bar.row.name, 26), 80, y + opt.rowHeight / 2);
      ctx.fillText(`${bar.row.tf_h / 8}d`, opt.tableWidth - 40, y + opt.rowHeight / 2);

      const x0 = this.x(bar.start);
      const x1 = this.x(bar.finish);
      if (x1 < opt.tableWidth || x0 > w) continue;
      if (bar.finish === bar.start) {
        this.diamond(x0, y + opt.rowHeight / 2, 5, color("--milestone"));
      } else {
        ctx.fillStyle = bar.row.critical ? color("--bar-critical") : color("--bar");
        ctx.fillRect(Math.max(x0, opt.tableWidth), y + 5, Math.max(2, x1 - Math.max(x0, opt.tableWidth)), opt.rowHeight - 10);
      }
    }
    ctx.strokeStyle = color("--line");
    ctx.beginPath();
    ctx.moveTo(opt.tableWidth + 0.5, 0);
    ctx.lineTo(opt.tableWidth + 0.5, h);
    ctx.stroke();
  }

  private x(ms: number): number {
    return this.opt.tableWidth + ((ms - this.origin) / DAY) * this.opt.pxPerDay;
  }

  private drawHeader(w: number, color: (n: string) => string): void {
    const { ctx, opt } = this;
    ctx.fillStyle = color("--bg");
    ctx.fillRect(0, 0, w, opt.headerHeight);
    ctx.font = "11px system-ui, sans-serif";
    ctx.textBaseline = "middle";
    ctx.fillStyle = color("--muted");
    ctx.fillText("ID", 8, opt.headerHeight / 2);
    ctx.fillText("Name", 80, opt.headerHeight / 2);
    ctx.fillText("Float", opt.tableWidth - 40, opt.headerHeight / 2);
    const week = 7 * DAY;
    for (let t = this.origin; this.x(t) < w; t += week) {
      const x = Math.round(this.x(t)) + 0.5;
      ctx.strokeStyle = color("--line");
      ctx.beginPath();
      ctx.moveTo(x, opt.headerHeight - 10);
      ctx.lineTo(x, opt.headerHeight);
      ctx.stroke();
      if ((t - this.origin) % (4 * week) === 0) {
        ctx.fillText(formatDate(t), x + 3, opt.headerHeight / 2 - 4);
      }
    }
  }

  private diamond(x: number, y: number, r: number, fill: string): void {
    const { ctx } = this;
    ctx.fillStyle = fill;
    ctx.beginPath();
    ctx.moveTo(x, y - r);
    ctx.lineTo(x + r, y);
    ctx.lineTo(x, y + r);
    ctx.lineTo(x - r, y);
    ctx.closePath();
    ctx.fill();
  }
}

function truncate(s: string, n: number): string {
  return s.length <= n ? s : s.slice(0, n - 1) + "…";
}
