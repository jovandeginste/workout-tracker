const DEFAULT_INFO_TIMEOUT_MS = 8000;

type AlertKind = "success" | "info" | "warning" | "error";

interface Alert {
  id: string;
  kind: AlertKind;
  html: string;
  createdAt: number;
  expiresAt: number | null;
}

interface AlertManagerOptions {
  window?: Window;
  document?: Document;
  storage?: Storage | null;
  infoTimeoutMs?: number;
}

export function createAlertManager(options: AlertManagerOptions = {}) {
  const win = options.window || globalThis.window;
  const doc = options.document || globalThis.document;
  const storage = "storage" in options ? options.storage : getSessionStorage();

  const STORAGE_PREFIX = "workout-alerts:";
  const infoTimeoutMs = options.infoTimeoutMs ?? DEFAULT_INFO_TIMEOUT_MS;
  const ENTER_ANIMATION_MS = 320;
  const LEAVE_ANIMATION_MS = 180;
  const ICONS: Record<AlertKind, string> = {
    success: "icon-[fa6-solid--circle-check]",
    info: "icon-[fa6-solid--circle-info]",
    warning: "icon-[fa6-solid--triangle-exclamation]",
    error: "icon-[fa6-solid--circle-exclamation]",
  };
  const ACTION_KINDS: AlertKind[] = ["success", "warning", "error", "info"];
  const NOTIFICATION_KINDS = new Set<AlertKind>(["success", "info"]);
  const ACTION_LABELS = {
    error: "Dismiss errors",
    info: "Dismiss info",
    notifications: "Dismiss notifications",
    success: "Dismiss successes",
    warning: "Dismiss warnings",
  };

  let alerts: Alert[] = [];
  let initialized = false;
  let renderedStack: HTMLElement | null = null;
  const timers = new Map<string, number>();

  function getSessionStorage(): Storage | null {
    try {
      return globalThis.sessionStorage;
    } catch {
      return null;
    }
  }

  function userID() {
    return doc.documentElement.dataset.userId || "anonymous";
  }

  function storageKey() {
    return STORAGE_PREFIX + userID();
  }

  function normalizeKind(kind: unknown): AlertKind {
    switch (String(kind || "").toLowerCase()) {
      case "error":
      case "danger":
      case "dangerous":
      case "alert":
        return "error";
      case "warning":
      case "warn":
        return "warning";
      case "success":
      case "notice":
        return "success";
      case "info":
      case "notification":
      default:
        return "info";
    }
  }

  function isTimedKind(kind: AlertKind): boolean {
    return NOTIFICATION_KINDS.has(kind);
  }

  function newAlertID() {
    const crypto = win.crypto || globalThis.crypto;
    if (crypto && typeof crypto.randomUUID === "function") {
      return crypto.randomUUID();
    }

    if (crypto && typeof crypto.getRandomValues === "function") {
      const bytes = new Uint8Array(16);
      crypto.getRandomValues(bytes);
      bytes[6] = (bytes[6] & 0x0f) | 0x40;
      bytes[8] = (bytes[8] & 0x3f) | 0x80;
      const hex = Array.from(bytes, (byte) =>
        byte.toString(16).padStart(2, "0"),
      ).join("");
      const groups = [
        hex.slice(0, 8),
        hex.slice(8, 12),
        hex.slice(12, 16),
        hex.slice(16, 20),
        hex.slice(20),
      ];

      return groups.join("-");
    }

    return "xxxxxxxx-xxxx-4xxx-yxxx-xxxxxxxxxxxx".replace(/[xy]/g, (char) => {
      const random = (Math.random() * 16) | 0;
      const value = char === "x" ? random : (random & 0x3) | 0x8;
      return value.toString(16);
    });
  }

  function alertExpiry(
    kind: AlertKind,
    createdAt: number,
    expiresAt?: unknown,
  ): number | null {
    if (!isTimedKind(kind)) {
      return null;
    }

    if (typeof expiresAt === "number") {
      return expiresAt;
    }

    return createdAt + infoTimeoutMs;
  }

  function loadAlerts() {
    if (!storage) {
      return [];
    }

    const now = Date.now();

    try {
      const raw = storage.getItem(storageKey());
      if (!raw) {
        return [];
      }

      const parsed = JSON.parse(raw);
      if (!Array.isArray(parsed)) {
        return [];
      }

      return parsed
        .filter(
          (alert) =>
            alert &&
            typeof alert.id === "string" &&
            typeof alert.html === "string" &&
            typeof alert.createdAt === "number",
        )
        .map((alert) => {
          const kind = normalizeKind(alert.kind);
          const createdAt = alert.createdAt;

          return {
            id: alert.id,
            kind,
            html: alert.html,
            createdAt,
            expiresAt: alertExpiry(kind, createdAt, alert.expiresAt),
          };
        })
        .filter((alert) => !alert.expiresAt || alert.expiresAt > now);
    } catch {
      return [];
    }
  }

  function saveAlerts() {
    if (!storage) {
      return;
    }

    try {
      if (alerts.length === 0) {
        storage.removeItem(storageKey());
        return;
      }

      storage.setItem(storageKey(), JSON.stringify(alerts));
    } catch {
      // storage can be unavailable; keep the in-memory list working.
    }
  }

  function actionLabel(stack, kind) {
    const key = `labelDismiss${kind[0].toUpperCase()}${kind.slice(1)}`;
    return stack.dataset[key] || ACTION_LABELS[kind];
  }

  function createCollector() {
    const stack = doc.createElement("div");
    stack.id = "alerts";
    stack.className = "alert-collector";
    stack.setAttribute("aria-live", "polite");
    stack.hidden = true;

    const header = doc.createElement("div");
    header.className = "alert-collector-header";

    const title = doc.createElement("span");
    title.className = "alert-collector-title";
    const titleText = doc.createElement("span");
    titleText.textContent = "Notifications";
    const count = doc.createElement("span");
    count.className = "alert-collector-count";
    count.dataset.alertCount = "";
    count.hidden = true;
    title.append(titleText, count);

    const actions = doc.createElement("div");
    actions.className = "alert-collector-actions";

    header.append(title, actions);

    const list = doc.createElement("div");
    list.className = "alert-collector-list";
    stack.append(header, list);

    doc.body.appendChild(stack);
    return stack;
  }

  function currentStack() {
    let stack = doc.getElementById("alerts");
    if (stack) {
      return stack;
    }

    return createCollector();
  }

  function collectorList(stack) {
    let list = stack.querySelector(".alert-collector-list");
    if (list) {
      return list;
    }

    list = doc.createElement("div");
    list.className = "alert-collector-list";
    stack.appendChild(list);
    return list;
  }

  function collectorActions(stack) {
    let actions = stack.querySelector(".alert-collector-actions");
    if (!actions) {
      actions = doc.createElement("div");
      actions.className = "alert-collector-actions";
      const header = stack.querySelector(".alert-collector-header") || stack;
      header.appendChild(actions);
    }

    if (!actions.querySelector(".alert-collector-action")) {
      [...ACTION_KINDS, "notifications"].forEach((kind) => {
        const button = doc.createElement("button");
        button.type = "button";
        button.className = "alert-collector-action";
        if (kind === "notifications") {
          button.dataset.dismissNotifications = "true";
        } else {
          button.dataset.dismissKind = kind;
        }
        button.textContent = actionLabel(stack, kind);
        button.hidden = true;
        actions.appendChild(button);
      });
    }

    return actions;
  }

  function findCard(stack, id) {
    return (
      Array.from(stack.querySelectorAll(".alert-card")).find(
        (card) => card.dataset.alertId === id,
      ) || null
    );
  }

  function cardsByID(list) {
    const cards = new Map();
    list.querySelectorAll(".alert-card").forEach((card) => {
      if (card.dataset.alertId) {
        cards.set(card.dataset.alertId, card);
      }
    });
    return cards;
  }

  function clearTimer(id) {
    const timer = timers.get(id);
    if (timer !== undefined) {
      win.clearTimeout(timer);
      timers.delete(id);
    }
  }

  function createCard(alert, stack) {
    const card = doc.createElement("div");
    card.className = `alert-card alert-card-${alert.kind}`;
    card.dataset.alertId = alert.id;
    card.dataset.alertKind = alert.kind;
    card.setAttribute("role", alert.kind === "error" ? "alert" : "status");

    const iconWrap = doc.createElement("span");
    iconWrap.className = "alert-card-icon";
    iconWrap.setAttribute("aria-hidden", "true");
    const icon = doc.createElement("span");
    icon.className = `icon-decoration ${ICONS[alert.kind] || ICONS.info}`;
    iconWrap.appendChild(icon);

    const body = doc.createElement("div");
    body.className = "alert-card-body";
    body.innerHTML = alert.html;

    const dismiss = doc.createElement("button");
    dismiss.type = "button";
    dismiss.className = "alert-card-dismiss";
    const dismissLabel = stack.dataset.dismissLabel || "Dismiss";
    dismiss.title = dismissLabel;
    dismiss.setAttribute("aria-label", dismissLabel);
    const dismissIcon = doc.createElement("span");
    dismissIcon.className = "icon-decoration icon-[fa6-solid--xmark]";
    dismiss.appendChild(dismissIcon);
    dismiss.addEventListener("click", () => dismissAlert(alert.id));

    card.append(iconWrap, body, dismiss);

    if (isTimedKind(alert.kind) && alert.expiresAt) {
      const timer = doc.createElement("span");
      timer.className = "alert-card-timer";
      timer.setAttribute("aria-hidden", "true");
      const total = Math.max(1, alert.expiresAt - alert.createdAt);
      const elapsed = Math.max(0, Date.now() - alert.createdAt);
      timer.style.animationDuration = `${total}ms`;
      timer.style.animationDelay = `-${Math.min(elapsed, total)}ms`;
      card.appendChild(timer);
    }

    return card;
  }

  function prefersReducedMotion() {
    if (!win.matchMedia) {
      return false;
    }

    return win.matchMedia("(prefers-reduced-motion: reduce)").matches;
  }

  function animateIn(card) {
    if (prefersReducedMotion()) {
      return;
    }

    card.classList.add("is-entering");
    const finish = (event) => {
      if (event.target !== card) {
        return;
      }
      card.classList.remove("is-entering");
      card.removeEventListener("animationend", finish);
    };
    card.addEventListener("animationend", finish);
    win.setTimeout(
      () => card.classList.remove("is-entering"),
      ENTER_ANIMATION_MS + 100,
    );
  }

  function removeCard(card) {
    if (!card) {
      return;
    }

    const stack = card.closest(".alert-collector");
    if (prefersReducedMotion()) {
      card.remove();
      updateCollector(stack);
      return;
    }

    card.classList.remove("is-entering");
    card.classList.add("is-leaving");
    let removed = false;
    const remove = () => {
      if (removed) {
        return;
      }
      removed = true;
      card.remove();
      updateCollector(stack);
    };
    card.addEventListener("animationend", (event) => {
      if (event.target === card) {
        remove();
      }
    });
    win.setTimeout(remove, LEAVE_ANIMATION_MS + 100);
  }

  function dismissAlert(id, animate = true) {
    clearTimer(id);
    const index = alerts.findIndex((alert) => alert.id === id);
    if (index === -1) {
      return;
    }
    alerts.splice(index, 1);
    saveAlerts();

    const stack = doc.getElementById("alerts");
    const card = stack ? findCard(stack, id) : null;
    if (card) {
      if (animate) {
        removeCard(card);
      } else {
        card.remove();
      }
    }
    updateCollector(stack);
  }

  function dismissAlerts(predicate) {
    const ids = new Set();
    alerts = alerts.filter((alert) => {
      if (!predicate(alert)) {
        return true;
      }
      ids.add(alert.id);
      return false;
    });
    if (ids.size === 0) {
      return;
    }

    const stack = doc.getElementById("alerts");
    ids.forEach((id) => clearTimer(id));
    saveAlerts();

    if (stack) {
      const cards = cardsByID(collectorList(stack));
      ids.forEach((id) => {
        const card = cards.get(id);
        if (card) {
          removeCard(card);
        }
      });
    }
    updateCollector(stack);
  }

  function scheduleDismiss(alert) {
    clearTimer(alert.id);
    if (!isTimedKind(alert.kind) || !alert.expiresAt) {
      return;
    }
    const delay = Math.max(0, alert.expiresAt - Date.now());
    timers.set(
      alert.id,
      win.setTimeout(() => dismissAlert(alert.id), delay),
    );
  }

  function ingestPending(stack) {
    const pending = Array.from(
      stack.querySelectorAll(".alert-card[data-alert-pending]"),
    );
    if (pending.length === 0) {
      return;
    }

    const now = Date.now();
    pending.forEach((card) => {
      const kind = normalizeKind(
        card.dataset.alertKind || card.dataset.alertType,
      );
      const body = card.querySelector(".alert-card-body");
      if (body) {
        addAlert({
          id: newAlertID(),
          kind,
          html: body.innerHTML,
          createdAt: now,
          expiresAt: alertExpiry(kind, now),
        });
      }
      card.remove();
    });
    saveAlerts();
  }

  function addAlert(alert) {
    alerts.push(alert);
  }

  function updateCollector(stack) {
    if (!stack) {
      return;
    }

    const list = collectorList(stack);
    const actions = collectorActions(stack);
    const count = stack.querySelector("[data-alert-count]");
    const kinds = new Set(alerts.map((alert) => alert.kind));

    if (count) {
      count.textContent = alerts.length > 0 ? String(alerts.length) : "";
      count.hidden = alerts.length === 0;
    }

    const hasNotifications = Array.from(NOTIFICATION_KINDS).some((kind) =>
      kinds.has(kind),
    );

    actions.querySelectorAll(".alert-collector-action").forEach((button) => {
      if (button.dataset.dismissNotifications !== undefined) {
        button.hidden = !hasNotifications;
        return;
      }
      button.hidden = !kinds.has(button.dataset.dismissKind);
    });

    const hasCards = list.querySelector(".alert-card") !== null;
    stack.hidden = alerts.length === 0 && !hasCards;
  }

  function mountAlert(alert, stack) {
    const list = collectorList(stack);
    const card = createCard(alert, stack);
    list.prepend(card);
    if (Date.now() - alert.createdAt < 500) {
      animateIn(card);
    }
    scheduleDismiss(alert);
    return card;
  }

  function removeExpiredAlerts() {
    const now = Date.now();
    const expiredIDs = new Set(
      alerts
        .filter((alert) => alert.expiresAt && alert.expiresAt <= now)
        .map((alert) => alert.id),
    );
    if (expiredIDs.size === 0) {
      return false;
    }

    expiredIDs.forEach((id) => clearTimer(id));
    alerts = alerts.filter((alert) => !expiredIDs.has(alert.id));
    saveAlerts();

    const stack = doc.getElementById("alerts");
    if (stack) {
      const cards = cardsByID(collectorList(stack));
      expiredIDs.forEach((id) => {
        const card = cards.get(id);
        if (card) {
          card.remove();
        }
      });
      updateCollector(stack);
    }

    return true;
  }

  function reconcile() {
    if (!initialized) {
      return;
    }

    const stack = currentStack();
    const list = collectorList(stack);
    ingestPending(stack);
    removeExpiredAlerts();

    const now = Date.now();
    const activeIDs = new Set(alerts.map((alert) => alert.id));
    const cards = cardsByID(list);
    list.querySelectorAll(".alert-card").forEach((card) => {
      if (!activeIDs.has(card.dataset.alertId)) {
        card.remove();
      }
    });

    for (const alert of alerts) {
      if (cards.has(alert.id)) {
        scheduleDismiss(alert);
      } else {
        mountAlert(alert, stack);
      }
    }

    renderedStack = stack;
    updateCollector(stack);
  }

  function hasPendingAlerts(stack) {
    return stack.querySelector(".alert-card[data-alert-pending]") !== null;
  }

  function handleAfterSwap() {
    const stack = doc.getElementById("alerts");
    if (stack && stack === renderedStack && !hasPendingAlerts(stack)) {
      return;
    }

    reconcile();
  }

  function showMessage(kind, message) {
    if (!initialized) {
      initAlerts();
    }

    const normalizedKind = normalizeKind(kind);
    const body = doc.createElement("div");
    body.textContent = message;
    const now = Date.now();
    const alert = {
      id: newAlertID(),
      kind: normalizedKind,
      html: body.innerHTML,
      createdAt: now,
      expiresAt: alertExpiry(normalizedKind, now),
    };
    addAlert(alert);
    saveAlerts();
    const stack = currentStack();
    mountAlert(alert, stack);
    renderedStack = stack;
    updateCollector(stack);
  }

  function initAlerts() {
    if (initialized) {
      return;
    }
    initialized = true;
    alerts = loadAlerts();

    doc.addEventListener("htmx:afterSwap", handleAfterSwap);
    doc.addEventListener("click", (event) => {
      const button = event.target.closest(".alert-collector-action");
      if (!button || !button.closest(".alert-collector")) {
        return;
      }

      if (button.dataset.dismissNotifications !== undefined) {
        dismissAlerts((alert) => NOTIFICATION_KINDS.has(alert.kind));
        return;
      }

      const kind = button.dataset.dismissKind;
      if (kind) {
        dismissAlerts((alert) => alert.kind === kind);
      }
    });
    doc.addEventListener("visibilitychange", () => {
      if (!doc.hidden) {
        removeExpiredAlerts();
      }
    });
    win.addEventListener("pageshow", (event) => {
      if (event.persisted) {
        alerts = loadAlerts();
        reconcile();
      }
    });

    reconcile();
  }

  function start() {
    if (doc.readyState === "loading") {
      doc.addEventListener(
        "DOMContentLoaded",
        () => {
          if (!initialized) {
            initAlerts();
          } else {
            reconcile();
          }
        },
        { once: true },
      );
    } else {
      initAlerts();
    }
  }

  return { start, showMessage };
}
