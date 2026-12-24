import { vi } from "vitest";

export class MockLatLng {
  lat: number;
  lng: number;

  constructor(lat: number, lng: number) {
    this.lat = lat;
    this.lng = lng;
  }
}

export class MockLayer {
  kind: string;
  arg1: unknown;
  options: Record<string, any>;
  addedTo: unknown[] = [];
  layers: MockLayer[] = [];
  points: unknown[] = [];
  tooltip: unknown;
  point: unknown;
  tooltipOpen = false;
  popup: unknown;
  bounds: unknown = { kind: "bounds" };

  constructor(kind: string, arg1?: unknown, options: Record<string, any> = {}) {
    this.kind = kind;
    this.arg1 = arg1;
    this.options = { ...options };

    if (Array.isArray(arg1)) {
      this.points = arg1;
    }
  }

  addTo(target: any) {
    this.addedTo.push(target);
    target?.addLayer?.(this);
    return this;
  }

  removeFrom(target: any) {
    target?.removeLayer?.(this);
    return this;
  }

  addLayer(layer: MockLayer) {
    this.layers.push(layer);
    return this;
  }

  removeLayer(layer: MockLayer) {
    this.layers = this.layers.filter((item) => item !== layer);
    return this;
  }

  clearLayers() {
    this.layers = [];
    return this;
  }

  getLayers() {
    return this.layers;
  }

  getBounds() {
    return this.bounds;
  }

  setLatLngs(points: unknown[]) {
    this.points = points;
    return this;
  }

  setLatLng(point: unknown) {
    this.point = point;
    return this;
  }

  bindTooltip(tooltip: unknown) {
    this.tooltip = tooltip;
    return this;
  }

  bindPopup(popup: unknown) {
    this.popup = popup;
    return this;
  }

  openTooltip() {
    this.tooltipOpen = true;
    return this;
  }

  closeTooltip() {
    this.tooltipOpen = false;
    return this;
  }
}

export class MockMap {
  static instances: MockMap[] = [];

  element: any;
  options: Record<string, any>;
  layers: MockLayer[] = [];
  controls: any[] = [];
  panes: Record<string, { style: Record<string, any> }> = {};
  center: unknown;
  zoom: unknown;
  lastFitBounds: unknown;
  invalidated = false;
  layersControl: unknown;

  constructor(element: any, options: Record<string, any> = {}) {
    this.element = element;
    this.options = options;
    MockMap.instances.push(this);
  }

  setView(center: unknown, zoom: unknown) {
    this.center = center;
    this.zoom = zoom;
    return this;
  }

  addLayer(layer: MockLayer) {
    if (!this.layers.includes(layer)) {
      this.layers.push(layer);
    }
    return this;
  }

  removeLayer(layer: MockLayer) {
    this.layers = this.layers.filter((item) => item !== layer);
    return this;
  }

  addControl(control: any) {
    this.controls.push(control);
    if (control && typeof control.onAdd === "function") {
      const element = control.onAdd(this);
      if (element && this.element?.appendChild) {
        this.element.appendChild(element);
      }
    }
    return this;
  }

  createPane(name: string) {
    this.panes[name] = { style: {} };
    return this.panes[name];
  }

  getPane(name: string) {
    return this.panes[name];
  }

  fitBounds(bounds: unknown, options: unknown) {
    this.lastFitBounds = { bounds, options };
    return this;
  }

  invalidateSize() {
    this.invalidated = true;
    return this;
  }
}

export class MockMarker extends MockLayer {
  constructor(point: unknown, options: Record<string, any> = {}) {
    super("marker", point, options);
    this.point = point;
  }
}

function controlWithAddTo(targetKey: string) {
  return vi.fn(function (this: any) {
    return {
      addTo: vi.fn((map: MockMap) => {
        map[targetKey as keyof MockMap] = this;
        map.addLayer?.(this);
        return this;
      }),
    };
  });
}

function MockMarkerClass() {}
MockMarkerClass.prototype.options = {};

