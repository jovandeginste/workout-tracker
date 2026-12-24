// @vitest-environment jsdom
import { beforeEach, expect, test, vi } from "vitest";

const apex = vi.hoisted(() => {
  const instances: Array<{ element: HTMLElement; options: any; render: any }> =
    [];
  class MockApexCharts {
    element: HTMLElement;
    options: any;
    render = vi.fn();

    constructor(element: HTMLElement, options: any) {
      this.element = element;
      this.options = options;
      instances.push(this);
    }
  }
  return { instances, MockApexCharts };
});

vi.mock("apexcharts", () => ({ default: apex.MockApexCharts }));

import "../src/views/user/body.ts";

beforeEach(() => {
  apex.instances.length = 0;
  document.body.innerHTML = "";
});

test("wt-body-chart renders series with their types and units", () => {
  const element = document.createElement("wt-body-chart");
  element.setAttribute(
    "series",
    JSON.stringify([
      { name: "Weight", data: [[1000, 80]] },
      { name: "Trend", data: [[1000, 79]] },
    ]),
  );
  element.setAttribute("types", JSON.stringify(["scatter", "line"]));
  element.setAttribute("unit", "kg");
  element.setAttribute("height", "320");
  document.body.appendChild(element);

  expect(apex.instances).toHaveLength(1);
  const instance = apex.instances[0];
  expect(instance.render).toHaveBeenCalledTimes(1);
  expect(instance.options.chart).toMatchObject({
    height: 320,
    type: "line",
    width: "99%",
  });
  expect(instance.options.series).toEqual([
    { data: [[1000, 80]], name: "Weight", type: "scatter" },
    { data: [[1000, 79]], name: "Trend", type: "line" },
  ]);
  expect(instance.options.stroke.width).toEqual([0, 2]);
  expect(instance.options.markers.size).toEqual([3, 0]);
  expect(instance.options.legend.show).toBe(true);
  expect(instance.options.yaxis.labels.formatter(10.26)).toBe("10.3 kg");
  expect(instance.options.tooltip.y.formatter(10.266)).toBe("10.27 kg");
});

test("wt-body-chart ignores empty series and hides the legend for one series", () => {
  const empty = document.createElement("wt-body-chart");
  empty.setAttribute("series", "[]");
  document.body.appendChild(empty);
  expect(apex.instances).toHaveLength(0);

  const single = document.createElement("wt-body-chart");
  single.setAttribute("series", JSON.stringify([{ name: "Waist", data: [] }]));
  document.body.appendChild(single);
  expect(apex.instances).toHaveLength(1);
  expect(apex.instances[0].options.legend.show).toBe(false);
  expect(apex.instances[0].options.series[0].type).toBe("line");
});
