// @vitest-environment jsdom
import { afterEach, beforeEach, expect, test, vi } from "vitest";

const alertMock = vi.hoisted(() => ({
  showMessage: vi.fn(),
  start: vi.fn(),
}));

vi.mock("../src/alerts.ts", () => ({
  createAlertManager: () => ({
    showMessage: alertMock.showMessage,
    start: alertMock.start,
  }),
}));

import "../src/common.ts";

beforeEach(() => {
  document.body.innerHTML = "";
  vi.clearAllMocks();
});

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  delete (window as { matchMedia?: unknown }).matchMedia;
});

test("Escape closes modals and toggleTextPassword flips input types", () => {
  document.body.classList.add("overflow-y-hidden");
  document.body.innerHTML = `
    <div class="modal" style="display: block"></div>
    <input id="pw" type="password" />
  `;

  const handler = document.onkeydown as unknown as (event: any) => void;
  handler({ keyCode: 27 });

  expect(document.body.classList.contains("overflow-y-hidden")).toBe(false);
  expect((document.querySelector(".modal") as HTMLElement).style.display).toBe(
    "none",
  );

  const input = document.getElementById("pw") as HTMLInputElement;
  const toggle = (globalThis as any).toggleTextPassword;
  toggle(input, "pw");
  expect(input.type).toBe("text");
  toggle(input, "pw");
  expect(input.type).toBe("password");
});

test("copyToClipboard copies text and shows the configured notice", () => {
  const writeText = vi.fn().mockResolvedValue(undefined);
  Object.defineProperty(navigator, "clipboard", {
    configurable: true,
    value: { writeText },
  });
  document.body.innerHTML = `
    <input id="copy" value="secret" data-notice="Copied!" />
  `;
  const input = document.getElementById("copy") as HTMLInputElement;
  input.select = vi.fn();
  input.setSelectionRange = vi.fn();

  (globalThis as any).copyToClipboard("copy");

  expect(writeText).toHaveBeenCalledWith("secret");
  expect(alertMock.showMessage).toHaveBeenCalledWith("notice", "Copied!");

  alertMock.showMessage.mockClear();
  input.removeAttribute("data-notice");
  (globalThis as any).copyToClipboard("copy");
  expect(alertMock.showMessage).not.toHaveBeenCalled();
});

test("geoJson2heat converts GeoJSON coordinates and intensity", () => {
  const result = (globalThis as any).geoJson2heat(
    {
      features: [
        { geometry: { coordinates: ["4.35", "50.85"] } },
        { geometry: { coordinates: [5, 51] } },
      ],
    },
    0.5,
  );

  expect(result).toEqual([
    [50.85, 4.35, 0.5],
    [51, 5, 0.5],
  ]);
});

test("daily height helpers update the hidden height field", () => {
  document.body.innerHTML = `
    <input id="ft" value="5" />
    <input id="in" value="10" />
    <input id="height" value="70" />
  `;

  (globalThis as any).updateDailyHeight();
  expect((document.getElementById("height") as HTMLInputElement).value).toBe(
    "70",
  );

  (document.getElementById("height") as HTMLInputElement).value = "70";
  (globalThis as any).readDailyHeight();
  expect((document.getElementById("ft") as HTMLInputElement).value).toBe("5");
  expect((document.getElementById("in") as HTMLInputElement).value).toBe("10");

  document.body.innerHTML = "";
  expect(() => (globalThis as any).updateDailyHeight()).not.toThrow();
  expect(() => (globalThis as any).readDailyHeight()).not.toThrow();
});

test("editDaily fills the measurement form and flashes the panel", () => {
  Object.defineProperty(window, "matchMedia", {
    configurable: true,
    value: () => ({ matches: true }),
  });
  document.body.innerHTML = `
    <input id="date" /><input id="height" /><input id="weight" />
    <input id="waist" /><input id="steps" />
    <div id="measurement-panel"></div>
  `;
  const panel = document.getElementById("measurement-panel")!;
  panel.scrollIntoView = vi.fn();
  panel.getBoundingClientRect = vi.fn(() => ({ top: 0 }) as DOMRect);

  const values: Record<string, string> = {
    "data-date": "2026-01-02",
    "data-height": "180",
    "data-weight": "80",
    "data-waist": "90",
    "data-steps": "1000",
  };
  (globalThis as any).editDaily({
    getAttribute: (name: string) => values[name],
  });

  expect((document.getElementById("date") as HTMLInputElement).value).toBe(
    "2026-01-02",
  );
  expect((document.getElementById("weight") as HTMLInputElement).value).toBe(
    "80",
  );
  expect((document.getElementById("waist") as HTMLInputElement).value).toBe(
    "90",
  );
  expect(panel.scrollIntoView).toHaveBeenCalled();
  expect(panel.classList.contains("panel-flash")).toBe(true);

  (panel as any).onanimationend({ target: panel });
  expect(panel.classList.contains("panel-flash")).toBe(false);
});

