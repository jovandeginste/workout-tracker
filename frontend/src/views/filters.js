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

  function storeFilter(params) {
    const value = params.toString();
    if (!value) {
      return;
    }

    localStorage.setItem(storeKey(), value);
    sessionStorage.removeItem(APPLIED_KEY);
  }

  // A page without filter parameters re-uses the filter stored for this user.
  // The applied marker prevents a redirect loop when the stored filter is no
  // longer valid (for example, a deleted user).
  (function restoreFilter() {
    const url = new URL(window.location.href);
    const params = filterParams(url.searchParams);

    if (params.toString()) {
      storeFilter(params);
      return;
    }

    const stored = localStorage.getItem(storeKey());
    if (!stored || sessionStorage.getItem(APPLIED_KEY) === stored) {
      return;
    }

    sessionStorage.setItem(APPLIED_KEY, stored);

    for (const [name, value] of new URLSearchParams(stored)) {
      url.searchParams.append(name, value);
    }

    window.location.replace(url.toString());
  })();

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
