import ApexCharts from "apexcharts";
import { chartTheme, saveConfig } from "../../chart";
import { formatDuration } from "../../helpers";
import {
  colorForType,
  matchesWorkoutTypes,
  trendCutoffFromSince,
  trendSegments,
} from "../../trend";

function escapeHtml(value) {
  return String(value).replace(
    /[&<>"']/g,
    (char) =>
      ({
        "&": "&amp;",
        "<": "&lt;",
        ">": "&gt;",
        '"': "&quot;",
        "'": "&#39;",
      })[char],
  );
}

class WtStatistic extends HTMLElement {
  constructor() {
    super();
  }

  connectedCallback() {
    this.stats = JSON.parse(this.getAttribute("stats") || `{}`);
    this.preferredUnits = JSON.parse(
      this.getAttribute("preferred-units") || `{}`,
    );
    this.filterNoDuration = this.getAttribute("filter-no-duration") !== null;
    this.unit = this.getAttribute("unit");
    this.type = this.getAttribute("type");
    this.workoutTypes =
      JSON.parse(this.getAttribute("workout-types") || `[]`) || [];
    this.chartType = this.getAttribute("chart-type") === "bar" ? "bar" : "line";
    this.per = this.getAttribute("per") || "month";

    if (!this.stats || !this.stats.buckets) {
      console.warn("No stats provided for WtStatistic");
      return;
    }

    const options = this.getChartOptions();
    const series = this.getSeriesData();

    const el = document.createElement("div");
    this.appendChild(el);

    new ApexCharts(el, {
      ...options,
      series,
    }).render();
  }

  getChartOptions() {
    const theme = chartTheme().dark ? "dark" : "light";

    const isBar = this.chartType === "bar";

    const options = {
      theme: { mode: theme },
      chart: {
        width: "99%",
        height: 300,
        animations: { enabled: false },
        toolbar: { show: false },
        type: this.chartType,
      },
      dataLabels: { enabled: false },
      legend: {
        position: "top",
        clusterGroupedSeries: false,
        onItemClick: { toggleDataSeries: false },
        onItemHover: { highlightDataSeries: false },
        formatter: (name) => escapeHtml(this.seriesLabel(name)),
      },
      stroke: isBar ? { width: 0 } : { curve: "straight", width: 2 },
      markers: { size: 0 },
      tooltip: {
        x: { format: this.per === "year" ? "yyyy" : "MMM 'yy" },
        y: { title: { formatter: (name) => this.tooltipTitle(name) } },
      },
      xaxis: { type: "datetime" },
    };

    if (this.type === "durationSeconds") {
      this.setupDurationOptions(options);
    } else if (this.type.startsWith("local")) {
      this.setupValueOptions(options);
    }

    return options;
  }

  setupDurationOptions(options) {
    options.tooltip.y = {
      formatter: (val) => formatDuration(val),
      title: { formatter: (name) => this.tooltipTitle(name) },
    };
    options.yaxis = [
      {
        labels: {
          formatter: (val) => formatDuration(val),
        },
      },
    ];
  }

  setupValueOptions(options) {
    const series = this.getSeriesData();
    if (series.length === 0) return;

    const hasStandard = series.some((s) => !s.isNautical);
    const hasNautical = series.some((s) => s.isNautical);

    const firstStandardSeries = series.find((s) => !s.isNautical);
    const firstNauticalSeries = series.find((s) => s.isNautical);

    const isElevation = this.type.includes("Up");

    let standardUnitKey = "speed";
    if (this.type.includes("Distance")) {
      standardUnitKey = "distance";
    } else if (isElevation) {
      standardUnitKey = "elevation";
    }
    const standardUnit = this.preferredUnits[standardUnitKey];
    const nauticalUnit = this.type.includes("Distance") ? "nm" : "kn";

    const formatStandardValue = isElevation
      ? (val) => Math.round(val) + " " + standardUnit
      : (val) => val.toFixed(1) + " " + standardUnit;

    const yaxis = [];

    series.forEach((s) => {
      if (!s.isNautical) {
        // Standard series
        yaxis.push({
          seriesName: firstStandardSeries.name,
          show: s.name === firstStandardSeries.name,
          title: { text: standardUnit },
          labels: {
            formatter: formatStandardValue,
          },
        });
      } else {
        // Nautical series
        yaxis.push({
          seriesName: firstNauticalSeries.name,
          show: s.name === firstNauticalSeries.name,
          opposite: hasStandard,
          min: 0,
          title: { text: nauticalUnit },
          labels: {
            formatter: (val) => val.toFixed(1) + " " + nauticalUnit,
          },
        });
      }
    });

    options.yaxis = yaxis;

    options.tooltip.y = series.map(() => ({
      formatter: (val, { dataPointIndex, w, seriesIndex }) => {
        const unit = w.config.series[seriesIndex].data[dataPointIndex].unit;
        return val + (unit ? " " + unit : "");
      },
      title: { formatter: (name) => this.tooltipTitle(name) },
    }));
  }

  seriesLabel(name) {
    return this.stats?.buckets?.[name]?.localWorkoutType || name;
  }

  tooltipTitle(name) {
    return escapeHtml(this.seriesLabel(name)) + ": ";
  }

  getSeriesData() {
    const entries = Object.entries(this.stats.buckets).filter(([type]) =>
      matchesWorkoutTypes(this.workoutTypes, type),
    );

    return entries
      .map(([type, value]) => {
        const buckets = Object.values(value.buckets).filter(
          (e) => !this.filterNoDuration || e.duration > 0,
        );
        if (buckets.length === 0) return null;

        const isNautical = this.type.includes("Up")
          ? false
          : buckets[0].isNautical;

        return {
          name: type,
          isNautical: isNautical,
          data: buckets
            .map((e) => {
              const val = e[this.type];
              let numericValue = val;
              if (typeof val === "string") {
                numericValue = parseFloat(val.split(" ")[0]);
              }

              return {
                x: e.bucket,
                y: numericValue,
                unit: this.getValueUnit(e),
              };
            })
            .sort((a, b) => a.x.localeCompare(b.x)),
        };
      })
      .filter((e) => e !== null);
  }

  getValueUnit(bucket) {
    if (this.type.includes("Distance")) {
      return bucket.distanceUnit;
    }

    if (this.type.includes("Up")) {
      return this.preferredUnits.elevation;
    }

    return bucket.speedUnit;
  }
}

customElements.define("wt-stat", WtStatistic);
let statisticsScrollY = 0;

document.addEventListener("htmx:beforeSwap", (event) => {
  if (event.detail.target?.id === "statistics-content") {
    statisticsScrollY = window.scrollY;
  }
});

document.addEventListener("htmx:afterSwap", (event) => {
  if (event.detail.target?.id === "statistics-content") {
    requestAnimationFrame(() => window.scrollTo(0, statisticsScrollY));
  }
});

class RouteSegmentTrendStatistic extends HTMLElement {
  connectedCallback() {
    this.data = JSON.parse(this.getAttribute("trend-data") || `[]`);
    this.since = this.getAttribute("since") || "1 year";
    this.workoutTypes =
      JSON.parse(this.getAttribute("workout-types") || `[]`) || [];
    this.trendBreakDetection =
      this.getAttribute("trend-break-detection") !== null;
    this.configUpdateRoute = this.getAttribute("config-update-route");
    this.speedUnit = this.getAttribute("speed-unit") || "";
    this.translations = JSON.parse(this.getAttribute("translations") || `{}`);

    this.bindTrendSelect();

    if (!this.data || this.data.length === 0) {
      return;
    }

    const el = document.createElement("div");
    this.appendChild(el);

    const series = this.getSeriesData();
    this.chart = new ApexCharts(el, {
      ...this.getChartOptions(series),
      series,
    });
    this.chart.render();
  }

  bindTrendSelect() {
    const selector = this.parentElement?.querySelector(
      'select[name="trend-break-detection"]',
    );

    if (!selector || selector.dataset.bound === "true") {
      return;
    }

    selector.dataset.bound = "true";
    selector.addEventListener("change", () => {
      const enabled = selector.value === "break";
      const container = selector.closest(".inner-form");
      const charts = container
        ? container.querySelectorAll("route-segment-trend-stat")
        : [];

      charts.forEach((chart, index) => {
        chart.updateTrendBreakDetection(enabled, index === 0);
      });
    });
  }

  async updateTrendBreakDetection(enabled, save = true) {
    this.trendBreakDetection = enabled;

    if (this.chart) {
      const series = this.getSeriesData();
      this.chart.updateOptions(
        { colors: this.seriesColors(series) },
        false,
        false,
      );
      this.chart.updateSeries(series);
    }

    if (!save || !this.configUpdateRoute) {
      return;
    }

    const body = new URLSearchParams({
      route_segment_trend_break_detection: String(enabled),
    });

    await saveConfig(
      this.configUpdateRoute,
      body,
      "Failed to save route segment trend break detection preference",
    );
  }

  getChartOptions(series = []) {
    const theme = chartTheme().dark ? "dark" : "light";

    return {
      theme: { mode: theme },
      chart: {
        width: "99%",
        animations: { enabled: false },
        toolbar: { show: false },
        type: "line",
        height: 350,
        zoom: {
          enabled: true,
          type: "x",
          autoScaleYaxis: true,
        },
      },
      dataLabels: { enabled: false },
      colors: this.seriesColors(series),
      legend: {
        position: "top",
        onItemClick: { toggleDataSeries: false },
        onItemHover: { highlightDataSeries: false },
      },
      markers: { size: 4, strokeWidth: 0, hover: { sizeOffset: 1 } },
      stroke: { curve: "straight", width: 2 },
      tooltip: {
        custom: ({ seriesIndex, dataPointIndex, w }) => {
          const series = w.config.series[seriesIndex];
          const point = series.data[dataPointIndex];

          if (!point) {
            return "";
          }

          let segment = "";
          if (point.segmentName) {
            const segmentLabel = this.translations.segment || "Segment";
            const segmentName = escapeHtml(point.segmentName);
            segment = `<div>${segmentLabel}: ${segmentName}</div>`;
          }

          const dateLabel = this.translations.date || "Date";
          const date = new Date(point.x).toLocaleDateString();
          const seriesName = escapeHtml(series.name);
          const speed = Number(point.y).toFixed(1);

          return `<div style="padding:8px;font-size:12px;line-height:1.5">
            <div style="font-weight:600">${seriesName}</div>
            ${segment}
            <div>${dateLabel}: ${date}</div>
            <div>${speed} ${this.speedUnit}</div>
          </div>`;
        },
      },
      xaxis: this.getXAxisOptions(),
      yaxis: {
        labels: {
          formatter: (val) => `${Number(val).toFixed(1)} ${this.speedUnit}`,
        },
      },
    };
  }

  seriesColors(series) {
    return series.map((serie) => serie.color);
  }

  getXAxisOptions() {
    const cutoff = trendCutoffFromSince(this.since);

    return {
      type: "datetime",
      min: cutoff ?? undefined,
      max: cutoff === null ? undefined : Date.now(),
    };
  }

  getSeriesData() {
    const entries = Object.entries(this.pointsByType()).filter(([type]) =>
      matchesWorkoutTypes(this.workoutTypes, type),
    );

    return entries.flatMap(([type, points]) => {
      const sortedPoints = points.sort((a, b) => a.x - b.x);
      const cutoff = trendCutoffFromSince(this.since);
      const visiblePoints = sortedPoints.filter(
        (point) => cutoff === null || point.x >= cutoff,
      );
      const segments = trendSegments(visiblePoints, this.trendBreakDetection);
      const typeLabel = Object.prototype.hasOwnProperty.call(
        this.translations,
        type,
      )
        ? this.translations[type]
        : type;
      const color = colorForType(type);

      const series = [
        {
          name: typeLabel,
          type: "scatter",
          color,
          data: visiblePoints,
        },
      ];

      segments.forEach((trendData) => {
        if (trendData.length <= 1) {
          return;
        }

        series.push({
          name: `${typeLabel} (${this.translations.trend || "trend"})`,
          type: "line",
          color,
          data: trendData,
        });
      });

      return series;
    });
  }

  pointsByType() {
    return this.data.reduce((result, item) => {
      const date = new Date(item.date).valueOf();
      const speed = parseFloat(item.speed);

      if (Number.isNaN(date) || Number.isNaN(speed)) {
        return result;
      }

      const type = item.type || "unknown";
      result[type] ||= [];
      result[type].push({
        x: date,
        y: speed,
        segmentID: item.segmentID,
        segmentName: item.segmentName,
      });

      return result;
    }, Object.create(null));
  }
}

customElements.define("route-segment-trend-stat", RouteSegmentTrendStatistic);

class WtDistancePaceStat extends HTMLElement {
  connectedCallback() {
    this.points = JSON.parse(this.getAttribute("points") || `[]`);
    this.preferredUnits = JSON.parse(
      this.getAttribute("preferred-units") || `{}`,
    );
    this.translations = JSON.parse(this.getAttribute("translations") || `{}`);

    if (!this.points || this.points.length === 0) {
      return;
    }

    const series = this.getSeriesData();

    if (series.length === 0) {
      return;
    }

    const el = document.createElement("div");
    this.appendChild(el);

    new ApexCharts(el, {
      ...this.getChartOptions(series),
      series,
    }).render();
  }

  distanceUnit() {
    return this.preferredUnits.distance || "km";
  }

  tempoUnit() {
    return this.preferredUnits.tempo || `min/${this.distanceUnit()}`;
  }

  metersPerUnit() {
    return this.distanceUnit() === "mi" ? 1609.344 : 1000;
  }

  formatPace(seconds) {
    if (!Number.isFinite(seconds) || seconds <= 0) {
      return "";
    }

    const total = Math.round(seconds);
    const minutes = Math.floor(total / 60);
    const rest = total % 60;

    return `${minutes}:${String(rest).padStart(2, "0")}`;
  }

  getSeriesData() {
    const factor = this.metersPerUnit();
    const series = new Map();

    this.points.forEach((point) => {
      const speed = Number(point.speed);
      const distance = Number(point.distance);

      if (!Number.isFinite(speed) || speed <= 0 || !Number.isFinite(distance)) {
        return;
      }

      const type = point.type || "unknown";
      const name = point.localType || type;

      if (!series.has(type)) {
        series.set(type, {
          name,
          color: colorForType(type),
          data: [],
        });
      }

      const localDistance = distance / factor;

      series.get(type).data.push({
        x: localDistance,
        y: factor / speed,
        date: point.date,
        distance: localDistance,
      });
    });

    return [...series.values()];
  }

  getChartOptions(series) {
    const theme = chartTheme().dark ? "dark" : "light";
    const distanceLabel = this.translations.distance || "Distance";
    const paceLabel = this.translations.pace || "Pace";

    return {
      theme: { mode: theme },
      chart: {
        type: "scatter",
        width: "99%",
        height: 350,
        animations: { enabled: false },
        toolbar: { show: false },
      },
      colors: series.map((s) => s.color),
      dataLabels: { enabled: false },
      legend: {
        position: "top",
        onItemClick: { toggleDataSeries: false },
        onItemHover: { highlightDataSeries: false },
      },
      markers: { size: 4, strokeWidth: 0, hover: { sizeOffset: 1 } },
      stroke: { width: 0 },
      xaxis: {
        type: "numeric",
        title: {
          text: `${distanceLabel} (${this.distanceUnit()})`,
        },
        labels: { formatter: (val) => Number(val).toFixed(1) },
      },
      yaxis: {
        reversed: true,
        title: {
          text: `${paceLabel} (${this.tempoUnit()})`,
        },
        labels: { formatter: (val) => this.formatPace(val) },
      },
      tooltip: {
        custom: ({ seriesIndex, dataPointIndex, w }) => {
          const point = w.config.series[seriesIndex].data[dataPointIndex];
          const name = escapeHtml(w.config.series[seriesIndex].name);
          const date = new Date(point.date).toLocaleDateString();
          const dateLabel = this.translations.date || "Date";
          const distanceLabel = this.translations.distance || "Distance";
          const distance = point.distance.toFixed(1);
          const distanceUnit = this.distanceUnit();
          const paceLabel = this.translations.pace || "Pace";
          const pace = this.formatPace(point.y);
          const tempoUnit = this.tempoUnit();

          return `<div style="padding:8px;font-size:12px;line-height:1.5">
            <div style="font-weight:600">${name}</div>
            <div>${dateLabel}: ${date}</div>
            <div>${distanceLabel}: ${distance} ${distanceUnit}</div>
            <div>${paceLabel}: ${pace} ${tempoUnit}</div>
          </div>`;
        },
      },
    };
  }
}

customElements.define("wt-distance-pace-stat", WtDistancePaceStat);
