import assert from "node:assert/strict";
import { test } from "node:test";

import { JSDOM } from "jsdom";

import { createAlertManager } from "../src/alerts.mjs";

function pendingCard(kind, text) {
  return `<div class="alert-card alert-card-${kind}" data-alert-kind="${kind}" data-alert-pending="true" role="${
    kind === "error" ? "alert" : "status"
  }"><span class="alert-card-icon" aria-hidden="true"></span><div class="alert-card-body">${text}</div><button type="button" class="alert-card-dismiss">×</button></div>`;
}

function collectorMarkup(pending = []) {
  return `<div id="alerts" class="alert-collector" aria-live="polite"${
    pending.length === 0 ? " hidden" : ""
  } data-dismiss-label="Dismiss" data-label-dismiss-notifications="Dismiss notifications" data-label-dismiss-info="Dismiss info" data-label-dismiss-success="Dismiss successes" data-label-dismiss-warning="Dismiss warnings" data-label-dismiss-error="Dismiss errors"><div class="alert-collector-header"><span class="alert-collector-title">Notifications <span class="alert-collector-count" data-alert-count hidden></span></span><div class="alert-collector-actions"></div></div><div class="alert-collector-list">${pending.join(
    "",
  )}</div></div>`;
}

function pageMarkup({ pending = [], userId = "1" } = {}) {
  return `<!DOCTYPE html><html data-user-id="${userId}"><body>${collectorMarkup(
    pending,
  )}</body></html>`;
}