test("fullMap and toggleMapFullscreen toggle the map container", async () => {
  vi.stubGlobal("requestAnimationFrame", (callback: FrameRequestCallback) => {
    callback(0);
    return 0;
  });
  document.body.innerHTML = `
    <div data-map-container>
      <div id="map"></div>
    </div>
  `;
  const container = document.querySelector(
    "[data-map-container]",
  ) as HTMLElement;
  const map = document.getElementById("map") as HTMLElement & {
    updateSize: ReturnType<typeof vi.fn>;
  };
  map.updateSize = vi.fn();

  expect((globalThis as any).fullMap("map")).toBe(false);
  expect(container.classList.contains("full-size")).toBe(true);
  expect(map.updateSize).toHaveBeenCalled();

  expect((globalThis as any).fullMap("missing")).toBe(false);

  const requestFullscreen = vi.fn().mockResolvedValue(undefined);
  container.requestFullscreen = requestFullscreen;
  expect((globalThis as any).toggleMapFullscreen("map")).toBe(false);
  await Promise.resolve();
  expect(requestFullscreen).toHaveBeenCalled();

  document.exitFullscreen = vi.fn().mockResolvedValue(undefined);
  Object.defineProperty(document, "fullscreenElement", {
    configurable: true,
    value: container,
  });
  expect((globalThis as any).toggleMapFullscreen("map")).toBe(false);
  await Promise.resolve();
  expect(document.exitFullscreen).toHaveBeenCalled();
  Object.defineProperty(document, "fullscreenElement", {
    configurable: true,
    value: null,
  });
});

test("showTab selects tab and content elements", () => {
  document.body.innerHTML = `
    <div id="tabs">
      <div class="tabbed-content">
        <div class="tab" id="tab-a"></div>
        <div class="tab" id="content-a"></div>
        <div class="tab" id="tab-b"></div>
        <div class="tab" id="content-b"></div>
      </div>
    </div>
  `;
  const parent = document.getElementById("tabs")!;
  Object.defineProperty(parent, "offsetHeight", {
    configurable: true,
    value: 120,
  });

  (globalThis as any).showTab("tabs", "a");

  expect(document.getElementById("tab-a")!.classList.contains("selected")).toBe(
    true,
  );
  expect(
    document.getElementById("content-a")!.classList.contains("selected"),
  ).toBe(true);
  expect(document.getElementById("tab-b")!.classList.contains("selected")).toBe(
    false,
  );
  expect(parent.style.minHeight).toBe("120px");

  expect(() => (globalThis as any).showTab("missing", "a")).not.toThrow();
});

test("filter pill selection keeps All and specific pills exclusive", () => {
  document.body.innerHTML = `
    <div class="workout-types">
      <input type="checkbox" name="type" id="type_all" checked />
      <input type="checkbox" name="type" id="type_running" />
      <input type="checkbox" name="type" id="type_cycling" />
    </div>
  `;
  const all = document.getElementById("type_all") as HTMLInputElement;
  const running = document.getElementById("type_running") as HTMLInputElement;
  const cycling = document.getElementById("type_cycling") as HTMLInputElement;

  running.checked = true;
  running.dispatchEvent(new Event("change", { bubbles: true }));
  expect(all.checked).toBe(false);

  cycling.checked = true;
  cycling.dispatchEvent(new Event("change", { bubbles: true }));
  expect(running.checked).toBe(true);
  expect(cycling.checked).toBe(true);

  running.checked = false;
  cycling.checked = false;
  cycling.dispatchEvent(new Event("change", { bubbles: true }));
  expect(all.checked).toBe(true);

  running.checked = true;
  all.checked = true;
  all.dispatchEvent(new Event("change", { bubbles: true }));
  expect(running.checked).toBe(false);
  expect(cycling.checked).toBe(false);
});
