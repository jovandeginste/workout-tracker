// @vitest-environment jsdom
import { afterEach, beforeEach, expect, test, vi } from "vitest";

const apex = vi.hoisted(() => {
  const instances: Array<{
    element: HTMLElement;
    options: any;
    render: ReturnType<typeof vi.fn>;
    updateOptions: ReturnType<typeof vi.fn>;
    updateSeries: ReturnType<typeof vi.fn>;
  }> = [];
  class MockApexCharts {
    element: HTMLElement;
    options: any;
    render = vi.fn();
    updateOptions = vi.fn();
    updateSeries = vi.fn();

    constructor(element: HTMLElement, options: any) {
      this.element = element;
      this.options = options;
      instances.push(this);
    }
  }
  return { instances, MockApexCharts };
});

vi.mock("apexcharts", () => ({ default: apex.MockApexCharts }));

import "../src/views/user/statistics.ts";

beforeEach(() => {
  apex.instances.length = 0;
  document.body.innerHTML = "";
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
});

function statStats() {
  return {
    buckets: {
      other: {
        buckets: {
          "2026-01-01": {
            bucket: "2026-01-01",
            distance: "2 nm",
            distanceUnit: "nm",
            duration: 600,
            durationSeconds: 600,
            elevationUp: 50,
            isNautical: true,
            localDistance: "2 nm",
            localUp: "50 m",
            speed: "5 kn",
            speedUnit: "kn",
          },
        },
        localWorkoutType: "<b>Other</b>",
      },
      running: {
        buckets: {
          "2026-02-01": {
            bucket: "2026-02-01",
            distance: "5 km",
            distanceUnit: "km",
            duration: 0,
            durationSeconds: 0,
            elevationUp: 120,
            isNautical: false,
            localDistance: "5 km",
            localUp: "120 m",
            speed: "12 km/h",
            speedUnit: "km/h",
          },
          "2026-01-01": {
            bucket: "2026-01-01",
            distance: "10 km",
            distanceUnit: "km",
            duration: 3600,
            durationSeconds: 3600,
            elevationUp: 100,
            isNautical: false,
            localDistance: "10 km",
            localUp: "100 m",
            speed: "10 km/h",
            speedUnit: "km/h",
          },
        },
        localWorkoutType: "Running",
      },
    },
  };
}