function setup(t, options = {}) {
  const userId = options.userId || "1";
  const pending = options.pending || [];
  const dom = new JSDOM(pageMarkup({ pending, userId }), {
    pretendToBeVisual: true,
    url: "https://workout-tracker.test/",
  });
  const { window } = dom;
  const reducedMotion = options.reducedMotion ?? true;
  window.matchMedia = (query) => ({
    addEventListener() {},
    matches: query === "(prefers-reduced-motion: reduce)" && reducedMotion,
    media: query,
    removeEventListener() {},
  });

  const storage =
    options.storage === undefined ? window.sessionStorage : options.storage;
  if (options.seed) {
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

  t.after(() => dom.window.close());

  return {
    document: window.document,
    dom,
    manager,
    storage,
    window,
  };
}

function cardBodies(document) {
  return Array.from(document.querySelectorAll(".alert-card")).map((card) =>
    card.querySelector(".alert-card-body").textContent.trim(),
  );
}

function visibleActions(document) {
  return Array.from(
    document.querySelectorAll(".alert-collector-action:not([hidden])"),
  ).map((button) => button.textContent.trim());
}

function storedAlerts(storage, userId = "1") {
  const raw = storage.getItem(`workout-alerts:${userId}`);
  return raw === null ? [] : JSON.parse(raw);
}

test("renders one card per alert, newest first, and updates collector state", (t) => {
  const { document, manager } = setup(t);

  manager.showMessage("notice", "First success");
  manager.showMessage("warning", "A warning");
  manager.showMessage("error", "An error");
  manager.showMessage("info", "An info");

  assert.deepEqual(cardBodies(document), [
    "An info",
    "An error",
    "A warning",
    "First success",
  ]);

  const cards = Array.from(document.querySelectorAll(".alert-card"));
  assert.ok(cards[0].classList.contains("alert-card-info"));
  assert.ok(cards[1].classList.contains("alert-card-error"));
  assert.ok(cards[2].classList.contains("alert-card-warning"));
  assert.ok(cards[3].classList.contains("alert-card-success"));
  assert.equal(cards[1].getAttribute("role"), "alert");
  assert.equal(cards[3].getAttribute("role"), "status");

  assert.equal(document.querySelector("[data-alert-count]").textContent, "4");
  assert.equal(document.getElementById("alerts").hidden, false);
  assert.deepEqual(visibleActions(document), [
    "Dismiss successes",
    "Dismiss warnings",
    "Dismiss errors",
    "Dismiss info",
    "Dismiss notifications",
  ]);

  assert.equal(
    document.querySelectorAll(".alert-card-success .alert-card-timer").length,
    1,
  );
  assert.equal(
    document.querySelectorAll(".alert-card-info .alert-card-timer").length,
    1,
  );
  assert.equal(
    document.querySelectorAll(".alert-card-warning .alert-card-timer").length,
    0,
  );
  assert.equal(
    document.querySelectorAll(".alert-card-error .alert-card-timer").length,
    0,
  );
});

test("escapes plain text passed to showMessage", (t) => {
  const { document, manager } = setup(t);

  manager.showMessage("info", "<b>not html</b>");

  const body = document.querySelector(".alert-card-info .alert-card-body");
  assert.equal(body.textContent, "<b>not html</b>");
  assert.equal(body.querySelector("b"), null);
});

test("shows multiple identical alerts as separate cards", (t) => {
  const { document, manager, storage } = setup(t);

  manager.showMessage("error", "Same failure");
  manager.showMessage("error", "Same failure");

  assert.deepEqual(cardBodies(document), ["Same failure", "Same failure"]);

  const cards = Array.from(document.querySelectorAll(".alert-card"));
  const ids = cards.map((card) => card.dataset.alertId);
  assert.equal(new Set(ids).size, 2);
  for (const id of ids) {
    assert.match(
      id,
      /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i,
    );
  }

  assert.equal(storedAlerts(storage).length, 2);
});

test("auto-dismisses notices after the timeout but keeps warnings and errors", async (t) => {
  const { document, manager, storage } = setup(t, { infoTimeoutMs: 40 });

  manager.showMessage("success", "Short lived");
  manager.showMessage("warning", "Warn permanently");
  manager.showMessage("error", "Error permanently");

  assert.equal(cardBodies(document).length, 3);

  await new Promise((resolve) => setTimeout(resolve, 100));

  assert.deepEqual(cardBodies(document), [
    "Error permanently",
    "Warn permanently",
  ]);
  assert.equal(document.querySelector("[data-alert-count]").textContent, "2");

  const stored = storedAlerts(storage);
  assert.equal(stored.length, 2);
  assert.deepEqual(
    stored.map((alert) => alert.kind),
    ["warning", "error"],
  );
  assert.equal(stored[1].expiresAt, null);
});

test("individual dismiss removes the card and persists the change", (t) => {
  const { document, manager, storage } = setup(t);

  manager.showMessage("notice", "Keep me");
  manager.showMessage("error", "Dismiss me");

  const errorCard = Array.from(document.querySelectorAll(".alert-card")).find(
    (card) => card.textContent.includes("Dismiss me"),
  );
  errorCard.querySelector(".alert-card-dismiss").click();

  assert.deepEqual(cardBodies(document), ["Keep me"]);
  assert.equal(document.querySelector("[data-alert-count]").textContent, "1");
  assert.deepEqual(
    storedAlerts(storage).map((alert) => alert.kind),
    ["success"],
  );

  document.querySelector(".alert-card-dismiss").click();

  assert.deepEqual(cardBodies(document), []);
  assert.equal(document.getElementById("alerts").hidden, true);
  assert.equal(document.querySelector("[data-alert-count]").hidden, true);
  assert.deepEqual(storedAlerts(storage), []);
});

test("dismiss notifications removes successes and info but keeps warnings and errors", (t) => {
  const { document, manager, storage } = setup(t);

  manager.showMessage("success", "Success notice");
  manager.showMessage("info", "Info notice");
  manager.showMessage("warning", "Warning alert");
  manager.showMessage("error", "Error alert");

  document.querySelector("[data-dismiss-notifications]").click();

  assert.deepEqual(cardBodies(document), ["Error alert", "Warning alert"]);
  assert.deepEqual(visibleActions(document), [
    "Dismiss warnings",
    "Dismiss errors",
  ]);
  assert.deepEqual(
    storedAlerts(storage).map((alert) => alert.kind),
    ["warning", "error"],
  );
});

test("category dismiss buttons remove only their own kind", (t) => {
  const { document, manager } = setup(t);

  manager.showMessage("success", "Success notice");
  manager.showMessage("info", "Info notice");
  manager.showMessage("warning", "Warning alert");
  manager.showMessage("error", "Error alert");

  document.querySelector('[data-dismiss-kind="success"]').click();
  assert.deepEqual(cardBodies(document), [
    "Error alert",
    "Warning alert",
    "Info notice",
  ]);

  document.querySelector('[data-dismiss-kind="error"]').click();
  assert.deepEqual(cardBodies(document), ["Warning alert", "Info notice"]);

  document.querySelector('[data-dismiss-kind="warning"]').click();
  assert.deepEqual(cardBodies(document), ["Info notice"]);
  assert.deepEqual(visibleActions(document), [
    "Dismiss info",
    "Dismiss notifications",
  ]);
});

test("restores persisted alerts newest first", (t) => {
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
  const { document, storage } = setup(t, {
    seed,
    userId: "42",
  });

  assert.deepEqual(cardBodies(document), ["Persisted error", "Old notice"]);
  assert.equal(document.querySelector("[data-alert-count]").textContent, "2");
  assert.deepEqual(
    Array.from(document.querySelectorAll(".alert-card")).map(
      (card) => card.dataset.alertId,
    ),
    ["new", "old"],
  );
  assert.deepEqual(visibleActions(document), [
    "Dismiss successes",
    "Dismiss errors",
    "Dismiss notifications",
  ]);
  assert.equal(storedAlerts(storage, "42").length, 2);
});

test("ingests server cards and survives an htmx swap", (t) => {
  const { document, manager, storage, window } = setup(t, {
    pending: [pendingCard("error", "Server error")],
  });

  assert.deepEqual(cardBodies(document), ["Server error"]);
  assert.equal(
    document.querySelector(".alert-card").getAttribute("role"),
    "alert",
  );
  const stored = storedAlerts(storage);
  assert.deepEqual(
    stored.map((alert) => alert.kind),
    ["error"],
  );
  assert.equal(
    document.querySelector(".alert-card").dataset.alertId,
    stored[0].id,
  );
  assert.match(
    stored[0].id,
    /^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$/i,
  );

  document.getElementById("alerts").outerHTML = collectorMarkup([
    pendingCard("success", "New notice"),
  ]);
  document.dispatchEvent(new window.Event("htmx:afterSwap"));

  assert.deepEqual(cardBodies(document), ["New notice", "Server error"]);
  assert.equal(document.querySelector("[data-alert-count]").textContent, "2");
  assert.deepEqual(
    storedAlerts(storage).map((alert) => alert.kind),
    ["error", "success"],
  );
});

test("ingests pending cards added to the existing collector on htmx swap", (t) => {
  const { document, manager, window } = setup(t);

  manager.showMessage("error", "Existing error");
  document
    .querySelector(".alert-collector-list")
    .insertAdjacentHTML("afterbegin", pendingCard("success", "Pending notice"));
  document.dispatchEvent(new window.Event("htmx:afterSwap"));

  assert.deepEqual(cardBodies(document), ["Pending notice", "Existing error"]);
  assert.equal(document.querySelector("[data-alert-count]").textContent, "2");
});

test("works without sessionStorage", (t) => {
  const { document, manager } = setup(t, { storage: null });

  manager.showMessage("error", "Still rendered");

  assert.deepEqual(cardBodies(document), ["Still rendered"]);
});
