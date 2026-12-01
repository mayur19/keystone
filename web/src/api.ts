// Typed access to the Keystone HTTP API (SPEC section 11).

export interface ScheduleRow {
  id: string;
  name: string;
  wbs?: string;
  es: string;
  ef: string;
  ls: string;
  lf: string;
  start: string;
  finish: string;
  tf_h: number;
  ff_h: number;
  critical: boolean;
}

export interface ScheduleResponse {
  start: string;
  finish: string;
  computed_ms: number;
  rows: ScheduleRow[];
}

export interface ProjectSummary {
  name: string;
  start: string;
  activities: unknown[];
}

export class ApiError extends Error {
  constructor(message: string, readonly status: number, readonly task?: string) {
    super(message);
  }
}

async function getJSON<T>(path: string): Promise<T> {
  const resp = await fetch(path, { headers: { Accept: "application/json" } });
  const body = await resp.json().catch(() => ({}));
  if (!resp.ok) {
    const err = body as { error?: string; task?: string };
    throw new ApiError(err.error ?? resp.statusText, resp.status, err.task);
  }
  return body as T;
}

export const fetchProject = (): Promise<ProjectSummary> => getJSON<ProjectSummary>("/api/project");
export const fetchSchedule = (): Promise<ScheduleResponse> => getJSON<ScheduleResponse>("/api/schedule");
