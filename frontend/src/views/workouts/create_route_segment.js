import * as L from "leaflet";
import "leaflet/dist/leaflet.css";
import { endpointMarker, streetLayer } from "../../map.js";

class CreateRouteSegmentMap extends HTMLElement {
  constructor() {
    super();

    this.startMarker = null;
    this.endMarker = null;
    this.baseLine = null;
    this.usedLine = null;
  }

  connectedCallback() {
    this.style.display = "block";

    this.center = JSON.parse(this.getAttribute("map-center") || "[0, 0]");
    this.points = JSON.parse(this.getAttribute("map-points") || "[]");
    if (this.points.length !== 0) {
      this.makeMap();
    }

    document.addEventListener("DOMContentLoaded", () => {
      this.updateAll();
    });
  }

  makeMap() {
    const map = L.map(this, {
      fadeAnimation: false,
    }).setView(this.center, 15);
    streetLayer().addTo(map);
    L.control.scale().addTo(map);

    // Draw the full route first. The selected part is drawn on top, so unused
    // parts that revisit the same loop cannot cover the selected part.
    const polyLineProperties = {
      weight: 4,
      interactive: false,
    };

    const route = this.points.map((pt) => [pt.lat, pt.lng]);
    this.baseLine = L.polyline(route, {
      ...polyLineProperties,
      color: "#FF0000",
      opacity: 0.5,
    }).addTo(map);
    this.usedLine = L.polyline([], {
      ...polyLineProperties,
      color: "#00FF00",
    }).addTo(map);

    let last = this.points[this.points.length - 1];
    this.endMarker = endpointMarker([last.lat, last.lng], "red").addTo(map);

    let first = this.points[0];
    this.startMarker = endpointMarker([first.lat, first.lng], "green").addTo(
      map,
    );

    map.fitBounds(this.baseLine.getBounds(), { animate: false });
  }

  updateStart() {
    const start = Number(document.getElementById("start").value);
    const end = Number(document.getElementById("end").value);

    document.getElementById("start-show").textContent = start;
    this.startMarker.setLatLng(
      new L.LatLng(this.points[start - 1].lat, this.points[start - 1].lng),
    );

    if (start > end) {
      document.getElementById("end").value = start;
      this.updateEnd();
      return;
    }

    this.updateInfo();
  }

  updateEnd() {
    const start = Number(document.getElementById("start").value);
    const end = Number(document.getElementById("end").value);

    document.getElementById("end-show").textContent = end;
    this.endMarker.setLatLng(
      new L.LatLng(this.points[end - 1].lat, this.points[end - 1].lng),
    );

    if (start > end) {
      document.getElementById("start").value = end;
      this.updateStart();
      return;
    }

    this.updateInfo();
  }

  updateAll() {
    this.updateStart();
    this.updateEnd();
    this.updateInfo();
  }

  updateInfo() {
    this.updateDistance();
    this.updateLines();
  }

  updateDistance() {
    const start = Number(document.getElementById("start").value);
    const end = Number(document.getElementById("end").value);

    const d = this.points[end - 1].distance - this.points[start - 1].distance;
    document.getElementById("distance-show").textContent = d.toFixed(2) + " m";
  }

  updateLines() {
    const start = Number(document.getElementById("start").value);
    const end = Number(document.getElementById("end").value);

    const selected = this.points
      .slice(start - 1, end)
      .map((pt) => [pt.lat, pt.lng]);

    this.usedLine.setLatLngs(selected);
  }
}

customElements.define("create-route-segment-map", CreateRouteSegmentMap);
