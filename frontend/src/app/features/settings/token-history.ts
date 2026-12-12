import type { DayShare, DayUsage } from '@backend/features/usage';

/** How the chart groups the days: the last month day by day, or every month. */
export type TokenRange = 'days' | 'months';

/** The number of days the "days" range shows, today included. */
export const DAYS_SHOWN = 30;

/** The tokens of one bar of the chart. */
export interface TokenPeriod {
  /** 2006-01-02 for a day, 2006-01 for a month. */
  key: string;
  start: Date;
  total: number;
  apiCost: number;
}

/** The tokens of one model over a range. */
export interface ModelTotal {
  model: string;
  total: number;
  apiCost: number;
}

/** The local date of a moment, as the backend writes the days. */
export function dayKey(date: Date): string {
  const month = String(date.getMonth() + 1).padStart(2, '0');
  const day = String(date.getDate()).padStart(2, '0');
  return `${date.getFullYear()}-${month}-${day}`;
}

/** The local midnight of a day written as 2006-01-02. */
export function dateOfDay(day: string): Date {
  const [year, month, date] = day.split('-').map(Number);
  return new Date(year, month - 1, date ?? 1);
}

/** The first day a range covers, as 2006-01-02; every day for the months. */
export function rangeStart(range: TokenRange, today: Date): string {
  if (range === 'months') {
    return '';
  }
  const start = new Date(today.getFullYear(), today.getMonth(), today.getDate() - DAYS_SHOWN + 1);
  return dayKey(start);
}

/**
 * The bars of a range, oldest first: each of the last days, or each month
 * from the first one with tokens to this one. A period without tokens
 * still has its bar, at zero.
 */
export function periodsOf(days: DayUsage[], range: TokenRange, today: Date): TokenPeriod[] {
  const totals = new Map<string, { total: number; apiCost: number }>();
  for (const usage of days) {
    const key = range === 'days' ? usage.day : usage.day.slice(0, 7);
    const known = totals.get(key) ?? { total: 0, apiCost: 0 };
    known.total += usage.tokens.total;
    known.apiCost += usage.tokens.apiCost;
    totals.set(key, known);
  }
  const starts: Date[] = [];
  if (range === 'days') {
    for (let offset = DAYS_SHOWN - 1; offset >= 0; offset--) {
      starts.push(new Date(today.getFullYear(), today.getMonth(), today.getDate() - offset));
    }
  } else if (days.length > 0) {
    const first = dateOfDay(
      days.reduce((earliest, usage) => (usage.day < earliest ? usage.day : earliest), days[0].day),
    );
    for (
      let month = new Date(first.getFullYear(), first.getMonth(), 1);
      month <= today;
      month = new Date(month.getFullYear(), month.getMonth() + 1, 1)
    ) {
      starts.push(month);
    }
  }
  return starts.map((start) => {
    const key = range === 'days' ? dayKey(start) : dayKey(start).slice(0, 7);
    const total = totals.get(key);
    return { key, start, total: total?.total ?? 0, apiCost: total?.apiCost ?? 0 };
  });
}

/** The tokens of each model since a day (every day when empty), the most used first. */
export function modelsOf(days: DayUsage[], since: string): ModelTotal[] {
  const byModel = new Map<string, ModelTotal>();
  for (const usage of days) {
    if (usage.day < since) {
      continue;
    }
    const known = byModel.get(usage.model) ?? { model: usage.model, total: 0, apiCost: 0 };
    known.total += usage.tokens.total;
    known.apiCost += usage.tokens.apiCost;
    byModel.set(usage.model, known);
  }
  return [...byModel.values()]
    .filter((model) => model.total > 0)
    .sort((first, second) => second.total - first.total);
}

/** The tokens of one project, conversation or tool over a range. */
export interface ShareTotal {
  key: string;
  total: number;
  apiCost: number;
  calls: number;
}

/** The tokens of each key since a day (every day when empty), the most used first. */
export function sharesOf(shares: DayShare[], since: string): ShareTotal[] {
  const byKey = new Map<string, ShareTotal>();
  for (const share of shares) {
    if (share.day < since) {
      continue;
    }
    const known = byKey.get(share.key) ?? { key: share.key, total: 0, apiCost: 0, calls: 0 };
    known.total += share.total;
    known.apiCost += share.apiCost;
    known.calls += share.calls ?? 0;
    byKey.set(share.key, known);
  }
  return [...byKey.values()]
    .filter((share) => share.total > 0)
    .sort((first, second) => second.total - first.total);
}

/** The prefix of a tool an MCP server offers: mcp__server__tool. */
const MCP_TOOL_PREFIX = 'mcp__';

/** A tool as people read it: an MCP tool as "server · tool". */
export function toolName(tool: string): string {
  if (!tool.startsWith(MCP_TOOL_PREFIX)) {
    return tool;
  }
  const [server, ...rest] = tool.slice(MCP_TOOL_PREFIX.length).split('__');
  return rest.length > 0 ? `${server} · ${rest.join('__')}` : server;
}

/** The last folder of a path, as a project is shown without its own name. */
export function folderName(path: string): string {
  return path.split(/[\\/]/).filter(Boolean).at(-1) ?? path;
}
