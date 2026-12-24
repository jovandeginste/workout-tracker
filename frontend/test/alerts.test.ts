import { JSDOM } from "jsdom";
import { afterEach, expect, test } from "vitest";

import { createAlertManager } from "../src/alerts.ts";

const cleanups: Array<() => void> = [];

afterEach(() => {
  while (cleanups.length > 0) {
    cleanups.pop()?.();
  }
});

function pendingCard(kind: string, text: string) {
  return `<div class="alert-card alert-card-${kind}" data-alert-kind="${kind}" data-alert-pending="true" role="${
    kind === "error" ? "alert" : "status"
  }"><span class="alert-card-icon" aria-hidden="true"></span><div class="alert-card-body">${text}</div><button type="button" class="alert-card-dismiss">×</button></div>`;
}

function collectorMarkup(pending: string[] = []) {
  return `<div id="alerts" class="alert-collector" aria-live="polite"${
    pending.length === 0 ? " hidden" : ""
  } data-dismiss-label="Dismiss" data-label-dismiss-notifications="Dismiss notifications" data-label-dismiss-info="Dismiss info" data-label-dismiss-success="Dismiss successes" data-label-dismiss-warning="Dismiss warnings" data-label-dismiss-error="Dismiss errors"><div class="alert-collector-header"><span class="alert-collector-title">Notifications <span class="alert-collector-count" data-alert-count hidden></span></span><div class="alert-collector-actions"></div></div><div class="alert-collector-list">${pending.join(
    "",
  )}</div></div>`;
}

function pageMarkup({
  pending = [],
  userId = "1",
}: { pending?: string[]; userId?: string } = {}) {
  return `<!DOCTYPE html><html data-user-id="${userId}"><body>${collectorMarkup(
    pending,
  )}</body></html>`;
}

interface SetupOptions {
  userId?: string;
  pending?: string[];
  reducedMotion?: boolean;
  infoTimeoutMs?: number;
  storage?: Storage | null;
  seed?: unknown[];
}

function setup(options: SetupOptions = {}) {
  const userId = options.userId || "1";
  const pending = options.pending || [];
  const dom = new JSDOM(pageMarkup({ pending, userId }), {
    pretendToBeVisual: true,
    url: "https://workout-tracker.test/",
  });
  const { window } = dom;
  const reducedMotion = options.reducedMotion ?? true;
  window.matchMedia = (query: string) => ({
    addEventListener() {},
    matches: query === "(prefers-reduced-motion: reduce)" && reducedMotion,
    media: query,
    removeEventListener() {},
  });

  const storage =
    options.storage === undefined ? window.sessionStorage : options.storage;
  if (options.seed && storage) {
    storage.setItem(`workout-alerts:${userId}`, JSON.stringify(options.seed));
  }

  const manager = createAlertManager({
    document: window.document,
    infoTimeoutMs: options.infoTimeoutMs ?? 60000,
    storage,
    window,
  });
  manager.start();
  if (window.document.readyState === "loading") {
    window.document.dispatchEvent(new window.Event("DOMContentLoaded"));
  }

  cleanups.push(() => dom.window.close());

  return {
    document: window.document,
    dom,
    manager,
    storage,
    window,
  };
}

function cardBodies(document: Document) {
  const bodies = [];
  for (const card of document.querySelectorAll(".alert-card")) {
    bodies.push(card.querySelector(".alert-card-body")?.textContent?.trim());
  }
  return bodies;
}

function visibleActions(document: Document) {
  return Array.from(
    document.querySelectorAll(".alert-collector-action:not([hidden])"),
  ).map((button) => button.textContent.trim());
}

function storedAlerts(storage: Storage | null, userId = "1") {
  const raw = storage?.getItem(`workout-alerts:${userId}`) ?? null;
  return raw === null ? [] : JSON.parse(raw);
}

const UUID_PATTERN =
  /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i;

