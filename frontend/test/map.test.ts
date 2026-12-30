import { beforeEach, expect, test, vi } from "vitest";

vi.mock("leaflet", async () => {
  const { leafletMock } = await import("./helpers/leaflet-mock.ts");
  return { default: leafletMock, ...leafletMock };
});

import { aerialLayer, endpointMarker, streetLayer } from "../src/map.ts";
import { leafletMock, resetLeafletMock } from "./helpers/leaflet-mock.ts";

beforeEach(() => {
  resetLeafletMock();
});

test("streetLayer creates the configured OpenStreetMap tile layer", () => {
  const layer = streetLayer();

  expect(leafletMock.tileLayer).toHaveBeenCalledWith(
    "https://tile.openstreetmap.org/{z}/{x}/{y}.png",
    {
      attribution:
        '&copy; <a href="http://www.openstreetmap.org/copyright">OpenStreetMap</a>',
      className: "map-tiles",
    },
  );
  expect(layer).toMatchObject({ kind: "tileLayer" });
});

test("aerialLayer creates the Esri imagery tile layer", () => {
  const layer = aerialLayer();

  expect(leafletMock.tileLayer).toHaveBeenCalledWith(
    "https://server.arcgisonline.com/ArcGIS/rest/services/World_Imagery/MapServer/tile/{z}/{y}/{x}",
    { attribution: "Powered by Esri" },
  );
  expect(layer).toMatchObject({ kind: "tileLayer" });
});

test("endpointMarker creates a filled circle marker", () => {
  const point = [50.85, 4.35];
  const marker = endpointMarker(point, "red");

  expect(leafletMock.circleMarker).toHaveBeenCalledWith(point, {
    color: "red",
    fill: true,
    fillColor: "red",
    fillOpacity: 1,
    radius: 6,
  });
  expect(marker).toMatchObject({ kind: "marker", point });
});
