# Screenshots

A tour of the interface.

## Login page

![](screenshots/login.png)

Login / registration form

- new users have to be activated by an admin
- registration can be disabled

## Dashboard

![](screenshots/dashboard.png)

Dashboard view with:

- personal totals
- running records
- a calendar view
- recent activities (by you and other users)

## Overview of workouts

![](screenshots/workout_overview.png)

Overview of all your activities, with summaries.

## Details of a single workout

![](screenshots/single_workout-dark.png)

Details of a workout, with:

- a zoomable, draggable map of the GPX track with more details per point
- many summarized statistics
- a breakdown per kilometer or per mile
- track color based on elevation of the segment
- graph of average speed and elevation per minute
- optional graph of heart rate, cadans

## Tooltips for even more information

![](screenshots/track.gif)

- green and red circle are start and end points of the track
- every point on the track has a tooltip with a summary at that moment
- hover over the breakdown per kilometer to highlight the point

## Upload your files

![](screenshots/upload_workouts.png)

- Upload one or multiple GPX files.
- Pick the type (running, cycling, ...) or let the application guess based on
  average speed.
- The files are parsed when uploaded: statistics and other information are
  calculated and stored in the database (serialized).
- Or add a workout manually.

![](screenshots/upload_workouts_manual.png)

## Statistics to follow your progress

![](screenshots/statistics.png)

- Graphs showing monthly aggregated statistics.
- Pick different time range or bucket size.

## Heatmap: where have you been?

![](screenshots/heatmap.png)

- Pan and zoom through over the map

## Daily measurements

![](screenshots/daily_overview.png)

- Keep track of your daily stats, like weight, waist and steps.
- The weight chart shows the readings and a smoothed trend, so a single salty
  meal does not look like a diet.
- See the change over the last week, over the selected period and per week.
- Waist size with the waist-to-height ratio, which says more than weight alone.
- Compare the weight change with other users who chose to share their
  measurements (off by default, see your profile).
- Used to calculate estimated calories burned during a workout.

## Basic multi-language support

![](screenshots/login-nl.png)

![](screenshots/profile.gif)

- Support for multiple languages (English, Dutch, German, Spanish, French,
  Italian, and many more)
- Switch between (supported) languages
  - Please help translate via
    [Weblate](https://hosted.weblate.org/projects/workout-tracker/web-interface/)
- Use the language configured in the browser (default)
- Re-calculate all previously uploaded workouts (useful while developing)

## Responsive design

![](screenshots/responsive.png)

- Usable on small and medium screens

## Light and dark mode

![](screenshots/single_workout-theme.jpg)

![](screenshots/heatmap-theme.jpg)

![](screenshots/statistics-theme.jpg)

- Browser decides whether to use light or dark mode, based on your preferences

[Back to the README](../README.md)
