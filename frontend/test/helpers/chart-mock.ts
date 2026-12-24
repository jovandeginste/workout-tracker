import { vi } from "vitest";

export class MockChart {
  static instances: MockChart[] = [];
  static register = vi.fn();

  canvas: unknown;
  data: {
    labels?: unknown[];
    datasets: Array<Record<string, unknown>>;
  };
  options: Record<string, any>;
  width = 600;

  update = vi.fn();
  destroy = vi.fn();
  resetZoom = vi.fn();
  zoomScale = vi.fn();
  setDatasetVisibility = vi.fn();
  isDatasetVisible = vi.fn(
    (index: number) => !this.data.datasets[index]?.hidden,
  );
  getDatasetMeta = vi.fn((index: number) => ({
    hidden: this.data.datasets[index]?.hidden ?? null,
    yAxisID: this.data.datasets[index]?.yAxisID,
  }));

  constructor(
    canvas: unknown,
    config: { data: MockChart["data"]; options: Record<string, any> },
  ) {
    this.canvas = canvas;
    this.data = config.data;
    this.options = config.options;
    MockChart.instances.push(this);
  }

  static reset() {
    MockChart.instances.length = 0;
    MockChart.register.mockClear();
  }
}

export const chartJsMock = {
  CategoryScale: {},
  Chart: MockChart,
  Colors: {},
  Decimation: {},
  Filler: {},
  Legend: {},
  LinearScale: {},
  LineController: {},
  LineElement: {},
  PointElement: {},
  ScatterController: {},
  TimeScale: {},
  Tooltip: {},
};