test("renders one card per alert, newest first, and updates collector state", () => {
  const { document, manager } = setup();

  manager.showMessage("notice", "First success");
  manager.showMessage("warning", "A warning");
  manager.showMessage("error", "An error");
  manager.showMessage("info", "An info");

  expect(cardBodies(document)).toEqual([
    "An info",
    "An error",
    "A warning",
    "First success",
  ]);

  const cards = Array.from(document.querySelectorAll(".alert-card"));
  expect(cards[0].classList.contains("alert-card-info")).toBe(true);
  expect(cards[1].classList.contains("alert-card-error")).toBe(true);
  expect(cards[2].classList.contains("alert-card-warning")).toBe(true);
  expect(cards[3].classList.contains("alert-card-success")).toBe(true);
  expect(cards[1].getAttribute("role")).toBe("alert");
  expect(cards[3].getAttribute("role")).toBe("status");

  expect(document.querySelector("[data-alert-count]")?.textContent).toBe("4");
  expect(document.getElementById("alerts")?.hidden).toBe(false);
  expect(visibleActions(document)).toEqual([
    "Dismiss successes",
    "Dismiss warnings",
    "Dismiss errors",
    "Dismiss info",
    "Dismiss notifications",
  ]);

  expect(
    document.querySelectorAll(".alert-card-success .alert-card-timer"),
  ).toHaveLength(1);
  expect(
    document.querySelectorAll(".alert-card-info .alert-card-timer"),
  ).toHaveLength(1);
  expect(
    document.querySelectorAll(".alert-card-warning .alert-card-timer"),
  ).toHaveLength(0);
  expect(
    document.querySelectorAll(".alert-card-error .alert-card-timer"),
  ).toHaveLength(0);
});

test("escapes plain text passed to showMessage", () => {
  const { document, manager } = setup();

  manager.showMessage("info", "<b>not html</b>");

  const body = document.querySelector(".alert-card-info .alert-card-body");
  expect(body?.textContent).toBe("<b>not html</b>");
  expect(body?.querySelector("b")).toBeNull();
});

test("shows multiple identical alerts as separate cards", () => {
  const { document, manager, storage } = setup();

  manager.showMessage("error", "Same failure");
  manager.showMessage("error", "Same failure");

  expect(cardBodies(document)).toEqual(["Same failure", "Same failure"]);

  const cards = Array.from(document.querySelectorAll(".alert-card"));
  const ids = cards.map((card) => (card as HTMLElement).dataset.alertId);
  expect(new Set(ids).size).toBe(2);
  for (const id of ids) {
    expect(id).toMatch(UUID_PATTERN);
  }

  expect(storedAlerts(storage)).toHaveLength(2);
});

test("auto-dismisses notices after the timeout but keeps warnings and errors", async () => {
  const { document, manager, storage } = setup({ infoTimeoutMs: 40 });

  manager.showMessage("success", "Short lived");
  manager.showMessage("warning", "Warn permanently");
  manager.showMessage("error", "Error permanently");

  expect(cardBodies(document)).toHaveLength(3);

  await new Promise((resolve) => setTimeout(resolve, 100));

  expect(cardBodies(document)).toEqual([
    "Error permanently",
    "Warn permanently",
  ]);
  expect(document.querySelector("[data-alert-count]")?.textContent).toBe("2");

  const stored = storedAlerts(storage);
  expect(stored).toHaveLength(2);
  expect(stored.map((alert) => alert.kind)).toEqual(["warning", "error"]);
  expect(stored[1].expiresAt).toBeNull();
});

test("individual dismiss removes the card and persists the change", () => {
  const { document, manager, storage } = setup();

  manager.showMessage("notice", "Keep me");
  manager.showMessage("error", "Dismiss me");

  const errorCard = Array.from(document.querySelectorAll(".alert-card")).find(
    (card) => card.textContent?.includes("Dismiss me"),
  );
  errorCard?.querySelector<HTMLButtonElement>(".alert-card-dismiss")?.click();

  expect(cardBodies(document)).toEqual(["Keep me"]);
  expect(document.querySelector("[data-alert-count]")?.textContent).toBe("1");
  expect(storedAlerts(storage).map((alert) => alert.kind)).toEqual(["success"]);

  document.querySelector<HTMLButtonElement>(".alert-card-dismiss")?.click();

  expect(cardBodies(document)).toEqual([]);
  expect(document.getElementById("alerts")?.hidden).toBe(true);
  expect(
    (document.querySelector("[data-alert-count]") as HTMLElement | null)
      ?.hidden,
  ).toBe(true);
  expect(storedAlerts(storage)).toEqual([]);
});

