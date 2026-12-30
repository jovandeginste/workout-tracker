// @vitest-environment jsdom
import { beforeEach, expect, test, vi } from "vitest";

const calendarMock = vi.hoisted(() => {
  const instances: Array<{ element: HTMLElement; options: any; render: any }> =
    [];
  class MockCalendar {
    element: HTMLElement;
    options: any;
    render = vi.fn();

    constructor(element: HTMLElement, options: any) {
      this.element = element;
      this.options = options;
      instances.push(this);
    }
  }
  return { instances, MockCalendar, theme: { plugin: true } };
});

vi.mock("fullcalendar/all", () => ({ Calendar: calendarMock.MockCalendar }));
vi.mock("fullcalendar/themes/classic", () => ({
  default: calendarMock.theme,
}));

import "../src/views/user/profile_calendar.ts";

beforeEach(() => {
  calendarMock.instances.length = 0;
  document.body.innerHTML = "";
});

test("profile-calendar configures FullCalendar and renders events", () => {
  const element = document.createElement("profile-calendar") as HTMLElement & {
    apiWorkoutsCalendarRoute: string | null;
  };
  element.apiWorkoutsCalendarRoute = "/api/v1/calendar?user=1";
  element.setAttribute("timezone", "Europe/Brussels");
  document.body.appendChild(element);

  expect(calendarMock.instances).toHaveLength(1);
  const calendar = calendarMock.instances[0];
  expect(calendar.render).toHaveBeenCalledTimes(1);
  expect(calendar.options).toMatchObject({
    aspectRatio: 2,
    firstDay: 1,
    initialView: "dayGridMonth",
    plugins: [calendarMock.theme],
    timeZone: "Europe/Brussels",
  });
  expect(calendar.options.headerToolbar).toEqual({
    end: "today prev,next",
    start: "title",
  });
  expect(calendar.options.events.url).toBe("/api/v1/calendar?user=1");
  expect(calendar.options.events.success({ results: [{ id: 1 }] })).toEqual([
    { id: 1 },
  ]);

  const eventContent = calendar.options.eventContent;
  expect(typeof eventContent).toBe("function");
  const content = eventContent({
    event: { title: "<span>Workout</span>" },
  });
  expect(content.domNodes).toHaveLength(1);
  expect(content.domNodes[0].textContent?.replace(/\s+/g, " ").trim()).toBe(
    "Workout",
  );
  expect(content.domNodes[0].querySelector("span")?.textContent).toBe(
    "Workout",
  );
  expect(content.domNodes[0].classList.contains("px-2")).toBe(true);
  expect(content.domNodes[0].classList.contains("overflow-hidden")).toBe(true);

  const log = vi.spyOn(console, "log").mockImplementation(() => {});
  calendar.options.events.failure();
  expect(log).toHaveBeenCalledWith("there was an error while fetching events!");
});
