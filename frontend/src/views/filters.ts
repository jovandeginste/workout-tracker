// Keep this bundle out of the global scope: the scripts on the page share the
// global namespace and their minified helper names can collide.
(() => {
  const FILTER_NAMES = ["type", "equipment", "username", "since"];
  const STORE_PREFIX = "workout-filters:";
  const OPEN_STORE_PREFIX = "workout-filters-open:";
  const APPLIED_KEY = "workout-filters-applied";

  function userID() {
    return document.documentElement.dataset.userId || "anonymous";
  }

  function storeKey() {
    return STORE_PREFIX + userID();
  }

  function openStoreKey() {
    return OPEN_STORE_PREFIX + userID();
  }

  function filterParams(params) {
    const result = new URLSearchParams();

    for (const name of FILTER_NAMES) {
      for (const value of params.getAll(name)) {
        result.append(name, value);
      }
    }

    return result;
  }

  function formParams(filter) {
    const result = new URLSearchParams();

    for (const name of FILTER_NAMES) {
      filter.querySelectorAll(`[name="${name}"]`).forEach((element) => {
        if (element.type === "checkbox" || element.type === "radio") {
          if (element.checked) {
            result.append(name, element.value);
          }
        } else {
          result.append(name, element.value);
        }
      });
    }

    return result;
  }

  function knownUsernames() {
    const filter = document.querySelector("[data-workout-filter]");
    if (!filter) {
      return null;
    }

    const usernames = new Set();
    filter.querySelectorAll('[name="username"]').forEach((element) => {
      if (element.value !== "") {
        usernames.add(element.value);
      }
    });

    return usernames;
  }

  // A stored filter can outlive a renamed or deleted user. Drop usernames that
  // are no longer offered by the filter instead of letting the server reject
  // the restored filter.
  function sanitizeFilter(params) {
    const usernames = knownUsernames();
    const result = new URLSearchParams();

    for (const name of FILTER_NAMES) {
      for (const value of params.getAll(name)) {
        if (
          name === "username" &&
          value !== "" &&
          usernames !== null &&
          !usernames.has(value)
        ) {
          continue;
        }

        result.append(name, value);
      }
    }

    return result;
  }

  function applyFilterParams(url, params) {
    for (const name of FILTER_NAMES) {
      url.searchParams.delete(name);
    }

    for (const [name, value] of params) {
      url.searchParams.append(name, value);
    }

    return url;
  }

  function storeFilter(params) {
    const value = params.toString();
    if (!value) {
      localStorage.removeItem(storeKey());
      sessionStorage.removeItem(APPLIED_KEY);
      return;
    }

    localStorage.setItem(storeKey(), value);
    sessionStorage.removeItem(APPLIED_KEY);
  }

  // A page without filter parameters re-uses the filter stored for this user.
  // The applied marker prevents a redirect loop when the stored filter is no
  // longer valid (for example, a deleted user).
  function restoreFilter() {
    const url = new URL(window.location.href);
    const params = filterParams(url.searchParams);
    const stored = localStorage.getItem(storeKey());
    const value = params.toString();

    if (value) {
      const sanitized = sanitizeFilter(params);
      const sanitizedValue = sanitized.toString();

      if (sanitizedValue !== value && stored === value) {
        storeFilter(sanitized);
        window.location.replace(applyFilterParams(url, sanitized).toString());
        return;
      }

      storeFilter(sanitized);
      return;
    }

    if (!stored) {
      return;
    }

    const sanitized = sanitizeFilter(new URLSearchParams(stored));
    const sanitizedValue = sanitized.toString();

    if (sanitizedValue !== stored) {
      storeFilter(sanitized);
    }

    if (
      !sanitizedValue ||
      sessionStorage.getItem(APPLIED_KEY) === sanitizedValue
    ) {
      return;
    }

    sessionStorage.setItem(APPLIED_KEY, sanitizedValue);
    applyFilterParams(url, sanitized);
    window.location.replace(url.toString());
  }

  if (document.readyState === "loading") {
    document.addEventListener("DOMContentLoaded", restoreFilter);
  } else {
    restoreFilter();
  }

  document.addEventListener("change", (event) => {
    const filter = document.querySelector("[data-workout-filter]");
    const form = filter?.closest("form");

    if (!filter || !form || !form.contains(event.target)) {
      return;
    }

    storeFilter(formParams(filter));
  });

  document.addEventListener("click", (event) => {
    if (!event.target.closest("[data-filter-reset]")) {
      return;
    }

    localStorage.removeItem(storeKey());
    sessionStorage.removeItem(APPLIED_KEY);
  });

  function filterDetails() {
    return document.querySelector("[data-workout-filter]")?.closest("details");
  }

  function restoreFilterOpen() {
    const details = filterDetails();
    const stored = localStorage.getItem(openStoreKey());

    if (details && stored) {
      details.open = stored === "open";
    }
  }

  document.addEventListener("DOMContentLoaded", restoreFilterOpen);
  document.addEventListener("htmx:afterSwap", restoreFilterOpen);

  document.addEventListener(
    "toggle",
    (event) => {
      const details = event.target;
      if (
        !(details instanceof HTMLDetailsElement) ||
        !details.querySelector("[data-workout-filter]")
      ) {
        return;
      }

      localStorage.setItem(openStoreKey(), details.open ? "open" : "closed");
    },
    true,
  );
})();
