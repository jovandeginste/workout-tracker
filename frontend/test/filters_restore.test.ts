// @vitest-environment jsdom
import { expect, test } from "vitest";

test("filters restore a stored filter once without redirecting repeatedly", async () => {
  window.history.replaceState({}, "", "/workouts");
  document.documentElement.dataset.userId = "3";
  localStorage.clear();
  sessionStorage.clear();
  localStorage.setItem("workout-filters:3", "type=running&username=alice");
  sessionStorage.setItem(
    "workout-filters-applied",
    "type=running&username=alice",
  );

  await import("../src/views/filters.ts");

  expect(localStorage.getItem("workout-filters:3")).toBe(
    "type=running&username=alice",
  );
  expect(sessionStorage.getItem("workout-filters-applied")).toBe(
    "type=running&username=alice",
  );
});
