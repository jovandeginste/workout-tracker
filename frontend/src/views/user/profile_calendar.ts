import { Calendar } from "fullcalendar/all";
import themePlugin from "fullcalendar/themes/classic";

import "fullcalendar/skeleton.css";
import "fullcalendar/themes/classic/theme.css";
import "fullcalendar/themes/classic/palette.css";

import { el } from "../../dom";

class ProfileCalendar extends HTMLElement {
  constructor() {
    super();

    this.apiWorkoutsCalendarRoute = this.getAttribute(
      "api-workouts-calendar-route",
    );
  }

  connectedCallback() {
    var calendar = new Calendar(this, {
      plugins: [themePlugin],
      timeZone: this.getAttribute("timezone"),
      initialView: "dayGridMonth",
      locale: Intl.DateTimeFormat().resolvedOptions().locale,
      firstDay: 1,
      aspectRatio: 2,
      headerToolbar: {
        start: "title",
        end: "today prev,next",
      },
      eventContent: function (arg) {
        const eventSpan = el("div", { class: "px-2 overflow-hidden" });
        const template = el("template");
        template.innerHTML = arg.event.title;
        eventSpan.append(...Array.from(template.content.childNodes));

        return { domNodes: [eventSpan] };
      },
      events: {
        url: this.apiWorkoutsCalendarRoute,
        display: "display",
        failure: function () {
          console.log("there was an error while fetching events!");
        },
        success: function (response) {
          return response.results;
        },
      },
    });
    calendar.render();
  }
}

customElements.define("profile-calendar", ProfileCalendar);
