import ApexCharts from "apexcharts";
import { chartTheme } from "../../chart";

/*
  A small line chart for body metrics. The series and their types are rendered
  by the server, so the same element draws the weight with its trend, the waist
  and the comparison between users.

  Attributes:
    series: JSON array of { name, data: [[unix milliseconds, value], ...] }
    types:  JSON array of "line" | "scatter", one per series
    unit:   unit shown next to a value, e.g. "kg" or "%"
    height: chart height in pixels
*/
class WtBodyChart extends HTMLElement {
  connectedCallback() {
    const series = JSON.parse(this.getAttribute("series") || "[]");
    const types = JSON.parse(this.getAttribute("types") || "[]");
    const unit = this.getAttribute("unit") || "";
    const height = parseInt(this.getAttribute("height") || "280", 10);

    if (series.length === 0) {
      return;
    }

    const theme = chartTheme();
    const el = document.createElement("div");
    this.appendChild(el);

    new ApexCharts(el, {
      theme: { mode: theme.dark ? "dark" : "light" },
      chart: {
        width: "99%",
        height,
        type: "line",
        animations: { enabled: false },
        toolbar: { show: false },
        zoom: { enabled: false },
      },
      series: series.map((s, i) => ({
        name: s.name,
        type: types[i] || "line",
        data: s.data,
      })),
      stroke: {
        curve: "straight",
        width: series.map((_, i) => (types[i] === "scatter" ? 0 : 2)),
      },
      markers: {
        size: series.map((_, i) => (types[i] === "scatter" ? 3 : 0)),
      },
      dataLabels: { enabled: false },
      legend: { show: series.length > 1 },
      grid: { borderColor: theme.gridColor },
      xaxis: {
        type: "datetime",
        labels: { datetimeUTC: false, style: { colors: theme.fgColor } },
      },
      yaxis: {
        labels: {
          style: { colors: theme.fgColor },
          formatter: (value) => `${Math.round(value * 10) / 10} ${unit}`,
        },
      },
      tooltip: {
        x: { format: "dd MMM yyyy" },
        y: { formatter: (value) => `${Math.round(value * 100) / 100} ${unit}` },
      },
    }).render();
  }
}

customElements.define("wt-body-chart", WtBodyChart);
