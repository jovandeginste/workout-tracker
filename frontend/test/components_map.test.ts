// @vitest-environment jsdom
import { beforeEach, expect, test, vi } from "vitest";

vi.mock("leaflet", async () => {
  const { leafletMock } = await import("./helpers/leaflet-mock.ts");
  return { default: leafletMock, ...leafletMock };
});

import "../src/components/map.ts";
import {
  leafletMock,
  MockLayer,
  MockMap,
  resetLeafletMock,
} from "./helpers/leaflet-mock.ts";

beforeEach(() => {
  resetLeafletMock();
  document.body.innerHTML = "";
});

function createMapElement() {
  return document.createElement("wt-map") as HTMLElement & any;
}

test("wt-map computes colors, labels, segment keys, and paused connections", () => {
  const element = createMapElement();

  expect(element.getColor(-1)).toBe("rgb(50,50,255)");
  expect(element.getColor(0)).toBe("rgb(50,50,255)");
  expect(element.getColor(0.5)).toBe("rgb(50,152,152)");
  expect(element.getColor(1)).toBe("rgb(50,255,50)");
  expect(element.getColor(2)).toBe("rgb(50,255,50)");

  expect(element.colorForSlope(0.2)).toBe("#8B0000");
  expect(element.colorForSlope(0.12)).toBe("#FF8C00");
  expect(element.colorForSlope(0.03)).toBe("#FFFF00");
  expect(element.colorForSlope(0)).toBe("#ADFF2F");
  expect(element.colorForSlope(-0.01)).toBe("#ADD8E6");
  expect(element.colorForSlope(-0.05)).toBe("#0000FF");
  expect(element.colorForSlope(-0.2)).toBe("#00008B");

  element.config = { labels: { climb: "My climb" } };
  expect(element.label("climb", "Segment")).toBe("My climb");
  expect(element.label("descent", "Segment")).toBe("Segment");
  expect(element.segmentKey({ index: 3, kind: "climb" })).toBe("climb-3");

  element.pauseSegments = [{ endIdx: 4, startIdx: 2 }];
  expect(element.connectionPaused(undefined, 3)).toBe(false);
  expect(element.connectionPaused(null, 3)).toBe(false);
  expect(element.connectionPaused(2, 3)).toBe(true);
  expect(element.connectionPaused(1, 2)).toBe(false);
  expect(element.connectionPaused(4, 5)).toBe(false);
});

test("wt-map builds tooltip rows with formatted values and skips nulls", () => {
  const element = createMapElement();
  element.preferredUnits = {
    cadence: "rpm",
    calories: "kcal",
    distance: "km",
    elevation: "m",
    heartRate: "bpm",
    power: "W",
    speed: "km/h",
    temperature: "°C",
  };
  element.workout = {
    distance: { Data: [1.5], Label: "Distance" },
    duration: { Data: [80], Label: "Duration" },
    elevation: { Data: [100], Label: "Elevation" },
    "heart-rate": { Data: [null], Label: "Heart rate" },
    position: { Data: [[50, 4]], Label: "Position" },
    slope: { Data: [0.05], Label: "Slope" },
    speed: { Data: [12.345], Label: "Speed" },
    time: { Data: [0], Label: "Time" },
  };

  const tooltip = element.getTooltip(0);
  const localTime = new Date(0).toTimeString().slice(0, 5);

  expect(tooltip.tagName).toBe("UL");
  expect(tooltip.querySelectorAll("li")).toHaveLength(6);
  expect(tooltip.textContent).toContain("Distance: 1.50 km");
  expect(tooltip.textContent).toContain("Duration: 1m 20s");
  expect(tooltip.textContent).toContain("Speed: 12.35 km/h");
  expect(tooltip.textContent).toContain("Elevation: 100 m");
  expect(tooltip.textContent).toContain("Slope: 5 %");
  expect(tooltip.textContent).toContain(`Time: ${localTime}`);
  expect(tooltip.textContent).not.toContain("Heart rate");
  expect(tooltip.querySelector("li b")?.textContent).toBe("Time");
});

