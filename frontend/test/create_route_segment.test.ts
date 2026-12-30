// @vitest-environment jsdom
import { beforeEach, expect, test, vi } from "vitest";

vi.mock("leaflet", async () => {
  const { leafletMock } = await import("./helpers/leaflet-mock.ts");
  return { default: leafletMock, ...leafletMock };
});

import "../src/views/workouts/create_route_segment.ts";
import type { MockMap } from "./helpers/leaflet-mock.ts";
import {
  leafletMock,
  MockMap as MockMapClass,
  resetLeafletMock,
} from "./helpers/leaflet-mock.ts";

beforeEach(() => {
  resetLeafletMock();
  document.body.innerHTML = `
    <input id="start" value="1"><span id="start-show"></span>
    <input id="end" value="2"><span id="end-show"></span>
    <span id="distance-show"></span>
  `;
});

function createElement() {
  const element = document.createElement(
    "create-route-segment-map",
  ) as HTMLElement & any;
  element.setAttribute("map-center", JSON.stringify([50, 4]));
  element.setAttribute(
    "map-points",
    JSON.stringify([
      { lat: 50, lng: 4, distance: 0 },
      { lat: 50.001, lng: 4.001, distance: 100 },
      { lat: 50.002, lng: 4.002, distance: 250 },
      { lat: 50.003, lng: 4.003, distance: 400 },
    ]),
  );
  document.body.appendChild(element);
  return element;
}

test("create-route-segment-map draws the route and updates selection", () => {
  const element = createElement();
  const map = MockMapClass.instances.at(-1)!;

  expect(element.startMarker).toBeTruthy();
  expect(element.endMarker).toBeTruthy();
  expect(element.baseLine).toBeTruthy();
  expect(element.usedLine).toBeTruthy();
  expect(map.center).toEqual([50, 4]);
  expect(map.zoom).toBe(15);
  expect(leafletMock.tileLayer).toHaveBeenCalled();
  expect(map.lastFitBounds).toEqual({
    bounds: { kind: "bounds" },
    options: { animate: false },
  });

  element.updateAll();
  expect(document.getElementById("start-show")!.textContent).toBe("1");
  expect(document.getElementById("end-show")!.textContent).toBe("2");
  expect(document.getElementById("distance-show")!.textContent).toBe(
    "100.00 m",
  );
  expect(element.usedLine.points).toEqual([
    [50, 4],
    [50.001, 4.001],
  ]);

  const start = document.getElementById("start") as HTMLInputElement;
  const end = document.getElementById("end") as HTMLInputElement;
  start.value = "3";
  end.value = "4";
  element.updateStart();
  expect(document.getElementById("distance-show")!.textContent).toBe(
    "150.00 m",
  );

  start.value = "4";
  end.value = "2";
  element.updateStart();
  expect(end.value).toBe("4");
  expect(document.getElementById("end-show")!.textContent).toBe("4");
  expect(document.getElementById("distance-show")!.textContent).toBe("0.00 m");
  expect(element.startMarker.point).toMatchObject({ lat: 50.003, lng: 4.003 });
  expect(element.endMarker.point).toMatchObject({ lat: 50.003, lng: 4.003 });
});

test("create-route-segment-map does not build a map without points", () => {
  const element = document.createElement(
    "create-route-segment-map",
  ) as HTMLElement;
  element.setAttribute("map-points", "[]");
  document.body.appendChild(element);

  expect(MockMapClass.instances).toHaveLength(0);
});

test("create-route-segment-map adjusts start when end precedes it", () => {
  const element = createElement();
  const start = document.getElementById("start") as HTMLInputElement;
  const end = document.getElementById("end") as HTMLInputElement;
  start.value = "4";
  end.value = "2";
  element.updateEnd();

  expect(start.value).toBe("2");
  expect(document.getElementById("start-show")!.textContent).toBe("2");
  expect(element.endMarker.point).toMatchObject({ lat: 50.001, lng: 4.001 });
});
