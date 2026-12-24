import { afterEach, expect, test, vi } from "vitest";

import {
  DAY_MS,
  MAX_TREND_BREAK_POINTS,
  average,
  averageLineData,
  canShowTrend,
  colorForType,
  detectTrendBreak,
  linearRegression,
  matchesWorkoutTypes,
  normalCDF,
  trendBreakPValue,
  trendCutoffFromPeriod,
  trendCutoffFromSince,
  trendLineData,
  trendSegments,
  variance,
  type ChartPoint,
} from "../src/trend.ts";

afterEach(() => {
  vi.useRealTimers();
});

test("colorForType is deterministic and returns palette colors", () => {
  expect(colorForType("running")).toMatch(/^#[0-9a-f]{6}$/);
  expect(colorForType("running")).toBe(colorForType("running"));
  expect(colorForType("cycling")).toMatch(/^#[0-9a-f]{6}$/);
});

test("matchesWorkoutTypes handles empty filters, exact matches, and custom types", () => {
  expect(matchesWorkoutTypes([], "running")).toBe(true);
  expect(matchesWorkoutTypes([], "other:climbing")).toBe(true);
  expect(matchesWorkoutTypes(["running"], "running")).toBe(true);
  expect(matchesWorkoutTypes(["running"], "cycling")).toBe(false);
  expect(matchesWorkoutTypes(["other"], "other:climbing")).toBe(true);
  expect(matchesWorkoutTypes(["running"], "other:climbing")).toBe(false);
});

test("average and variance describe chart points", () => {
  const points = [
    { x: 1, y: 1 },
    { x: 2, y: 2 },
    { x: 3, y: 3 },
  ];

  expect(average(points)).toBe(2);
  expect(variance(points, 2)).toBe(1);
  expect(variance([{ x: 1, y: 5 }], 5)).toBe(0);
});

test("normalCDF approximates the standard normal distribution", () => {
  expect(normalCDF(0)).toBeCloseTo(0.5, 6);
  expect(normalCDF(1.96)).toBeCloseTo(0.975, 3);
  expect(normalCDF(-1.96)).toBeCloseTo(0.025, 3);
  expect(normalCDF(10)).toBeCloseTo(1, 4);
});

test("canShowTrend requires at least three points", () => {
  expect(canShowTrend([])).toBe(false);
  expect(
    canShowTrend([
      { x: 1, y: 1 },
      { x: 2, y: 2 },
    ]),
  ).toBe(false);
  expect(
    canShowTrend([
      { x: 1, y: 1 },
      { x: 2, y: 2 },
      { x: 3, y: 3 },
    ]),
  ).toBe(true);
});

test("linearRegression computes slope, intercept, and handles vertical lines", () => {
  const points = [
    { x: 0, y: 1 },
    { x: 1, y: 3 },
    { x: 2, y: 5 },
    { x: 3, y: 7 },
  ];

  expect(linearRegression(points)).toEqual({
    baseX: 0,
    intercept: 1,
    slope: 2,
  });

  const vertical = [
    { x: 5, y: 1 },
    { x: 5, y: 2 },
    { x: 5, y: 3 },
  ];
  expect(linearRegression(vertical)).toEqual({
    baseX: 5,
    intercept: 2,
    slope: 0,
  });
});

test("trendLineData and averageLineData expose line endpoints", () => {
  const points = [
    { x: 0, y: 1 },
    { x: 1, y: 3 },
    { x: 2, y: 5 },
  ];

  expect(trendLineData(points)).toEqual([
    { x: 0, y: 1 },
    { x: 2, y: 5 },
  ]);
  expect(averageLineData(points)).toEqual([
    { x: 0, y: 3 },
    { x: 2, y: 3 },
  ]);
  expect(trendLineData(points.slice(0, 2))).toEqual([]);
  expect(averageLineData(points.slice(0, 2))).toEqual([]);
});

test("trendBreakPValue handles equal, different, and noisy groups", () => {
  const before = [
    { x: 1, y: 1 },
    { x: 2, y: 1 },
  ];
  const same = [
    { x: 3, y: 1 },
    { x: 4, y: 1 },
  ];
  const different = [
    { x: 3, y: 5 },
    { x: 4, y: 5 },
  ];

  expect(trendBreakPValue(before, same)).toBe(1);
  expect(trendBreakPValue(before, different)).toBe(0);

  const noisyBefore = [
    { x: 1, y: 9 },
    { x: 2, y: 11 },
    { x: 3, y: 10 },
  ];
  const noisyAfter = [
    { x: 4, y: 29 },
    { x: 5, y: 31 },
    { x: 6, y: 30 },
  ];
  const pValue = trendBreakPValue(noisyBefore, noisyAfter);
  expect(pValue).toBeGreaterThanOrEqual(0);
  expect(pValue).toBeLessThanOrEqual(1);
  expect(pValue).toBeLessThan(0.05);
});

test("detectTrendBreak finds a clear step break and ignores unsuitable input", () => {
  const step: ChartPoint[] = [
    { x: 1, y: 10 },
    { x: 2, y: 11 },
    { x: 3, y: 10 },
    { x: 4, y: 11 },
    { x: 5, y: 10 },
    { x: 6, y: 11 },
    { x: 7, y: 30 },
    { x: 8, y: 31 },
    { x: 9, y: 30 },
    { x: 10, y: 31 },
    { x: 11, y: 30 },
    { x: 12, y: 31 },
  ];

  expect(detectTrendBreak(step, true)).toEqual({ pivot: 6, pValue: 0 });
  expect(detectTrendBreak(step, false)).toBeNull();
  expect(detectTrendBreak(step.slice(0, 5), true)).toBeNull();

  const flat: ChartPoint[] = [
    { x: 1, y: 10 },
    { x: 2, y: 11 },
    { x: 3, y: 10 },
    { x: 4, y: 11 },
    { x: 5, y: 10 },
    { x: 6, y: 11 },
  ];
  expect(detectTrendBreak(flat, true)).toBeNull();

  const tooMany = Array.from(
    { length: MAX_TREND_BREAK_POINTS + 1 },
    (_, index) => ({ x: index, y: index % 2 }),
  );
  expect(detectTrendBreak(tooMany, true)).toBeNull();
});

test("trendSegments splits on a break and returns a trend line otherwise", () => {
  const step: ChartPoint[] = [
    { x: 1, y: 10 },
    { x: 2, y: 11 },
    { x: 3, y: 10 },
    { x: 4, y: 11 },
    { x: 5, y: 10 },
    { x: 6, y: 11 },
    { x: 7, y: 30 },
    { x: 8, y: 31 },
    { x: 9, y: 30 },
    { x: 10, y: 31 },
    { x: 11, y: 30 },
    { x: 12, y: 31 },
  ];

  expect(trendSegments(step.slice(0, 2), true)).toEqual([]);
  expect(trendSegments(step, false)).toEqual([trendLineData(step)]);
  expect(trendSegments(step, true)).toEqual([
    [
      { x: 1, y: 10.5 },
      { x: 6, y: 10.5 },
    ],
    [
      { x: 7, y: 30.5 },
      { x: 12, y: 30.5 },
    ],
  ]);

  const flat: ChartPoint[] = [
    { x: 1, y: 10 },
    { x: 2, y: 11 },
    { x: 3, y: 10 },
    { x: 4, y: 11 },
  ];
  expect(trendSegments(flat, true)).toEqual([trendLineData(flat)]);
});

test("trendCutoffFromSince parses relative periods", () => {
  const now = new Date("2026-06-15T12:00:00.000Z");
  vi.useFakeTimers();
  vi.setSystemTime(now);

  const shifted = (unit: "date" | "month" | "year", amount: number): number => {
    const date = new Date(now);
    if (unit === "year") {
      date.setFullYear(date.getFullYear() - amount);
    } else if (unit === "month") {
      date.setMonth(date.getMonth() - amount);
    } else {
      date.setDate(date.getDate() - amount);
    }
    return date.valueOf();
  };

  expect(trendCutoffFromSince("forever")).toBeNull();
  expect(trendCutoffFromSince("7 days")).toBe(shifted("date", 7));
  expect(trendCutoffFromSince("1 day")).toBe(shifted("date", 1));
  expect(trendCutoffFromSince("2 months")).toBe(shifted("month", 2));
  expect(trendCutoffFromSince("1 year")).toBe(shifted("year", 1));
  expect(trendCutoffFromSince("nonsense")).toBe(now.valueOf() - 365 * DAY_MS);
});

test("trendCutoffFromPeriod handles all, year, and day periods", () => {
  const now = new Date("2026-06-15T12:00:00.000Z");
  vi.useFakeTimers();
  vi.setSystemTime(now);

  expect(trendCutoffFromPeriod("all")).toBeNull();
  expect(trendCutoffFromPeriod("year")).toBe(
    new Date(now.getFullYear(), 0, 1).valueOf(),
  );
  expect(trendCutoffFromPeriod("30")).toBe(now.valueOf() - 30 * DAY_MS);
  expect(trendCutoffFromPeriod("90")).toBe(now.valueOf() - 90 * DAY_MS);
});