test("wt-map sets and clears the hover marker", () => {
  const element = createMapElement();
  const hoverMarker = {
    bindTooltip: vi.fn(),
    closeTooltip: vi.fn(),
    openTooltip: vi.fn(),
    setLatLng: vi.fn(),
  };
  element.hoverMarker = hoverMarker;
  const attributes: Record<string, string> = {
    "data-lat": "50.1",
    "data-lng": "4.2",
    "data-title": "Start",
  };

  element.setMarker({
    getAttribute: (name: string) => attributes[name] ?? null,
  });

  expect(hoverMarker.bindTooltip).toHaveBeenCalledWith("Start");
  expect(hoverMarker.setLatLng).toHaveBeenCalledWith(["50.1", "4.2"]);
  expect(hoverMarker.openTooltip).toHaveBeenCalledTimes(1);

  element.clearMarker();
  expect(hoverMarker.closeTooltip).toHaveBeenCalledTimes(1);

  element.hoverMarker = null;
  expect(() => element.setMarker({ getAttribute: () => null })).not.toThrow();
  expect(() => element.clearMarker()).not.toThrow();
});

test("wt-map draws and clears selected segments and resets zoom", () => {
  const element = createMapElement();
  const map = new MockMap(document.createElement("div"));
  element.map = map;
  element.segmentLayerGroup = leafletMock.featureGroup();
  element.trackGroup = leafletMock.featureGroup();

  element.setSegment("ignored", {
    position: [[50, 4], null, [50.1, 4.1], [50.2, 4.2]],
  });

  expect(leafletMock.polyline).toHaveBeenCalledTimes(2);
  expect(element.segmentLayerGroup.getLayers()).toHaveLength(2);
  expect(map.layers).toContain(element.segmentLayerGroup);

  element.fitSegmentBounds();
  expect(map.lastFitBounds).toEqual({
    bounds: { kind: "bounds" },
    options: { animate: false, padding: [20, 20] },
  });

  element.clearSegment();
  expect(element.segmentLayerGroup.getLayers()).toHaveLength(0);
  expect(map.lastFitBounds).toEqual({
    bounds: { kind: "bounds" },
    options: { animate: false },
  });

  element.updateSize();
  expect(map.invalidated).toBe(true);
});

test("wt-map builds Lit templates for map annotations", () => {
  const element = createMapElement();
  element.config = { labels: {} };
  element.getAnnotationIcon = (content: HTMLElement) => ({ content });

  const flag = element.getFlagAnnotation([50, 4], "Start", "start", "tooltip");
  expect(leafletMock.marker).toHaveBeenCalled();
  const flagContent = flag.options.icon.content as HTMLElement;
  expect(flagContent.classList.contains("wt-map-flag-start")).toBe(true);
  expect(flagContent.textContent).toBe("Start");

  const pause = element.getPauseAnnotation(
    { duration: 80, index: 2, start: [50, 4] },
    "start",
  );
  const pauseContent = pause.options.icon.content as HTMLElement;
  expect(pauseContent.classList.contains("wt-map-badge-pause")).toBe(true);
  expect(pauseContent.textContent).toBe("❚❚2");
  expect(pause.tooltip.textContent).toContain("Pause 2");
  expect(pause.tooltip.textContent).toContain("1m 20s");

  const climb = element.getSegmentAnnotation(
    {
      avgSlope: 0.05,
      duration: 80,
      end: [50.1, 4.1],
      gain: 100,
      index: 1,
      kind: "climb",
      length: 1500,
      start: [50, 4],
    },
    "start",
  );
  const climbContent = climb.options.icon.content as HTMLElement;
  expect(climbContent.textContent).toBe("▲1");
  expect(climb.tooltip.textContent).toContain("1.5 km");
  expect(climb.tooltip.textContent).toContain("5%");
});

test("wt-map builds color layers and skips paused connections", () => {
  const element = createMapElement();
  element.pauseSegments = [];
  element.workout = {
    position: {
      Data: [
        [50, 4],
        [50.1, 4.1],
        [50.2, 4.2],
      ],
    },
    slope: { Data: [0.2, 0.05, 0] },
  };

  const group = element.getSlopeLayerGroup({});

  expect(group.getLayers()).toHaveLength(2);
  const colors = group
    .getLayers()
    .map((layer: MockLayer) => layer.options.color);
  expect(colors).toEqual(["#FFFF00", "#ADFF2F"]);

  const built = element.buildColorLayer(
    [[1, 2], null, [3, 4], [5, 6]],
    {},
    () => "#abc",
  );
  expect(built.getLayers()).toHaveLength(2);
});
