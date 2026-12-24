import { expect, test } from "vitest";

import { formatDuration, navPillClass } from "../src/helpers.ts";

test("formatDuration formats seconds, minutes, hours, and days", () => {
  expect(formatDuration(0)).toBe("0s");
  expect(formatDuration(-45)).toBe("45s");
  expect(formatDuration(59)).toBe("59s");
  expect(formatDuration(80)).toBe("1m 20s");
  expect(formatDuration(3600)).toBe("60m");
  expect(formatDuration(4800)).toBe("1h 20m");
  expect(formatDuration(30 * 3600)).toBe("1d 6h");
  expect(formatDuration(48 * 3600)).toBe("2d");
});

test("navPillClass reflects the active state", () => {
  const active = navPillClass(true);
  const inactive = navPillClass(false);

  expect(active).toContain("bg-indigo-500");
  expect(active).toContain("text-white");
  expect(inactive).toContain("text-gray-700");
  expect(inactive).not.toContain("bg-indigo-500");
});
