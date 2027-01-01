import type { DayShare, DayUsage } from '@backend/features/usage';
import { dateOfDay, dayKey, isMonthly, rangeStart, type TimeRange } from './time-range';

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

/**
 * The bars of a range, oldest first: one for each day, or for each month of a
 * long one, where every day starts at the first month with tokens. A period
 * without tokens still has its bar, at zero.
 */
export function periodsOf(days: DayUsage[], range: TimeRange, today: Date): TokenPeriod[] {
  const monthly = isMonthly(range);
  const keyOf = (day: string) => (monthly ? day.slice(0, 7) : day);
  const totals = new Map<string, { total: number; apiCost: number }>();
  for (const usage of days) {
    const key = keyOf(usage.day);
    const known = totals.get(key) ?? { total: 0, apiCost: 0 };
    known.total += usage.tokens.total;
    known.apiCost += usage.tokens.apiCost;
    totals.set(key, known);
  }
  const first = rangeStart(range, today) || firstDayOf(days);
  if (!first) {
    return [];
  }
  const periods: TokenPeriod[] = [];
  let start = dateOfDay(monthly ? `${first.slice(0, 7)}-01` : first);
  while (start <= today) {
    const key = keyOf(dayKey(start));
    const total = totals.get(key);
    periods.push({ key, start, total: total?.total ?? 0, apiCost: total?.apiCost ?? 0 });
    start = monthly
      ? new Date(start.getFullYear(), start.getMonth() + 1, 1)
      : new Date(start.getFullYear(), start.getMonth(), start.getDate() + 1);
  }
  return periods;
}

/** The earliest day of a list, as 2006-01-02; empty without any. */
export function firstDayOf(days: readonly { day: string }[]): string {
  return days.reduce((first, { day }) => (!first || day < first ? day : first), '');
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