test("dismiss notifications removes successes and info but keeps warnings and errors", () => {
  const { document, manager, storage } = setup();

  manager.showMessage("success", "Success notice");
  manager.showMessage("info", "Info notice");
  manager.showMessage("warning", "Warning alert");
  manager.showMessage("error", "Error alert");

  document
    .querySelector<HTMLButtonElement>("[data-dismiss-notifications]")
    ?.click();

  expect(cardBodies(document)).toEqual(["Error alert", "Warning alert"]);
  expect(visibleActions(document)).toEqual([
    "Dismiss warnings",
    "Dismiss errors",
  ]);
  expect(storedAlerts(storage).map((alert) => alert.kind)).toEqual([
    "warning",
    "error",
  ]);
});

test("category dismiss buttons remove only their own kind", () => {
  const { document, manager } = setup();

  manager.showMessage("success", "Success notice");
  manager.showMessage("info", "Info notice");
  manager.showMessage("warning", "Warning alert");
  manager.showMessage("error", "Error alert");

  document
    .querySelector<HTMLButtonElement>('[data-dismiss-kind="success"]')
    ?.click();
  expect(cardBodies(document)).toEqual([
    "Error alert",
    "Warning alert",
    "Info notice",
  ]);

  document
    .querySelector<HTMLButtonElement>('[data-dismiss-kind="error"]')
    ?.click();
  expect(cardBodies(document)).toEqual(["Warning alert", "Info notice"]);

  document
    .querySelector<HTMLButtonElement>('[data-dismiss-kind="warning"]')
    ?.click();
  expect(cardBodies(document)).toEqual(["Info notice"]);
  expect(visibleActions(document)).toEqual([
    "Dismiss info",
    "Dismiss notifications",
  ]);
});

test("restores persisted alerts newest first", () => {
  const now = Date.now();
  const seed = [
    {
      createdAt: now - 1000,
      expiresAt: now + 60000,
      html: "Old notice",
      id: "old",
      kind: "success",
    },
    {
      createdAt: now - 500,
      expiresAt: null,
      html: "Persisted error",
      id: "new",
      kind: "error",
    },
  ];
  const { document, storage } = setup({
    seed,
    userId: "42",
  });

  expect(cardBodies(document)).toEqual(["Persisted error", "Old notice"]);
  expect(document.querySelector("[data-alert-count]")?.textContent).toBe("2");
  expect(
    Array.from(document.querySelectorAll(".alert-card")).map(
      (card) => (card as HTMLElement).dataset.alertId,
    ),
  ).toEqual(["new", "old"]);
  expect(visibleActions(document)).toEqual([
    "Dismiss successes",
    "Dismiss errors",
    "Dismiss notifications",
  ]);
  expect(storedAlerts(storage, "42")).toHaveLength(2);
});

test("ingests server cards and survives an htmx swap", () => {
  const { document, manager, storage, window } = setup({
    pending: [pendingCard("error", "Server error")],
  });

  expect(cardBodies(document)).toEqual(["Server error"]);
  expect(document.querySelector(".alert-card")?.getAttribute("role")).toBe(
    "alert",
  );
  const stored = storedAlerts(storage);
  expect(stored.map((alert) => alert.kind)).toEqual(["error"]);
  expect(
    (document.querySelector(".alert-card") as HTMLElement).dataset.alertId,
  ).toBe(stored[0].id);
  expect(stored[0].id).toMatch(UUID_PATTERN);

  document.getElementById("alerts")!.outerHTML = collectorMarkup([
    pendingCard("success", "New notice"),
  ]);
  document.dispatchEvent(new window.Event("htmx:afterSwap"));

  expect(cardBodies(document)).toEqual(["New notice", "Server error"]);
  expect(document.querySelector("[data-alert-count]")?.textContent).toBe("2");
  expect(storedAlerts(storage).map((alert) => alert.kind)).toEqual([
    "error",
    "success",
  ]);
});

test("ingests pending cards added to the existing collector on htmx swap", () => {
  const { document, manager, window } = setup();

  manager.showMessage("error", "Existing error");
  document
    .querySelector(".alert-collector-list")
    ?.insertAdjacentHTML(
      "afterbegin",
      pendingCard("success", "Pending notice"),
    );
  document.dispatchEvent(new window.Event("htmx:afterSwap"));

  expect(cardBodies(document)).toEqual(["Pending notice", "Existing error"]);
  expect(document.querySelector("[data-alert-count]")?.textContent).toBe("2");
});

test("works without sessionStorage", () => {
  const { document, manager } = setup({ storage: null });

  manager.showMessage("error", "Still rendered");

  expect(cardBodies(document)).toEqual(["Still rendered"]);
});
