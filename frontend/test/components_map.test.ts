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

  expect(tooltip).toContain("<b>Distance</b>: 1.50 km");
  expect(tooltip).toContain("<b>Duration</b>: 1m 20s");
  expect(tooltip).toContain("<b>Speed</b>: 12.35 km/h");
  expect(tooltip).toContain("<b>Elevation</b>: 100 m");
  expect(tooltip).toContain("<b>Slope</b>: 5 %");
  expect(tooltip).toContain(`<b>Time</b>: ${localTime}`);
  expect(tooltip).not.toContain("Heart rate");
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