export const leafletMock = {
  Control: {
    extend: vi.fn(
      (definition: { options?: Record<string, any>; onAdd?: Function }) => {
        return function MockControl(this: any) {
          this.options = { ...definition.options };
          this.onAdd = definition.onAdd;
        };
      },
    ),
    layers: vi.fn((base: unknown, overlays: unknown) => ({
      addTo: vi.fn((map: MockMap) => {
        map.layersControl = { base, overlays };
        return map.layersControl;
      }),
    })),
    scale: vi.fn(() => ({
      addTo: vi.fn((map: MockMap) => {
        map.controls.push({ kind: "scale" });
        return map;
      }),
    })),
  },
  DomEvent: {
    disableClickPropagation: vi.fn(),
  },
  DomUtil: {
    create: vi.fn((tagName: string, className: string) => {
      const element = document.createElement(tagName);
      element.className = className;
      return element;
    }),
    get: vi.fn((id: string) => document.getElementById(id)),
  },
  LatLng: MockLatLng,
  Marker: MockMarkerClass,
  Util: {
    throttle: vi.fn((callback: Function) => callback),
  },
  canvas: vi.fn((options: Record<string, any>) => ({
    kind: "canvas",
    options,
  })),
  // no-op placeholder
  circleMarker: vi.fn(
    (point: unknown, options: Record<string, any> = {}) =>
      new MockMarker(point, options),
  ),
  divIcon: vi.fn((options: Record<string, any> = {}) => ({
    kind: "divIcon",
    options,
  })),
  featureGroup: vi.fn(function (layers: MockLayer[] = []) {
    const group = new MockLayer("featureGroup");
    group.layers = [...layers];
    return group;
  }),
  geoJson: vi.fn((data: unknown, options: Record<string, any> = {}) => {
    const layer = new MockLayer("geoJson", data, options);
    if (options.onEachFeature && Array.isArray((data as any)?.features)) {
      for (const feature of (data as any).features) {
        options.onEachFeature(feature, new MockLayer("feature"));
      }
    }
    return layer;
  }),
  icon: vi.fn((options: Record<string, any>) => options),
  layerGroup: vi.fn(function (layers: MockLayer[] = []) {
    const group = new MockLayer("layerGroup");
    group.layers = [...layers];
    return group;
  }),
  map: vi.fn(
    (element: unknown, options: Record<string, any> = {}) =>
      new MockMap(element, options),
  ),
  markerClusterGroup: vi.fn((options: Record<string, any> = {}) => {
    const group = new MockLayer("markerClusterGroup", undefined, options);
    group.bounds = { cluster: true };
    return group;
  }),
  marker: vi.fn(
    (point: unknown, options: Record<string, any> = {}) =>
      new MockMarker(point, options),
  ),
  polyline: vi.fn(
    (points: unknown, options: Record<string, any> = {}) =>
      new MockLayer("polyline", points, options),
  ),
  tileLayer: vi.fn(
    (url: string, options: Record<string, any> = {}) =>
      new MockLayer("tileLayer", url, options),
  ),
};

leafletMock.control = leafletMock.Control;

export function resetLeafletMock() {
  MockMap.instances.length = 0;
  const mock = leafletMock;
  mock.map.mockClear();
  mock.tileLayer.mockClear();
  mock.circleMarker.mockClear();
  mock.polyline.mockClear();
  mock.featureGroup.mockClear();
  mock.layerGroup.mockClear();
  mock.geoJson.mockClear();
  mock.markerClusterGroup.mockClear();
  mock.canvas.mockClear();
  mock.icon.mockClear();
  mock.Control.extend.mockClear();
  mock.Control.layers.mockClear();
  mock.Control.scale.mockClear();
  mock.DomEvent.disableClickPropagation.mockClear();
  mock.DomUtil.create.mockClear();
  mock.DomUtil.get.mockClear();
  mock.Util.throttle.mockClear();
}
