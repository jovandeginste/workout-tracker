// @vitest-environment jsdom
import { afterEach, expect, test, vi } from "vitest";

import { chartTheme, isDark, saveConfig, zoomOptions } from "../src/chart.ts";

afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  delete (window as { matchMedia?: unknown }).matchMedia;
});

test("isDark respects the explicit color mode", () => {
  const matchMedia = vi.fn(() => ({ matches: true }));
  Object.defineProperty(window, "matchMedia", {
    configurable: true,
    value: matchMedia,
    writable: true,
  });

  expect(isDark("dark")).toBe(true);
  expect(isDark("light")).toBe(false);
  expect(matchMedia).not.toHaveBeenCalled();
});

test("isDark falls back to the browser preference", () => {
  const matchMedia = vi
    .fn()
    .mockReturnValueOnce({ matches: true })
    .mockReturnValueOnce({ matches: false });
  Object.defineProperty(window, "matchMedia", {
    configurable: true,
    value: matchMedia,
    writable: true,
  });

  expect(isDark()).toBe(true);
  expect(isDark("browser")).toBe(false);
  expect(matchMedia).toHaveBeenCalledWith("(prefers-color-scheme: dark)");
});

test("chartTheme returns light and dark palettes", () => {
  expect(chartTheme("dark")).toEqual({
    dark: true,
    fgColor: "#e4e4e7",
    gridColor: "#3f3f46",
  });
  expect(chartTheme("light")).toEqual({
    dark: false,
    fgColor: "#27272a",
    gridColor: "#d4d4d8",
  });
});

test("saveConfig skips requests when no route is configured", async () => {
  const fetchMock = vi.fn();
  vi.stubGlobal("fetch", fetchMock);
  const warn = vi.spyOn(console, "warn").mockImplementation(() => {});

  await saveConfig("", new URLSearchParams({ a: "b" }), "Could not save");

  expect(fetchMock).not.toHaveBeenCalled();
  expect(warn).not.toHaveBeenCalled();
});

test("saveConfig posts form data and accepts successful responses", async () => {
  const fetchMock = vi.fn().mockResolvedValue({ ok: true });
  vi.stubGlobal("fetch", fetchMock);
  const warn = vi.spyOn(console, "warn").mockImplementation(() => {});
  const body = new URLSearchParams({ setting: "value" });

  await saveConfig("/profile/config", body, "Could not save");

  expect(fetchMock).toHaveBeenCalledWith("/profile/config", {
    body,
    headers: { "Content-Type": "application/x-www-form-urlencoded" },
    method: "POST",
  });
  expect(warn).not.toHaveBeenCalled();
});

test("saveConfig warns on failed responses and network errors", async () => {
  const fetchMock = vi
    .fn()
    .mockResolvedValueOnce({ ok: false })
    .mockRejectedValueOnce(new Error("offline"));
  vi.stubGlobal("fetch", fetchMock);
  const warn = vi.spyOn(console, "warn").mockImplementation(() => {});
  const body = new URLSearchParams({ setting: "value" });

  await saveConfig("/profile/config", body, "Could not save");
  expect(warn).toHaveBeenCalledWith("Could not save");

  warn.mockClear();
  await saveConfig("/profile/config", body, "Could not save");
  expect(warn).toHaveBeenCalledWith("Could not save");
});

test("zoomOptions configures pan and pinch based on the pan flag", () => {
  expect(zoomOptions()).toEqual({
    limits: {
      x: { min: "original", max: "original" },
      y: { min: "original", max: "original" },
    },
    pan: { enabled: false, mode: "x" },
    zoom: {
      drag: { enabled: true },
      wheel: { enabled: true },
      pinch: { enabled: false },
      mode: "x",
    },
  });

  const pannable = zoomOptions(true);
  expect(pannable.pan.enabled).toBe(true);
  expect(pannable.zoom.pinch.enabled).toBe(true);
});
