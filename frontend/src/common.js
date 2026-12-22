// Close all modals when press ESC
document.onkeydown = function (event) {
  event = event || window.event;
  if (event.keyCode === 27) {
    document
      .getElementsByTagName("body")[0]
      .classList.remove("overflow-y-hidden");
    let modals = document.getElementsByClassName("modal");
    Array.prototype.slice.call(modals).forEach((i) => {
      i.style.display = "none";
    });
  }
};

globalThis.toggleTextPassword = function toggleTextPassword(el, id) {
  var x = document.getElementById(id);

  if (x.type === "password") {
    x.type = "text";
  } else {
    x.type = "password";
  }
};

globalThis.copyToClipboard = function copyToClipboard(id) {
  // Get the text field
  var copyText = document.getElementById(id);

  // Select the text field
  copyText.select();
  // Get the text field
  copyText.setSelectionRange(0, 99999); // For mobile devices

  // Copy the text inside the text field
  navigator.clipboard.writeText(copyText.value);
  var noticeText = copyText.getAttribute("data-notice");
  if (noticeText != null) {
    showMessage("notice", noticeText);
  }
};

globalThis.showMessage = function showMessage(cls, message) {
  var al = document.getElementById("alerts");

  var msg = document.createElement("div");
  msg.classList.add(cls);
  msg.innerText = message;

  al.appendChild(msg);
};

globalThis.geoJson2heat = function geoJson2heat(geojson, intensity) {
  return geojson.features.map(function (feature) {
    return [
      parseFloat(feature.geometry.coordinates[1]),
      parseFloat(feature.geometry.coordinates[0]),
      intensity,
    ];
  });
};

globalThis.editDaily = function editDaily(obj) {
  var date = obj.getAttribute("data-date");
  var height = obj.getAttribute("data-height");
  var weight = obj.getAttribute("data-weight");
  var waist = obj.getAttribute("data-waist");
  var steps = obj.getAttribute("data-steps");

  document.getElementById("date").value = date;
  document.getElementById("height").value = height;
  document.getElementById("weight").value = weight;
  document.getElementById("steps").value = steps;

  var waistInput = document.getElementById("waist");
  if (waistInput) {
    waistInput.value = waist;
  }

  readDailyHeight();

  var panel = document.getElementById("measurement-panel");
  if (panel) {
    scrollToDailyPanel(panel);
  }
};

function flashDailyPanel(panel) {
  panel.classList.remove("panel-flash");
  void panel.offsetWidth;
  panel.classList.add("panel-flash");
  panel.onanimationend = function (event) {
    if (event.target === panel || event.target.tagName === "TABLE") {
      panel.classList.remove("panel-flash");
    }
  };
}

function scrollToDailyPanel(panel) {
  var reduceMotion =
    window.matchMedia &&
    window.matchMedia("(prefers-reduced-motion: reduce)").matches;

  panel.scrollIntoView({
    behavior: reduceMotion ? "auto" : "smooth",
    block: "start",
  });

  if (reduceMotion || Math.abs(panel.getBoundingClientRect().top) < 1) {
    flashDailyPanel(panel);
    return;
  }

  var startY = window.scrollY;
  var lastY = window.scrollY;
  var stableFrames = 0;
  var moved = false;
  var frames = 0;

  var check = function () {
    var y = window.scrollY;
    frames += 1;
    if (y !== startY) {
      moved = true;
    }
    if (y === lastY) {
      stableFrames += 1;
    } else {
      stableFrames = 0;
      lastY = y;
    }

    if (
      Math.abs(panel.getBoundingClientRect().top) < 1 ||
      (moved && stableFrames >= 3) ||
      (!moved && frames > 6) ||
      frames > 180
    ) {
      flashDailyPanel(panel);
      return;
    }

    window.requestAnimationFrame(check);
  };

  window.requestAnimationFrame(check);
}

globalThis.updateDailyHeight = function updateDailyHeight() {
  var ft = document.getElementById("ft");
  var inch = document.getElementById("in");
  var height = document.getElementById("height");

  if (!ft || !inch || !height) {
    return;
  }

  height.value = parseInt(ft.value) * 12 + parseInt(inch.value);
};

globalThis.readDailyHeight = function readDailyHeight() {
  var ft = document.getElementById("ft");
  var inch = document.getElementById("in");
  var height = document.getElementById("height");

  if (!ft || !inch || !height) {
    return;
  }

  ft.value = Math.floor(height.value / 12);
  inch.value = height.value % 12;
};

function updateMapSize(mapEl) {
  if (mapEl && typeof mapEl.updateSize === "function") {
    requestAnimationFrame(() => mapEl.updateSize());
  }
}

globalThis.fullMap = function fullMap(map) {
  const mapEl = document.getElementById(map);
  const container = mapEl?.closest("[data-map-container]");

  if (!container) {
    return false;
  }

  container.classList.toggle("full-size");
  updateMapSize(mapEl);

  return false;
};

globalThis.toggleMapFullscreen = function toggleMapFullscreen(map) {
  const mapEl = document.getElementById(map);
  const container = mapEl?.closest("[data-map-container]");

  if (!container) {
    return false;
  }

  if (document.fullscreenElement) {
    document.exitFullscreen().then(
      () => updateMapSize(mapEl),
      () => updateMapSize(mapEl),
    );

    return false;
  }

  if (typeof container.requestFullscreen !== "function") {
    return fullMap(map);
  }

  container.requestFullscreen().then(
    () => updateMapSize(mapEl),
    () => fullMap(map),
  );

  return false;
};

document.addEventListener("fullscreenchange", () => {
  document.querySelectorAll("wt-map, wt-heatmap").forEach(updateMapSize);
});

globalThis.showTab = function showTab(parentId, elemId) {
  var parent = document.getElementById(parentId);
  if (!parent) return;

  var origSize = parent.offsetHeight;
  if (parent.style.minHeight === "") {
    parent.style.minHeight = origSize + "px";
  }

  parent.querySelectorAll(".tabbed-content .tab").forEach((element) => {
    if (element.id === "tab-" + elemId) {
      element.classList.add("selected");
    } else if (element.id === "content-" + elemId) {
      element.classList.add("selected");
    } else {
      element.classList.remove("selected");
    }
  });

  // We only let the height increase, this avoids jarring transitions and
  // scrolling
  var newSize = parent.offsetHeight;
  parent.style.minHeight = Math.max(origSize, newSize) + "px";
};

// Keep the "All" pill and specific pills mutually exclusive.
document.addEventListener(
  "change",
  (event) => {
    const input = event.target;
    if (
      !(input instanceof HTMLInputElement) ||
      !["type", "equipment", "username"].includes(input.name)
    ) {
      return;
    }

    const group = input.closest(
      ".workout-types, .workout-equipment, .workout-users",
    );
    if (!group) {
      return;
    }

    const all = group.querySelector(`input[name="${input.name}"][id$="_all"]`);

    if (!input.checked) {
      if (all && !group.querySelector(`input[name="${input.name}"]:checked`)) {
        all.checked = true;
      }
      return;
    }

    if (input === all) {
      group.querySelectorAll(`input[name="${input.name}"]`).forEach((other) => {
        if (other !== input) other.checked = false;
      });
    } else if (all) {
      all.checked = false;
    }
  },
  true,
);
