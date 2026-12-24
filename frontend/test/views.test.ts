// @vitest-environment jsdom
import { afterEach, beforeEach, expect, test, vi } from "vitest";

vi.mock("chart.js", async () => {
  const { chartJsMock } = await import("./helpers/chart-mock.ts");
  return chartJsMock;
});
vi.mock("chartjs-adapter-date-fns", () => ({}));
vi.mock("chartjs-plugin-zoom", () => ({ default: {} }));

import "../src/views/route_segments/show_stats.ts";
import "../src/views/workouts/breakdown.ts";
import "../src/views/workouts/show_stats.ts";
import type { RouteSegmentStats } from "../src/views/route_segments/show_stats.ts";
import type { WorkoutBreakdown } from "../src/views/workouts/breakdown.ts";
import type { WorkoutStats } from "../src/views/workouts/show_stats.ts";
import { MockChart } from "./helpers/chart-mock.ts";

const preferredUnits = {
  cadence: "rpm",
  calories: "kcal",
  distance: "km",
  elevation: "m",
  heartRate: "bpm",
  power: "W",
  speed: "km/h",
  temperature: "°C",
  tempo: "min/km",
};

beforeEach(() => {
  MockChart.reset();
  document.body.innerHTML = "";
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

function workoutData() {
  return {
    distance: { Data: ["0", "1", "2"], Label: "Distance" },
    duration: { Data: [0, 60, 120], Label: "Duration" },
    elevation: { Data: [100, 110, 120], Label: "Elevation" },
    "heart-rate": { Data: [120, 130, 140], Label: "Heart rate" },
    "moving-duration": { Data: [0, 60, 120], Label: "Duration" },
    position: {
      Data: [
        [50, 4],
        [50.1, 4.1],
        [50.2, 4.2],
      ],
      Label: "Position",
    },
    speed: { Data: [10, 20, 30], Label: "Speed" },
    time: { Data: [0, 60000, 120000], Label: "Time" },
  };
}

function createWorkoutStats(overrides: Partial<WorkoutStats> = {}) {
  const element = document.createElement("workout-stats") as WorkoutStats;
  Object.assign(element, {
    colorMode: "light",
    data: workoutData(),
    preferredUnits,
    translations: {
      distance: "Distance",
      "moving-duration": "Moving duration",
      "time-of-day": "Time of day",
    },
    type: "distance",
    ...overrides,
  });
  document.body.appendChild(element);
  return element;
}

function createBreakdown() {
  const element = document.createElement(
    "workout-breakdown",
  ) as WorkoutBreakdown;
  Object.assign(element, {
    data: {
      distance: { Data: ["0", "1", "2", "3"], Label: "Distance" },
      duration: { Data: [0, 60, 120, 180], Label: "Duration" },
      elevation: { Data: ["100", "105", "103", "110"], Label: "Elevation" },
      "heart-rate": { Data: [120, 125, 130, 135], Label: "Heart rate" },
      speed: { Data: ["10", "12", "11", "13"], Label: "Speed" },
      time: {
        Data: [
          "2026-01-01T10:00:00Z",
          "2026-01-01T10:01:00Z",
          "2026-01-01T10:02:00Z",
          "2026-01-01T10:03:00Z",
        ],
        Label: "Time",
      },
    },
    preferredUnits,
    translations: {
      "total-down": "Total down",
      "total-up": "Total up",
      tempo: "Tempo",
    },
  });
  document.body.appendChild(element);
  return element;
}

function segmentTrendData() {
  const day = 24 * 60 * 60 * 1000;
  const now = Date.now();
  const date = (daysAgo: number) => new Date(now - daysAgo * day).toISOString();

  return [
    { date: date(40), speed: "10", type: "running" },
    { date: date(20), speed: "12", type: "running" },
    { date: date(10), speed: "14", type: "running" },
    { date: date(40), speed: "20", type: "cycling" },
    { date: date(20), speed: "22", type: "cycling" },
    { date: date(10), speed: "24", type: "cycling" },
    { date: date(5), speed: "11", type: "" },
    { date: date(5), speed: "not-a-number", type: "running" },
  ];
}

function createRouteSegmentStats(overrides: Partial<RouteSegmentStats> = {}) {
  const element = document.createElement(
    "route-segment-stats",
  ) as RouteSegmentStats;
  Object.assign(element, {
    colorMode: "light",
    configUpdateRoute: "",
    trendBreakDetection: false,
    trendData: segmentTrendData(),
    trendPeriod: "365",
    translations: {
      cycling: "Cycling",
      resetZoom: "Reset zoom",
      running: "Running",
      speedUnit: "km/h",
      trend: "Trend",
      trendBreak: "Trend break",
      trendPeriod: "Trend period",
      trendPeriod30: "Last 30 days",
      trendPeriod90: "Last 90 days",
      trendPeriod365: "Last 365 days",
      trendPeriodAll: "All time",
      trendPeriodYear: "This calendar year",
    },
    ...overrides,
  });
  document.body.appendChild(element);
  return element;
}

test("WorkoutStats renders chart controls and builds metric datasets", async () => {
  const element = createWorkoutStats();
  await element.updateComplete;

  const chart = MockChart.instances.at(-1)!;
  expect(MockChart.instances).toHaveLength(1);
  expect(element.querySelectorAll("nav a")).toHaveLength(3);
  expect(chart.data.labels).toEqual([0, 1, 2]);
  expect(chart.data.datasets.map((dataset) => dataset.label)).toEqual([
    "Speed",
    "Elevation",
    "Heart rate",
  ]);
  expect(chart.data.datasets[0]).toMatchObject({
    data: [10, 20, 30],
    hidden: false,
    yAxisID: "speed",
  });
  expect(chart.data.datasets[2]).toMatchObject({
    hidden: true,
    yAxisID: "heart-rate",
  });

  expect(chart.options.scales.x).toMatchObject({
    max: 2,
    min: 0,
    type: "linear",
  });
  expect(chart.options.scales.x.ticks.callback(1)).toBe("1 km");
  expect(chart.options.scales.speed.ticks.callback(12.5)).toBe("12.5 km/h");
  expect(chart.options.scales.elevation.position).toBe("right");
  expect(chart.options.scales["heart-rate"].display).toBe(false);

  const map = { setMarker: vi.fn() };
  element.map = map;
  chart.options.onHover({}, [{ index: 1 }]);
  expect(map.setMarker).toHaveBeenCalledTimes(1);
});

test("WorkoutStats switches chart type and formats axis values", async () => {
  const element = createWorkoutStats();
  await element.updateComplete;

  const links = element.querySelectorAll<HTMLAnchorElement>("nav a");
  links[1].click();
  await element.updateComplete;

  expect(element.type).toBe("duration");
  const chart = MockChart.instances.at(-1)!;
  expect(chart.data.labels).toEqual([0, 60, 120]);
  expect(chart.options.scales.x.type).toBe("linear");
  expect(chart.options.scales.x.ticks.callback(120)).toBe("2m");

  links[0].click();
  await element.updateComplete;
  expect(element.type).toBe("time");
  expect(chart.options.scales.x.type).toBe("time");
  expect(chart.options.scales.x.ticks.callback(0)).toBe(
    new Date(0).toTimeString().slice(0, 5),
  );

  links[2].click();
  await element.updateComplete;
  expect(element.type).toBe("distance");
  expect(chart.options.scales.x.ticks.callback(2)).toBe("2 km");
  expect(chart.options.scales.x.ticks.callback(1.5)).toBe("1.5 km");
});

test("WorkoutStats zooms and resets the chart", async () => {
  const element = createWorkoutStats({ type: "distance" });
  await element.updateComplete;
  const chart = MockChart.instances.at(-1)!;

  element.zoomX(new Date(60000), new Date(120000));
  expect(chart.zoomScale).toHaveBeenCalledWith("x", { max: 2, min: 1 });

  element.type = "time";
  await element.updateComplete;
  element.zoomX(new Date(30000), new Date(90000));
  expect(chart.zoomScale).toHaveBeenLastCalledWith("x", {
    max: 90000,
    min: 30000,
  });

  element.resetZoom();
  expect(chart.resetZoom).toHaveBeenCalledTimes(1);

  const detached = document.createElement("workout-stats") as WorkoutStats;
  expect(() => detached.zoomX(0, 1)).not.toThrow();
  expect(() => detached.resetZoom()).not.toThrow();
});

test("WorkoutStats formats tooltips and handles legend clicks", async () => {
  const element = createWorkoutStats();
  await element.updateComplete;
  const chart = MockChart.instances.at(-1)!;

  const legend = { chart };
  const meta = { hidden: null, yAxisID: "speed" };
  chart.getDatasetMeta.mockReturnValue(meta);
  chart.options.plugins.legend.onClick(
    {},
    { datasetIndex: 0, hidden: false },
    legend,
  );
  expect(chart.options.scales.speed.display).toBe(false);
  expect(meta.hidden).toBe(true);
  expect(chart.update).toHaveBeenCalled();

  const titleX = new Date("2026-01-01T10:00:00Z").valueOf();
  expect(
    chart.options.plugins.tooltip.callbacks.title([{ parsed: { x: titleX } }]),
  ).toBe(`${titleX.toFixed(2)} km`);
  expect(
    chart.options.plugins.tooltip.callbacks.label({
      dataset: { label: "Speed", yAxisID: "speed" },
      formattedValue: "10",
      raw: 12.5,
    }),
  ).toBe("Speed: 12.5 km/h");
});

test("WorkoutBreakdown renders headers, rows, and interval links", async () => {
  const element = createBreakdown();
  await element.updateComplete;

  expect(element.hiddenClasses("distance")).toBe("");
  expect(element.hiddenClasses("duration")).toBe("hidden lg:table-cell");
  expect(element.hiddenClasses("heart-rate")).toBe("hidden xl:table-cell");

  const headers: Array<string | undefined> = [];
  for (const th of element.querySelectorAll("thead th")) {
    headers.push(th.textContent?.trim());
  }
  expect(headers).toEqual([
    "",
    "",
    "Distance",
    "Duration",
    "Speed",
    "Tempo",
    "Total up",
    "Total down",
    "Heart rate",
  ]);

  const rows = Array.from(element.querySelectorAll("tbody tr"));
  expect(rows).toHaveLength(4);
  expect(rows[0].textContent).toContain("0s");
  expect(rows[0].textContent).toContain("10.00 km/h");
  expect(rows[0].textContent).toContain("6:00");
  expect(rows[0].textContent).toContain("120 bpm");

  const links = Array.from(element.querySelectorAll("nav a"));
  expect(links.map((link) => link.textContent?.trim())).toEqual([
    "1 km",
    "2 km",
  ]);
  expect(links[0].className).toContain("bg-indigo-500");
  expect(links[1].className).not.toContain("bg-indigo-500");
});

test("WorkoutBreakdown converts interval speeds and selects rows", async () => {
  const element = createBreakdown();
  await element.updateComplete;
  const mapEl = {
    clearSegment: vi.fn(),
    fitSegmentBounds: vi.fn(),
    setSegment: vi.fn(),
  };
  const chartEl = { resetZoom: vi.fn(), zoomX: vi.fn() };
  element.mapEl = mapEl;
  element.chartEl = chartEl;

  expect(
    element.intervalSpeed({
      distance: ["0", "1"],
      duration: [0, 3600],
    }),
  ).toEqual({ pace: 3600, speed: 1 });
  expect(element.intervalSpeed({ speed: [10, 20] })).toEqual({
    pace: 240,
    speed: 15,
  });
  expect(element.intervalSpeed({})).toEqual({ pace: 0, speed: 0 });

  const row = element.querySelector<HTMLTableRowElement>("tbody tr")!;
  row.click();
  expect(mapEl.fitSegmentBounds).toHaveBeenCalledTimes(1);
  expect(mapEl.setSegment).toHaveBeenCalledWith("", expect.any(Object));
  expect(chartEl.zoomX).toHaveBeenCalledTimes(1);
  expect(row.classList.contains("active")).toBe(true);

  row.click();
  expect(mapEl.clearSegment).toHaveBeenCalledTimes(1);
  expect(chartEl.resetZoom).toHaveBeenCalledTimes(1);
  expect(row.classList.contains("active")).toBe(false);
});

test("WorkoutBreakdown selects a different interval", async () => {
  const element = createBreakdown();
  await element.updateComplete;
  element.mapEl = { clearSegment: vi.fn(), fitSegmentBounds: vi.fn() };
  element.chartEl = { resetZoom: vi.fn(), zoomX: vi.fn() };

  const links = element.querySelectorAll<HTMLAnchorElement>("nav a");
  links[1].click();
  await element.updateComplete;

  expect(element.intervalDistance).toBe(2);
  expect((element as any).tableData()).toHaveLength(2);
});

test("RouteSegmentStats builds scatter and trend datasets", async () => {
  const element = createRouteSegmentStats();
  await element.updateComplete;
  const chart = MockChart.instances.at(-1)!;

  expect(MockChart.register).toHaveBeenCalled();
  expect(chart.data.datasets.map((dataset) => dataset.label)).toEqual([
    "Cycling",
    "__trend:cycling:0",
    "Running",
    "__trend:running:0",
    "unknown",
  ]);
  const running = chart.data.datasets[2] as {
    data: Array<{ x: number; y: number }>;
    showLine: boolean;
    trendGroup: string;
  };
  expect(running.trendGroup).toBe("running");
  expect(running.showLine).toBe(false);
  expect(running.data.map((point) => point.y)).toEqual([10, 12, 14]);
  expect(chart.options.scales.y.ticks.callback(12.345)).toBe("12.3 km/h");
  expect(
    chart.options.plugins.legend.labels.filter({ text: "__trend:running:0" }),
  ).toBe(false);
  expect(chart.options.plugins.legend.labels.filter({ text: "Running" })).toBe(
    true,
  );
  expect(
    chart.options.plugins.tooltip.filter({
      dataset: { label: "__trend:running:0" },
    }),
  ).toBe(false);
  expect(
    chart.options.plugins.tooltip.callbacks.label({
      dataset: { label: "Running" },
      raw: { y: 12.345 },
    }),
  ).toBe("Running: 12.3 km/h");
});

test("RouteSegmentStats updates preferences and controls the chart", async () => {
  const fetchMock = vi.fn().mockResolvedValue({ ok: true });
  vi.stubGlobal("fetch", fetchMock);
  const element = createRouteSegmentStats({
    configUpdateRoute: "/profile/route-segment-config",
  });
  await element.updateComplete;
  const chart = MockChart.instances.at(-1)!;

  const periodSelect =
    element.querySelector<HTMLSelectElement>("#trend-period")!;
  periodSelect.value = "30";
  periodSelect.dispatchEvent(new Event("change", { bubbles: true }));
  await element.updateComplete;
  expect(element.trendPeriod).toBe("30");
  expect(fetchMock).toHaveBeenCalledWith(
    "/profile/route-segment-config",
    expect.objectContaining({
      body: new URLSearchParams({ route_segment_trend_period: "30" }),
      method: "POST",
    }),
  );

  const breakSelect = element.querySelector<HTMLSelectElement>(
    "#trend-break-detection",
  )!;
  breakSelect.value = "break";
  breakSelect.dispatchEvent(new Event("change", { bubbles: true }));
  await element.updateComplete;
  expect(element.trendBreakDetection).toBe(true);
  expect(fetchMock).toHaveBeenCalledWith(
    "/profile/route-segment-config",
    expect.objectContaining({
      body: new URLSearchParams({
        route_segment_trend_break_detection: "true",
      }),
    }),
  );

  const resetButton = element.querySelector<HTMLButtonElement>("button")!;
  const currentChart = MockChart.instances.at(-1)!;
  resetButton.click();
  expect(currentChart.resetZoom).toHaveBeenCalledTimes(1);

  const detached = document.createElement(
    "route-segment-stats",
  ) as RouteSegmentStats;
  expect(() => detached.resetZoom()).not.toThrow();
});

test("RouteSegmentStats toggles grouped legend visibility and hidden groups", async () => {
  const element = createRouteSegmentStats();
  await element.updateComplete;
  const chart = MockChart.instances.at(-1)!;
  chart.isDatasetVisible.mockImplementation(
    (index: number) => !chart.data.datasets[index]?.hidden,
  );
  const legend = { chart };

  chart.options.plugins.legend.onClick(
    {},
    { datasetIndex: 0, text: "Cycling" },
    legend,
  );

  expect(chart.setDatasetVisibility).toHaveBeenCalledWith(0, false);
  expect(chart.setDatasetVisibility).toHaveBeenCalledWith(1, false);
  expect(chart.update).toHaveBeenCalledTimes(1);
  expect((element as any).hiddenTrendGroups.has("cycling")).toBe(true);

  chart.isDatasetVisible.mockReturnValue(false);
  (element as any).syncHiddenTrendGroups();
  expect((element as any).hiddenTrendGroups.has("cycling")).toBe(true);
});