function preferredUnits() {
  return {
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
}

function createStat(attributes: Record<string, string>) {
  const element = document.createElement("wt-stat") as HTMLElement & any;
  for (const [name, value] of Object.entries(attributes)) {
    element.setAttribute(name, value);
  }
  document.body.appendChild(element);
  return element;
}

test("wt-stat builds distance series with standard and nautical axes", () => {
  createStat({
    "chart-type": "bar",
    per: "year",
    "preferred-units": JSON.stringify(preferredUnits()),
    stats: JSON.stringify(statStats()),
    type: "localDistance",
    "workout-types": JSON.stringify(["running", "other"]),
  });

  expect(apex.instances).toHaveLength(1);
  const options = apex.instances[0].options;
  expect(options.chart.type).toBe("bar");
  expect(options.stroke).toEqual({ width: 0 });
  expect(options.tooltip.x.format).toBe("yyyy");
  expect(options.legend.formatter("other")).toBe("&lt;b&gt;Other&lt;/b&gt;");
  expect(options.tooltip.y).toHaveLength(2);
  expect(options.tooltip.y[0].title.formatter("running")).toBe("Running: ");
  expect(
    options.tooltip.y[0].formatter(10, {
      dataPointIndex: 0,
      seriesIndex: 0,
      w: {
        config: {
          series: [{ data: [{ unit: "km" }] }],
        },
      },
    }),
  ).toBe("10 km");
  expect(options.series).toHaveLength(2);
  const running = options.series.find(
    (series: any) => series.name === "running",
  );
  expect(running.data.map((point: any) => point.y)).toEqual([10, 5]);
  expect(running.data.map((point: any) => point.x)).toEqual([
    "2026-01-01",
    "2026-02-01",
  ]);
  expect(running.data[0].unit).toBe("km");
  expect(options.yaxis).toHaveLength(2);
  expect(options.yaxis[0].labels.formatter(5.67)).toBe("5.7 nm");
  expect(options.yaxis[0].opposite).toBe(true);
  expect(options.yaxis[1].labels.formatter(12.34)).toBe("12.3 km");
});

test("wt-stat configures duration series and filters empty duration buckets", () => {
  const element = createStat({
    "filter-no-duration": "",
    "preferred-units": JSON.stringify(preferredUnits()),
    stats: JSON.stringify(statStats()),
    type: "durationSeconds",
    "workout-types": JSON.stringify(["running"]),
  });

  const options = apex.instances[0].options;
  expect(options.chart.type).toBe("line");
  expect(options.stroke).toEqual({ curve: "straight", width: 2 });
  expect(options.tooltip.x.format).toBe("MMM 'yy");
  expect(options.tooltip.y.formatter(80)).toBe("1m 20s");
  expect(options.yaxis[0].labels.formatter(80)).toBe("1m 20s");
  expect(options.series).toHaveLength(1);
  expect(options.series[0].data).toHaveLength(1);
  expect(element.seriesLabel("running")).toBe("Running");
  expect(element.seriesLabel("missing")).toBe("missing");
  expect(element.getValueUnit({ speedUnit: "km/h" })).toBe("km/h");
});

test("wt-stat configures elevation series and warns when stats are missing", () => {
  const warn = vi.spyOn(console, "warn").mockImplementation(() => {});
  createStat({
    "preferred-units": JSON.stringify(preferredUnits()),
    stats: JSON.stringify({
      buckets: {
        running: {
          buckets: {
            "2026-01-01": {
              bucket: "2026-01-01",
              durationSeconds: 60,
              elevationUp: 12.6,
              localUp: "12.6 m",
            },
          },
          localWorkoutType: "Running",
        },
      },
    }),
    type: "localUp",
  });

  const options = apex.instances[0].options;
  expect(options.series[0].isNautical).toBe(false);
  expect(options.yaxis[0].labels.formatter(12.6)).toBe("13 m");

  const missing = createStat({ type: "localDistance" });
  expect(missing).toBeTruthy();
  expect(apex.instances).toHaveLength(1);
  expect(warn).toHaveBeenCalledWith("No stats provided for WtStatistic");
});

function createTrendChart(attributes: Record<string, string> = {}) {
  const container = document.createElement("div");
  container.className = "inner-form";
  const selector = document.createElement("select");
  selector.name = "trend-break-detection";
  selector.innerHTML =
    '<option value="trend">trend</option><option value="break">break</option>';
  container.appendChild(selector);
  document.body.appendChild(container);

  const element = document.createElement(
    "route-segment-trend-stat",
  ) as HTMLElement & any;
  const day = 24 * 60 * 60 * 1000;
  const date = (daysAgo: number) =>
    new Date(Date.now() - daysAgo * day).toISOString();
  const trendData = [
    { date: date(40), speed: "10", type: "running", segmentName: "A" },
    { date: date(20), speed: "12", type: "running", segmentName: "<B>" },
    { date: date(10), speed: "14", type: "running" },
    { date: "not-a-date", speed: "10", type: "running" },
    { date: date(5), speed: "not-a-number", type: "running" },
    { date: date(30), speed: "8", type: "" },
  ];
  const defaults: Record<string, string> = {
    "config-update-route": "/profile/route-segment-config",
    since: "1 year",
    "speed-unit": "km/h",
    translations: JSON.stringify({
      date: "Date",
      running: "Running",
      segment: "Segment",
      trend: "Trend",
    }),
    "trend-data": JSON.stringify(trendData),
    "workout-types": JSON.stringify(["running", "unknown"]),
  };
  for (const [name, value] of Object.entries({ ...defaults, ...attributes })) {
    element.setAttribute(name, value);
  }
  container.appendChild(element);
  return { container, element, selector };
}

test("route-segment-trend-stat builds segments and filters invalid points", () => {
  const { container, element, selector } = createTrendChart();
  const chart = apex.instances.at(-1)!;
  const series = (element as any).getSeriesData();

  expect(chart.render).toHaveBeenCalledTimes(1);
  expect(series).toHaveLength(3);
  expect(series[0]).toMatchObject({
    color: expect.any(String),
    name: "Running",
    type: "scatter",
  });
  expect(series[0].data.map((point: any) => point.y)).toEqual([10, 12, 14]);
  expect(series[1]).toMatchObject({
    name: "Running (Trend)",
    type: "line",
  });
  expect(series[2]).toMatchObject({
    name: "unknown",
    type: "scatter",
  });

  const points = (element as any).pointsByType();
  expect(points.running).toHaveLength(3);
  expect(points.unknown).toHaveLength(1);
  expect(points.running[0].segmentName).toBe("A");

  const options = (element as any).getChartOptions(series);
  expect(options.colors).toEqual(series.map((item: any) => item.color));
  expect(options.yaxis.labels.formatter(12.345)).toBe("12.3 km/h");
  expect(
    options.tooltip.custom({
      dataPointIndex: 99,
      seriesIndex: 0,
      w: { config: { series } },
    }),
  ).toBe("");
  const tooltip = options.tooltip.custom({
    dataPointIndex: 1,
    seriesIndex: 0,
    w: { config: { series } },
  });
  expect(tooltip).toBeInstanceOf(HTMLElement);
  const tooltipText = tooltip.textContent.replace(/\s+/g, " ");
  expect(tooltipText).toContain("Running");
  expect(tooltipText).toContain("Segment: <B>");
  expect(tooltipText).toContain("12.0 km/h");

  expect(selector.dataset.bound).toBe("true");
  const updateSpy = vi.fn();
  element.updateTrendBreakDetection = updateSpy;
  selector.value = "break";
  selector.dispatchEvent(new Event("change"));
  expect(updateSpy).toHaveBeenCalledWith(true, true);
  expect(container.querySelectorAll("route-segment-trend-stat")).toHaveLength(
    1,
  );
});

test("route-segment-trend-stat saves trend break preference", async () => {
  const fetchMock = vi.fn().mockResolvedValue({ ok: true });
  vi.stubGlobal("fetch", fetchMock);
  const { element } = createTrendChart();
  const chart = apex.instances.at(-1)!;

  await element.updateTrendBreakDetection(true, true);

  expect(element.trendBreakDetection).toBe(true);
  expect(chart.updateOptions).toHaveBeenCalledWith(
    { colors: expect.any(Array) },
    false,
    false,
  );
  expect(chart.updateSeries).toHaveBeenCalledWith(expect.any(Array));
  expect(fetchMock).toHaveBeenCalledWith(
    "/profile/route-segment-config",
    expect.objectContaining({
      body: new URLSearchParams({
        route_segment_trend_break_detection: "true",
      }),
      method: "POST",
    }),
  );

  const calls = fetchMock.mock.calls.length;
  await element.updateTrendBreakDetection(false, false);
  expect(fetchMock).toHaveBeenCalledTimes(calls);
});

test("route-segment-trend-stat skips the chart when there is no data", () => {
  const element = document.createElement(
    "route-segment-trend-stat",
  ) as HTMLElement;
  element.setAttribute("trend-data", "[]");
  document.body.appendChild(element);
  expect(apex.instances).toHaveLength(0);
});

function createPaceStat(attributes: Record<string, string> = {}) {
  const element = document.createElement(
    "wt-distance-pace-stat",
  ) as HTMLElement & any;
  const defaults: Record<string, string> = {
    points: JSON.stringify([
      {
        date: "2026-01-01",
        distance: "1000",
        localType: "Running",
        speed: "10",
        type: "running",
      },
      {
        date: "2026-01-02",
        distance: "2000",
        speed: "8",
        type: "running",
      },
      {
        date: "2026-01-03",
        distance: "1609.344",
        localType: "Cycling",
        speed: "12",
        type: "cycling",
      },
      { date: "bad", distance: "bad", speed: "10", type: "running" },
      { date: "2026-01-04", distance: "1000", speed: "0", type: "running" },
    ]),
    "preferred-units": JSON.stringify({
      distance: "mi",
      tempo: "min/mi",
    }),
    translations: JSON.stringify({
      date: "Date",
      distance: "Distance",
      pace: "Pace",
    }),
  };
  for (const [name, value] of Object.entries({ ...defaults, ...attributes })) {
    element.setAttribute(name, value);
  }
  document.body.appendChild(element);
  return element;
}

test("wt-distance-pace-stat converts points to local distance and pace", () => {
  const element = createPaceStat();
  const chart = apex.instances.at(-1)!;

  expect(chart.render).toHaveBeenCalledTimes(1);
  expect(element.distanceUnit()).toBe("mi");
  expect(element.tempoUnit()).toBe("min/mi");
  expect(element.metersPerUnit()).toBe(1609.344);
  expect(element.formatPace(360)).toBe("6:00");
  expect(element.formatPace(65)).toBe("1:05");
  expect(element.formatPace(0)).toBe("");
  expect(element.formatPace(Infinity)).toBe("");

  const series = element.getSeriesData();
  expect(series).toHaveLength(2);
  const running = series.find((serie: any) => serie.name === "Running");
  expect(running.data).toHaveLength(2);
  expect(running.data[0].x).toBeCloseTo(1000 / 1609.344);
  expect(running.data[0].y).toBeCloseTo(1609.344 / 10);
  const cycling = series.find((serie: any) => serie.name === "Cycling");
  expect(cycling.data[0].x).toBeCloseTo(1);

  const options = element.getChartOptions(series);
  expect(options.chart.type).toBe("scatter");
  expect(options.xaxis.title.text).toBe("Distance (mi)");
  expect(options.xaxis.labels.formatter(1.234)).toBe("1.2");
  expect(options.yaxis.reversed).toBe(true);
  expect(options.yaxis.title.text).toBe("Pace (min/mi)");
  expect(options.yaxis.labels.formatter(360)).toBe("6:00");

  const tooltip = options.tooltip.custom({
    dataPointIndex: 0,
    seriesIndex: 0,
    w: { config: { series } },
  });
  expect(tooltip).toBeInstanceOf(HTMLElement);
  const tooltipText = tooltip.textContent.replace(/\s+/g, " ");
  expect(tooltipText).toContain("Running");
  expect(tooltipText).toContain("Date:");
  expect(tooltipText).toContain("Distance: 0.6 mi");
  expect(tooltipText).toContain("Pace: 2:41 min/mi");
});

test("wt-distance-pace-stat defaults to kilometers and skips empty data", () => {
  const empty = createPaceStat({ points: "[]", "preferred-units": "{}" });
  expect(apex.instances).toHaveLength(0);
  expect(empty.distanceUnit()).toBe("km");
  expect(empty.tempoUnit()).toBe("min/km");
  expect(empty.metersPerUnit()).toBe(1000);

  const invalid = createPaceStat({
    points: JSON.stringify([
      { date: "2026-01-01", distance: "1000", speed: "0", type: "running" },
    ]),
  });
  expect(apex.instances).toHaveLength(0);
  expect(invalid.getSeriesData()).toEqual([]);
});
