// @vitest-environment jsdom
import { expect, test } from "vitest";

test("filters persist sanitized values, reset, and remember open state", async () => {
  window.history.replaceState({}, "", "/workouts?username=ghost&type=running");
  document.documentElement.dataset.userId = "7";
  document.body.innerHTML = `
    <details open>
      <form>
        <div data-workout-filter>
          <input type="checkbox" name="type" value="running" checked />
          <input type="checkbox" name="type" value="cycling" />
          <input type="checkbox" name="username" value="alice" checked />
          <input type="checkbox" name="username" value="bob" />
          <select name="since">
            <option value="month" selected>month</option>
            <option value="year">year</option>
          </select>
          <button type="button" data-filter-reset>reset</button>
        </div>
      </form>
    </details>
  `;
  localStorage.clear();
  sessionStorage.clear();

  await import("../src/views/filters.ts");

  // The unknown username is dropped before storing.
  expect(localStorage.getItem("workout-filters:7")).toBe("type=running");

  const running = document.querySelector(
    'input[name="type"][value="running"]',
  ) as HTMLInputElement;
  running.dispatchEvent(new Event("change", { bubbles: true }));
  expect(localStorage.getItem("workout-filters:7")).toBe(
    "type=running&username=alice&since=month",
  );

  const details = document.querySelector("details")!;
  details.open = true;
  details.dispatchEvent(new Event("toggle"));
  expect(localStorage.getItem("workout-filters-open:7")).toBe("open");
  details.open = false;
  details.dispatchEvent(new Event("toggle"));
  expect(localStorage.getItem("workout-filters-open:7")).toBe("closed");

  const reset = document.querySelector("[data-filter-reset]")!;
  reset.dispatchEvent(new MouseEvent("click", { bubbles: true }));
  expect(localStorage.getItem("workout-filters:7")).toBeNull();

  localStorage.setItem("workout-filters-open:7", "open");
  document.dispatchEvent(new Event("DOMContentLoaded"));
  expect(details.open).toBe(true);

  localStorage.setItem("workout-filters-open:7", "closed");
  document.dispatchEvent(new Event("htmx:afterSwap"));
  expect(details.open).toBe(false);
});
