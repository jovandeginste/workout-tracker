// @vitest-environment jsdom
import { beforeEach, expect, test, vi } from "vitest";

vi.mock("leaflet", async () => {
  const { leafletMock } = await import("./helpers/leaflet-mock.ts");
  return { default: leafletMock, ...leafletMock };
});
vi.mock("leaflet.heat", () => ({
  HeatLayer: heatMock.MockHeatLayer,
}));
vi.mock("leaflet.markercluster", () => ({}));
vi.mock("leaflet.markercluster/dist/leaflet.markercluster", () => ({}));
vi.mock("leaflet/dist/leaflet.css", () => ({}));
vi.mock("leaflet.markercluster/dist/MarkerCluster.css", () => ({}));
vi.mock("leaflet.markercluster/dist/MarkerCluster.Default.css", () => ({}));

const heatMock = vi.hoisted(() => {
  const instances: Array<{
    data: unknown;
    config: any;
    addTo: ReturnType<typeof vi.fn>;
  }> = [];
  class MockHeatLayer {
    data: unknown;
    config: any;
    addTo = vi.fn();

    constructor(data: unknown, config: any) {
      this.data = data;
      this.config = config;
      instances.push(this);
    }
  }
  return { instances, MockHeatLayer };
});

import "../src/views/user/heatmap.ts";
import {
  leafletMock,
  MockMap,
  resetLeafletMock,
} from "./helpers/leaflet-mock.ts";

beforeEach(() => {
  resetLeafletMock();
  heatMock.instances.length = 0;
  document.body.innerHTML = "";
  (globalThis as any).geoJson2heat = (geojson: {
    features: Array<{ geometry: { coordinates: number[] } }>;
  }) =>
    geojson.features.map((feature) => [
      feature.geometry.coordinates[1],
      feature.geometry.coordinates[0],
      1,
    ]);
});

function setupHeatmap() {
  document.body.innerHTML = `
    <div id="heatmap-filter">
      <input type="checkbox" name="type" value="cycling" checked />
      <input type="checkbox" name="equipment" value="5" checked />
      <input type="checkbox" name="username" value="bob" checked />
      <select name="since"><option value="year" selected>year</option></select>
    </div>
  `;
  const element = document.createElement("wt-heatmap") as HTMLElement & any;
  element.setAttribute(
    "api-workouts-coordinates-route",
    JSON.stringify("/api/coords"),
  );
  element.setAttribute(
    "api-workouts-centers-route",
    JSON.stringify("/api/centers"),
  );
  element.setAttribute(
    "i18n",
    JSON.stringify({
      aerial: "Aerial",
      markers: "Markers",
      "only-visited": "Only visited",
      streets: "Streets",
    }),
  );
  element.setAttribute("types", JSON.stringify(["running"]));
  element.setAttribute("equipment", JSON.stringify([2]));
  element.setAttribute("usernames", JSON.stringify(["alice"]));
  element.setAttribute("since", "month");
  document.body.appendChild(element);
  return element;
}

test("wt-heatmap loads coordinates, centers, and renders controls", async () => {
  const fetchMock = vi.fn(async (url: string) => ({
    json: async () =>
      url.includes("coords")
        ? {
            results: {
              features: [{ geometry: { coordinates: [4.35, 50.85] } }],
            },
          }
        : {
            results: {
              features: [
                {
                  geometry: { coordinates: [4.35, 50.85], type: "Point" },
                  properties: { details: "<b>Details</b>" },
                  type: "Feature",
                },
              ],
            },
          },
  }));
  vi.stubGlobal("fetch", fetchMock);
  vi.stubGlobal("requestAnimationFrame", (callback: FrameRequestCallback) => {
    callback(0);
    return 0;
  });

  const element = setupHeatmap();

  await vi.waitFor(() => expect(heatMock.instances.length).toBeGreaterThan(0));

  expect(leafletMock.map).toHaveBeenCalledWith(element, {
    fadeAnimation: false,
  });
  const map = MockMap.instances[0];
  expect(leafletMock.markerClusterGroup).toHaveBeenCalledWith({
    showCoverageOnHover: false,
  });
  expect(leafletMock.icon).toHaveBeenCalled();
  expect(leafletMock.geoJson).toHaveBeenCalledWith(
    expect.objectContaining({ features: expect.any(Array) }),
    expect.objectContaining({ onEachFeature: expect.any(Function) }),
  );
  expect(map.lastFitBounds).toEqual({
    bounds: { cluster: true },
    options: undefined,
  });
  expect(heatMock.instances).toHaveLength(1);
  expect(heatMock.instances[0].data).toEqual([[50.85, 4.35, 1]]);
  expect(heatMock.instances[0].config).toEqual({ blur: 15, radius: 10 });

  expect(fetchMock).toHaveBeenNthCalledWith(
    1,
    "/api/coords?type=running&equipment=2&username=alice&since=month",
    { headers: { Accept: "application/json" }, method: "GET" },
  );
  expect(fetchMock).toHaveBeenNthCalledWith(
    2,
    "/api/centers?type=running&equipment=2&username=alice&since=month",
    { headers: { Accept: "application/json" }, method: "GET" },
  );

  const onlyTrace = document.getElementById("onlyTrace") as HTMLInputElement;
  onlyTrace.checked = true;
  onlyTrace.dispatchEvent(new Event("input"));
  expect(heatMock.instances.at(-1)?.config).toEqual({
    blur: 1,
    gradient: { 0: "blue" },
    minOpacity: 1,
    radius: 1,
  });
  expect((document.getElementById("radius") as HTMLInputElement).disabled).toBe(
    true,
  );

  map.invalidated = false;
  element.updateSize();
  expect(map.invalidated).toBe(true);

  const filterInput = document.querySelector(
    '#heatmap-filter input[name="type"]',
  ) as HTMLInputElement;
  filterInput.dispatchEvent(new Event("change", { bubbles: true }));
  await vi.waitFor(() => expect(fetchMock).toHaveBeenCalledTimes(4));
  expect(fetchMock).toHaveBeenLastCalledWith(
    "/api/centers?type=cycling&equipment=5&username=bob&since=year",
    { headers: { Accept: "application/json" }, method: "GET" },
  );
});

test("wt-heatmap skips initialization when the map already exists", async () => {
  const fetchMock = vi.fn();
  vi.stubGlobal("fetch", fetchMock);
  const element = document.createElement("wt-heatmap") as HTMLElement & any;
  element.innerHTML = '<div class="leaflet-container"></div>';
  element.setAttribute(
    "api-workouts-coordinates-route",
    JSON.stringify("/api/coords"),
  );
  element.setAttribute(
    "api-workouts-centers-route",
    JSON.stringify("/api/centers"),
  );
  element.setAttribute("i18n", "{}");
  document.body.appendChild(element);

  await Promise.resolve();
  expect(leafletMock.map).not.toHaveBeenCalled();
  expect(fetchMock).not.toHaveBeenCalled();
});
