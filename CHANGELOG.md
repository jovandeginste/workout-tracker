## What's Changed

- fix(logging): keep API keys out of logs, by @jovandeginste, in
  [#975](https://github.com/jovandeginste/workout-tracker/pull/975)
- refactor: remove unused functions, by @jovandeginste, in
  [#973](https://github.com/jovandeginste/workout-tracker/pull/973)
- refactor(track): remove templatehelpers dependency, by @jovandeginste, in
  [#972](https://github.com/jovandeginste/workout-tracker/pull/972)
  - refactor(track): remove `templatehelpers` dependency, by @jovandeginste
- fix(filters): drop stale usernames when restoring filters, by @jovandeginste,
  in [#971](https://github.com/jovandeginste/workout-tracker/pull/971)
- docs: split the README into focused pages, by @jovandeginste, in
  [#967](https://github.com/jovandeginste/workout-tracker/pull/967)
  - chore(screenshots): use the full history for statistics, by @jovandeginste
  - chore(screenshots): add dark/light variants for heatmap and statistics, by
    @jovandeginste
  - chore(screenshots): regenerate with the test data, by @jovandeginste
  - docs(screenshots): move the images into their own folder, by @jovandeginste
  - docs: split the README into focused pages, by @jovandeginste
- fix(frontend): render anchor buttons inline-block, by @jovandeginste, in
  [#969](https://github.com/jovandeginste/workout-tracker/pull/969)
- fix(build): copy the swagger package into the Docker images, by
  @jovandeginste, in
  [#968](https://github.com/jovandeginste/workout-tracker/pull/968)
- feat(api): serve the Swagger UI from the app, by @jovandeginste, in
  [#966](https://github.com/jovandeginste/workout-tracker/pull/966)
  - feat(config): make the Swagger UI opt-in, by @jovandeginste
  - fix(ci): format README and ignore generated swagger, by @jovandeginste
  - ci(swagger): verify the generated spec is up to date, by @jovandeginste
  - feat(api): serve the Swagger UI from the app, by @jovandeginste
- feat(auth): add OpenID Connect and trusted-proxy login, by @jovandeginste, in
  [#959](https://github.com/jovandeginste/workout-tracker/pull/959)
- feat(auth): add LDAP authentication, by @jovandeginste, in
  [#933](https://github.com/jovandeginste/workout-tracker/pull/933)

## What's Changed in v2.12.2

- feat(admin): warn when a local user cannot sign in, by @jovandeginste
- feat(auth): allow turning off local password sign-in, by @jovandeginste
- docs(readme): document the OpenID Connect pitfalls, by @jovandeginste
- feat(auth): make the OpenID Connect button configurable, by @jovandeginste
- feat(auth): redirect to the OIDC provider automatically, by @jovandeginste
- feat(auth): add PKCE and simplify OIDC discovery, by @jovandeginste
- feat(auth): add OpenID Connect and trusted-proxy login, by @jovandeginste
- docs(readme): fix prettier formatting for LDAP section, by @jovandeginste
- feat(auth): add LDAP authentication, by @jovandeginste
- ci: run tests and lint on every pull request, build preview images, by
  @jovandeginste, in
  [#965](https://github.com/jovandeginste/workout-tracker/pull/965)
  - ci(docker): build preview images from preview branches, by @jovandeginste
  - ci: run tests and lint on every pull request, by @jovandeginste
- fix(database): enable WAL and a busy timeout for SQLite, by @jovandeginste, in
  [#964](https://github.com/jovandeginste/workout-tracker/pull/964)
- fix(database): deduplicate map data details in a single pass, by
  @jovandeginste, in
  [#963](https://github.com/jovandeginste/workout-tracker/pull/963)
- fix(calendar): stop loading track points for calendar events, by
  @jovandeginste, in
  [#962](https://github.com/jovandeginste/workout-tracker/pull/962)
- fix(workouts): stop loading track points for workout lists, by @jovandeginste,
  in [#961](https://github.com/jovandeginste/workout-tracker/pull/961)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#956](https://github.com/jovandeginste/workout-tracker/pull/956)
  - Translated using Weblate (Russian)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.12.1...v2.12.2

## What's Changed in v2.12.1

- fix(security): stop profile and equipment writes from binding the row id, by
  @jovandeginste, in
  [#958](https://github.com/jovandeginste/workout-tracker/pull/958)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.12.0...v2.12.1

## What's Changed in v2.12.0

- refactor(track): split workout calculations from the database models, by
  @jovandeginste, in
  [#955](https://github.com/jovandeginste/workout-tracker/pull/955)
- feat(workouts): handle pauses in tracks, by @jovandeginste, in
  [#954](https://github.com/jovandeginste/workout-tracker/pull/954)
- fix(workouts): split records and statistics by custom subtype, by
  @jovandeginste, in
  [#951](https://github.com/jovandeginste/workout-tracker/pull/951)
  - style(icons): use an ellipsis icon for the other workout type, by
    @jovandeginste
  - fix(workouts): keep subtype on partial updates, by @jovandeginste
  - fix(route-segments): keep custom subtype in suggestions, by @jovandeginste
  - fix(statistics): escape chart labels and group by type key, by
    @jovandeginste
  - fix(workouts): split records and statistics by custom subtype, by
    @jovandeginste
- fix(statistics): group weekly statistics by the Monday of the week, by
  @jovandeginste, in
  [#953](https://github.com/jovandeginste/workout-tracker/pull/953)
  - fix(statistics): group weekly statistics by the Monday of the week, by
    @jayhemnani9910
- feat(assets): use a single SVG for all logos, by @jovandeginste, in
  [#952](https://github.com/jovandeginste/workout-tracker/pull/952)
- fix(converters): ignore session totals for multisport FIT files, by
  @jovandeginste, in
  [#950](https://github.com/jovandeginste/workout-tracker/pull/950)
  - fix(converters): ignore session totals for multisport FIT files, by
    @jayhemnani9910
- build(deps-dev): Bump cross-spawn from 6.0.6 to 6.0.10 in /frontend in the
  npm_and_yarn group across 1 directory, by @jovandeginste, in
  [#949](https://github.com/jovandeginste/workout-tracker/pull/949)
  - build(deps-dev): Bump cross-spawn, by @dependabot[bot]
- build(deps): Bump github.com/golang-jwt/jwt/v5 from 5.3.1 to 5.4.0 in the all
  group, by @jovandeginste, in
  [#948](https://github.com/jovandeginste/workout-tracker/pull/948)
  - build(deps): Bump github.com/golang-jwt/jwt/v5, by @dependabot[bot]
- build(deps): Bump node from 24-alpine to 26-alpine in /docker, by
  @jovandeginste, in
  [#947](https://github.com/jovandeginste/workout-tracker/pull/947)
  - build(deps): Bump node from 24-alpine to 26-alpine in /docker, by
    @dependabot[bot]
- fix(build): repair the build with Go 1.27 and pin tools in a tools module, by
  @jovandeginste, in
  [#946](https://github.com/jovandeginste/workout-tracker/pull/946)
  - build(ci): use the pinned tools in devshell, lint and dependabot, by
    @jovandeginste
  - build(tools): pin Go tools in a separate tools module, by @jovandeginste
  - ci(deps): point dependabot docker updates at docker/, by @jovandeginste
  - fix(build): use Go 1.27 in Docker images and devshell, by @jovandeginste
- fix(import): ignore TCX points without altitude in elevation stats, by
  @jovandeginste, in
  [#945](https://github.com/jovandeginste/workout-tracker/pull/945)
  - fix(import): ignore TCX points without altitude in elevation stats, by
    @jayhemnani9910
- build(deps): Bump github.com/gohugoio/hugo from 0.163.3 to 0.170.0, by
  @jovandeginste, in
  [#944](https://github.com/jovandeginste/workout-tracker/pull/944)
  - build(deps): Bump github.com/gohugoio/hugo from 0.163.3 to 0.170.0, by
    @dependabot[bot]
- Update GitHub Sponsors username in FUNDING.yml, by @jovandeginste, in
  [#942](https://github.com/jovandeginste/workout-tracker/pull/942)
- feat(route-segments): suggest shared segments from workouts, by
  @jovandeginste, in
  [#940](https://github.com/jovandeginste/workout-tracker/pull/940)
  - fix(route-segments): restore the center and address of segments, by
    @jovandeginste
  - feat(route-segments): suggest shared segments from workouts, by
    @jovandeginste
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#941](https://github.com/jovandeginste/workout-tracker/pull/941)
  - Translated using Weblate (Swedish)
- Add multi-select user filters across workouts, statistics and heatmap, by
  @jovandeginste, in
  [#939](https://github.com/jovandeginste/workout-tracker/pull/939)
  - style(ui): align filter fold bottom spacing, by @jovandeginste
  - feat(ui): remember workout filters across pages, by @jovandeginste
  - feat(ui): fold workout filters and align content containers, by
    @jovandeginste
  - feat(heatmap): add user and time filters, by @jovandeginste
  - feat(statistics): show personal trend per selected user, by @jovandeginste
  - feat(ui): add multi-select user filters with username tooltips, by
    @jovandeginste
- docs(readme): render the AI usage note as an alert, by @jovandeginste, in
  [#938](https://github.com/jovandeginste/workout-tracker/pull/938)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#934](https://github.com/jovandeginste/workout-tracker/pull/934)
  - Translated using Weblate (German)
- feat(dev): add API-driven testdata reset script, by @jovandeginste, in
  [#937](https://github.com/jovandeginste/workout-tracker/pull/937)
- feat(workouts): split details into general and extra tabs, by @jovandeginste,
  in [#936](https://github.com/jovandeginste/workout-tracker/pull/936)
- fix(workouts): ignore zero values for unrecorded metrics, by @jovandeginste,
  in [#935](https://github.com/jovandeginste/workout-tracker/pull/935)
- feat(workouts): detect and visualise lift segments, by @jovandeginste, in
  [#916](https://github.com/jovandeginste/workout-tracker/pull/916)
  - feat(workouts): move track coloring into the layer control, by
    @jovandeginste
  - feat(workouts): highlight segments on hover and click, by @jovandeginste
  - feat(workouts): annotate the map with start, finish, climbs and lifts, by
    @jovandeginste
  - feat(workouts): tune lift detection on the donated ski workout, by
    @jovandeginste
  - feat(workouts): detect and visualise lift segments, by @jovandeginste
- fix(map): keep sub-second intervals between track points, by @jovandeginste,
  in [#932](https://github.com/jovandeginste/workout-tracker/pull/932)
  - fix(map): keep sub-second intervals between track points, by @jayhemnani9910
- feat(workouts): prefer values recorded by the device, by @jovandeginste, in
  [#930](https://github.com/jovandeginste/workout-tracker/pull/930)
- fix(import): only parse supported files from zip archives, by @jovandeginste,
  in [#931](https://github.com/jovandeginste/workout-tracker/pull/931)
  - fix(import): skip folder entries in uploaded zip files, by @jayhemnani9910
- feat(statistics): add distance-versus-pace chart and pause selector, by
  @jovandeginste, in
  [#929](https://github.com/jovandeginste/workout-tracker/pull/929)
  - refactor(statistics): use a config struct for the statistics page, by
    @jovandeginste
  - feat(statistics): select whether pauses are included, by @jovandeginste
  - fix(filters): stop restoring stale type filter pills, by @jovandeginste
  - feat(statistics): use pills for the chart type, by @jovandeginste
  - feat(statistics): improve chart layout and legends, by @jovandeginste
  - fix(statistics): scope the personal trend to a route segment, by
    @jovandeginste
  - feat(statistics): add distance-versus-pace chart, by @jovandeginste
- feat(ui): show user names with the username as tooltip, by @jovandeginste, in
  [#928](https://github.com/jovandeginste/workout-tracker/pull/928)
  - refactor(ui): label user columns and rows as `User`, by @jovandeginste
  - feat(ui): show user names with the username as tooltip, by @jovandeginste
- fix(route-segments): restore trend chart and ellipsize long workout titles, by
  @jovandeginste, in
  [#927](https://github.com/jovandeginste/workout-tracker/pull/927)
  - fix(route-segments): restore trend chart and ellipsize long titles, by
    @jovandeginste
- feat(dashboard): sort and collapse record cards, by @jovandeginste, in
  [#926](https://github.com/jovandeginste/workout-tracker/pull/926)
- fix(import): do not filter file types on iOS, by @jovandeginste, in
  [#925](https://github.com/jovandeginste/workout-tracker/pull/925)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#924](https://github.com/jovandeginste/workout-tracker/pull/924)
  - Translated using Weblate (German)
- feat(workouts): add ignore elevation option, by @jovandeginste, in
  [#923](https://github.com/jovandeginste/workout-tracker/pull/923)
- fix(heatmap): keep popup in theme colors in dark mode, by @jovandeginste, in
  [#922](https://github.com/jovandeginste/workout-tracker/pull/922)
- fix(import): detect the type of each workout in a zip or backup, by
  @jovandeginste, in
  [#920](https://github.com/jovandeginste/workout-tracker/pull/920)
  - fix(import): detect the type of each workout in a zip or backup, by
    @jayhemnani9910
- feat(workouts): filter by equipment, by @jovandeginste, in
  [#919](https://github.com/jovandeginste/workout-tracker/pull/919)
  - fix(statistics): remove nested content wrapper, by @jovandeginste
  - feat(workouts): filter by equipment, by @jovandeginste
- test(database): add golden tests for donated workout files, by @jovandeginste,
  in [#918](https://github.com/jovandeginste/workout-tracker/pull/918)
  - test: run the Go test suite in UTC, by @jovandeginste
  - test(database): add golden tests for donated workout files, by
    @jovandeginste
- feat(heatmap): filter by workout type, by @jovandeginste, in
  [#917](https://github.com/jovandeginste/workout-tracker/pull/917)
- fix(workouts): keep the suggestion request out of the URL, by @jovandeginste,
  in [#915](https://github.com/jovandeginste/workout-tracker/pull/915)
- feat(workouts): reuse the statistics type filter, by @jovandeginste, in
  [#914](https://github.com/jovandeginste/workout-tracker/pull/914)
- fix: restore heatmap API and translations, by @jovandeginste, in
  [#913](https://github.com/jovandeginste/workout-tracker/pull/913)
  - fix(api): skip key auth for cookie-authenticated requests, by @jovandeginste
  - fix(heatmap): capture translations for the Leaflet control, by
    @jovandeginste
- refactor: reduce duplication and simplify the codebase, by @jovandeginste, in
  [#912](https://github.com/jovandeginste/workout-tracker/pull/912)
  - fix(workouts): limit and auto-skip x-axis labels, by @jovandeginste
  - fix(views): show only the refresh icon in workout lists, by @jovandeginste
  - style: format templates for CI, by @jovandeginste
  - refactor(app): share the route registration helper, by @jovandeginste
  - refactor(app): finish the worker and plumbing cleanup, by @jovandeginste
  - refactor(database): simplify NaN and bucket handling, by @jovandeginste
  - refactor(api): use the result helper everywhere, by @jovandeginste
  - refactor(api): add a result render helper, by @jovandeginste
  - refactor: finish the duplicated-logic cleanup, by @jovandeginste
  - refactor: collapse remaining duplicated logic, by @jovandeginste
  - refactor(views): share detail rows and form markup, by @jovandeginste
  - refactor(views): share the remaining repeated markup, by @jovandeginste
  - refactor(app): centralise request context and current user, by
    @jovandeginste
  - refactor(views): drop unused icon keys, by @jovandeginste
  - test: move GPX fixtures to testdata, by @jovandeginste
  - fix(frontend): import the statistics chart helpers, by @jovandeginste
  - fix(frontend): import the shared chart helpers, by @jovandeginste
  - refactor(frontend): share zoom options and trim translations, by
    @jovandeginste
  - refactor(frontend): share chart, trend and map helpers, by @jovandeginste
  - feat(statistics): improve workout filters and trend chart, by @jovandeginste
  - refactor: share the preferred-units selects, by @jovandeginste
  - test: merge duplicated app test helpers, by @jovandeginste
  - refactor: trim views, dependencies and build scripts, by @jovandeginste
  - refactor: share workers, views and workout configuration, by @jovandeginste
  - refactor: collapse duplicated handler and workout helpers, by @jovandeginste
  - fix: correct small bugs found while simplifying, by @jovandeginste
  - refactor: remove dead code and trivial wrappers, by @jovandeginste

## New Contributors

- @jayhemnani9910 made their first contribution

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.11.0...v2.12.0

## What's Changed in v2.11.0

- Update changelog, by @jovandeginste, in
  [#911](https://github.com/jovandeginste/workout-tracker/pull/911)
- ci(docker): build each platform on a native runner, by @jovandeginste, in
  [#910](https://github.com/jovandeginste/workout-tracker/pull/910)
- fix(admin): apply config overrides per setting, by @jovandeginste, in
  [#909](https://github.com/jovandeginste/workout-tracker/pull/909)
- refactor(i18n): normalize translation keys and categories, by @jovandeginste,
  in [#907](https://github.com/jovandeginste/workout-tracker/pull/907)
  - refactor(i18n): shorten overly long translation keys, by @jovandeginste
  - refactor(i18n): group translations into domain categories, by @jovandeginste
  - refactor(i18n): use slug keys and sort translations, by @jovandeginste
- feat(auth): add configurable login screen text, by @jovandeginste, in
  [#908](https://github.com/jovandeginste/workout-tracker/pull/908)
  - style(docs): format README with prettier, by @jovandeginste
  - feat(auth): add configurable login screen text, by @jovandeginste
- chore(frontend): upgrade htmx, fullcalendar and apexcharts to their latest
  majors, by @jovandeginste, in
  [#906](https://github.com/jovandeginste/workout-tracker/pull/906)
  - chore(frontend): upgrade apexcharts to 8, by @jovandeginste
  - chore(frontend): upgrade fullcalendar to 7, by @jovandeginste
  - chore(frontend): upgrade htmx to 2.0, by @jovandeginste
  - chore(frontend): upgrade chartjs-plugin-zoom, js-yaml, simpleheat and
    esbuild, by @jovandeginste
- build(deps): Update Go and frontend dependencies, by @jovandeginste, in
  [#905](https://github.com/jovandeginste/workout-tracker/pull/905)
  - build(devcontainer): pin feature install scripts to release tags, by
    @jovandeginste
  - build(deps): migrate `tzf` to v2, by @jovandeginste
  - build(deps): Update Go and frontend dependencies, by @jovandeginste
- feat(workout): add moving time to the elevation profile, by @jovandeginste, in
  [#904](https://github.com/jovandeginste/workout-tracker/pull/904)
- docs: fix typos in documentation, by @jovandeginste, in
  [#903](https://github.com/jovandeginste/workout-tracker/pull/903)
  - docs: fix typos in documentation, by @hamidzr
- docs(readme): document the use of AI, by @jovandeginste, in
  [#902](https://github.com/jovandeginste/workout-tracker/pull/902)
- fix(user): guard user links and equipment actions, by @jovandeginste, in
  [#901](https://github.com/jovandeginste/workout-tracker/pull/901)
- feat(workout): add private workouts, by @jovandeginste, in
  [#900](https://github.com/jovandeginste/workout-tracker/pull/900)
  - fix(workout): close two leaks around private workouts, by @jovandeginste
  - feat(workout): add private workouts, by @jovandeginste
- feat(users): use usernames in lists and add username filter, by
  @jovandeginste, in
  [#899](https://github.com/jovandeginste/workout-tracker/pull/899)
- feat(api): add workout update and delete endpoints, by @jovandeginste, in
  [#898](https://github.com/jovandeginste/workout-tracker/pull/898)
  - fix(api): stop leaking user secrets in workout responses, by @jovandeginste
  - feat(api): add workout update and delete endpoints, by @jovandeginste
- feat(map): add fullscreen toggle for maps, by @jovandeginste, in
  [#897](https://github.com/jovandeginste/workout-tracker/pull/897)
- feat(profile): show totals for multiple sports on dashboard, by
  @jovandeginste, in
  [#896](https://github.com/jovandeginste/workout-tracker/pull/896)
  - fix(a11y): keep selectable pill toggles focusable, by @jovandeginste
  - feat(profile): show totals for multiple sports on dashboard, by
    @jovandeginste
- feat(statistics): add yearly buckets and elevation chart, by @jovandeginste,
  in [#895](https://github.com/jovandeginste/workout-tracker/pull/895)
- feat(statistics): add option for bar charts, by @jovandeginste, in
  [#894](https://github.com/jovandeginste/workout-tracker/pull/894)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#891](https://github.com/jovandeginste/workout-tracker/pull/891)
  - Translated using Weblate (Dutch)
  - Translated using Weblate (Italian)
  - Translated using Weblate (German)
  - Translated using Weblate (Swedish)
- chore(deps): bump the all group across 1 directory with 8 updates, by
  @jovandeginste, in
  [#893](https://github.com/jovandeginste/workout-tracker/pull/893)
  - chore(templ): regenerate templates with templ 0.3.1118, by @jovandeginste
- chore(deps): bump github.com/labstack/echo/v5 from 5.4.0 to 5.4.1, by
  @jovandeginste, in
  [#892](https://github.com/jovandeginste/workout-tracker/pull/892)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#888](https://github.com/jovandeginste/workout-tracker/pull/888)
  - Translated using Weblate (Dutch)
  - Translated using Weblate (Italian)
  - Translated using Weblate (German)
  - Translated using Weblate (Swedish)
- chore(deps): bump actions/setup-go from 7.0.0 to 7.1.0 in the all group, by
  @jovandeginste, in
  [#890](https://github.com/jovandeginste/workout-tracker/pull/890)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#882](https://github.com/jovandeginste/workout-tracker/pull/882)
  - Translated using Weblate (German)
- Fix Docker frontend build with Tailwind v4 CLI, by @jovandeginste, in
  [#884](https://github.com/jovandeginste/workout-tracker/pull/884)
  - fix(frontend): add Tailwind v4 CLI for Docker builds, by @Copilot
  - fix(frontend): migrate stylesheet to Tailwind v4 CLI, by @Copilot
  - fix(frontend): restore Tailwind v3 build compatibility, by @Copilot
  - fix(frontend): install Tailwind CLI dependency, by @Copilot
- fix(database): skip map data without a workout at startup, by @jovandeginste,
  in [#883](https://github.com/jovandeginste/workout-tracker/pull/883)
  - fix(database): skip map data without a workout at startup, by @SAY-5
- chore(deps): bump the npm_and_yarn group across 1 directory with 3 updates, by
  @jovandeginste, in
  [#881](https://github.com/jovandeginste/workout-tracker/pull/881)

## New Contributors

- @hamidzr made their first contribution
- @SAY-5 made their first contribution

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.10.1...v2.11.0

## What's Changed in v2.10.1

- Translations update from Hosted Weblate, by @jovandeginste, in
  [#880](https://github.com/jovandeginste/workout-tracker/pull/880)
  - Translated using Weblate (Russian)
- chore(deps-dev): bump brace-expansion from 1.1.18 to 1.1.21 in /frontend in
  the npm_and_yarn group across 1 directory, by @jovandeginste, in
  [#879](https://github.com/jovandeginste/workout-tracker/pull/879)
- chore(deps): bump the all group with 5 updates, by @jovandeginste, in
  [#875](https://github.com/jovandeginste/workout-tracker/pull/875)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.10.0...v2.10.1

## What's Changed in v2.10.0

- Translations update from Hosted Weblate, by @jovandeginste, in
  [#873](https://github.com/jovandeginste/workout-tracker/pull/873)
  - Translated using Weblate (Russian), by @sikmir
- heatmap and startup run out of memory on large histories, by @jovandeginste,
  in [#876](https://github.com/jovandeginste/workout-tracker/pull/876)
  - fix(database): move cache entries to the front on a hit, by @bartvanherck
  - fix(app): run the heatmap backfill one workout at a time, by @bartvanherck
  - fix(database): avoid loading all track points at startup, by @bartvanherck
  - fix(database): precompute heatmap points per workout, by @bartvanherck
  - fix(app): drop unneeded details preload from apiCenters, by @bartvanherck
  - fix(database): bound the in-memory query cache size, by @bartvanherck
- fix: close the database connection on graceful shutdown, by @jovandeginste, in
  [#877](https://github.com/jovandeginste/workout-tracker/pull/877)
  - refactor(app): close the database with defer, by @bartvanherck
  - fix(app): close the database connection on graceful shutdown, by
    @bartvanherck
- chore(deps): bump actions/setup-node from 4 to 7 in the all group, by
  @jovandeginste, in
  [#871](https://github.com/jovandeginste/workout-tracker/pull/871)
- Added max tempo to workout details, by @jovandeginste, in
  [#872](https://github.com/jovandeginste/workout-tracker/pull/872)
  - Re-generate templates, by @jovandeginste
  - Updated wording
  - Added max tempo to workout details
- build(deps): bump gpxgo dependency, by @jovandeginste, in
  [#870](https://github.com/jovandeginste/workout-tracker/pull/870)
  - fix(devcontainer): pin PowerShell feature installer script, by @Copilot
  - build(deps): bump gpxgo dependency, by @jovandeginste
- feat: trend and trend break charts, by @jovandeginste, in
  [#853](https://github.com/jovandeginste/workout-tracker/pull/853)
  - chore: fix template formatting, by @pixelspark
  - chore: fix prettier issue, by @pixelspark
  - fix(profile): hide route segment configuration save errors, by @pixelspark
  - fix(profile): return bad request for malformed route segment forms, by
    @pixelspark
  - fix(statistics): filter route segment trends by workout type, by @pixelspark
  - refactor(route-segments): add user match helper, by @pixelspark
  - refactor(profile): skip unused config response refresh, by @pixelspark
  - refactor(profile): consolidate route segment config updates, by @pixelspark
  - refactor(profile): group route segment settings, by @pixelspark
  - feat: trend and trend break charts, by @pixelspark
- fix: serve dashboard at configured web root, by @jovandeginste, in
  [#868](https://github.com/jovandeginste/workout-tracker/pull/868)
  - fix: serve dashboard at configured web root, by @bensynapse
- chore(deps-dev): bump the npm_and_yarn group across 1 directory with 4
  updates, by @jovandeginste, in
  [#869](https://github.com/jovandeginste/workout-tracker/pull/869)
- chore(deps-dev): bump postcss-selector-parser from 6.1.2 to 6.1.4 in /frontend
  in the npm_and_yarn group across 1 directory, by @jovandeginste, in
  [#866](https://github.com/jovandeginste/workout-tracker/pull/866)
  - fix: align prettier check with make target, by @Copilot
  - fix: replace broken prettier workflow action, by @Copilot
- chore(deps): bump the all group with 5 updates, by @jovandeginste, in
  [#865](https://github.com/jovandeginste/workout-tracker/pull/865)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#861](https://github.com/jovandeginste/workout-tracker/pull/861)
  - Translated using Weblate (Swedish), by @bittin
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#858](https://github.com/jovandeginste/workout-tracker/pull/858)
  - Translated using Weblate (Portuguese), by @matheuseduardo
- chore(deps-dev): bump js-yaml from 4.3.0 to 4.3.1 in /frontend in the
  npm_and_yarn group across 1 directory, by @jovandeginste, in
  [#859](https://github.com/jovandeginste/workout-tracker/pull/859)
- chore(deps): bump github.com/go-git/go-git/v5 from 5.19.1 to 5.19.2, by
  @jovandeginste, in
  [#857](https://github.com/jovandeginste/workout-tracker/pull/857)
- chore(deps): bump the npm_and_yarn group across 1 directory with 3 updates, by
  @jovandeginste, in
  [#856](https://github.com/jovandeginste/workout-tracker/pull/856)
- chore(deps): bump the all group with 2 updates, by @jovandeginste, in
  [#849](https://github.com/jovandeginste/workout-tracker/pull/849)
- chore(deps-dev): bump shell-quote from 1.8.4 to 1.10.0 in /frontend in the
  npm_and_yarn group across 1 directory, by @jovandeginste, in
  [#850](https://github.com/jovandeginste/workout-tracker/pull/850)
- chore(deps): bump the all group with 6 updates, by @jovandeginste, in
  [#851](https://github.com/jovandeginste/workout-tracker/pull/851)
- feat: export all original workout files as a ZIP archive, by @jovandeginste,
  in [#855](https://github.com/jovandeginste/workout-tracker/pull/855)
- feat: Log client IP on error, by @jovandeginste, in
  [#854](https://github.com/jovandeginste/workout-tracker/pull/854)
- ui: show workouts as scatter dots in personal trend chart, by @jovandeginste,
  in [#852](https://github.com/jovandeginste/workout-tracker/pull/852)
  - ui: show workouts as scatter dots in personal trend chart, by @pixelspark

## New Contributors

- @bartvanherck made their first contribution
- @bensynapse made their first contribution
- @bittin made their first contribution

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.9.0...v2.10.0

## What's Changed in v2.9.0

- refactor!: upgrade HTTP server framework to Echo v5, by @jovandeginste, in
  [#848](https://github.com/jovandeginste/workout-tracker/pull/848)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.8.0...v2.9.0

## What's Changed in v2.8.0

- chore(deps): bump the all group across 1 directory with 6 updates, by
  @jovandeginste, in
  [#847](https://github.com/jovandeginste/workout-tracker/pull/847)
- chore!: Remove fitbit sync, by @jovandeginste, in
  [#846](https://github.com/jovandeginste/workout-tracker/pull/846)
- refactor(i18n): use typed language tags and country codes for flags, by
  @jovandeginste, in
  [#844](https://github.com/jovandeginste/workout-tracker/pull/844)
  - feat: Find language by family, by @jovandeginste
  - Clean up (unused) language codes, improve tests, by @jovandeginste
  - test(i18n): verify country flag mapping for all supported locales, by
    @jovandeginste
  - refactor(i18n): use typed language tags and country codes for flags, by
    @jovandeginste
- feat: split route segment stats trend graph by workout type, by
  @jovandeginste, in
  [#843](https://github.com/jovandeginste/workout-tracker/pull/843)
  - chore: keep prettier version in sync with github action, by @jovandeginste
  - feat: split route segment stats trend graph by workout type, by
    @jovandeginste
- feat(i18n): improve language flag representations in selector, by
  @jovandeginste, in
  [#842](https://github.com/jovandeginste/workout-tracker/pull/842)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#838](https://github.com/jovandeginste/workout-tracker/pull/838)
  - Translated using Weblate (Russian), by @sikmir
- chore(deps): bump the all group with 3 updates, by @jovandeginste, in
  [#837](https://github.com/jovandeginste/workout-tracker/pull/837)
- fix: use workout type max delta for map max speed, by @jovandeginste, in
  [#836](https://github.com/jovandeginste/workout-tracker/pull/836)
- chore(deps): bump github.com/gohugoio/hugo from 0.161.0 to 0.163.3, by
  @jovandeginste, in
  [#833](https://github.com/jovandeginste/workout-tracker/pull/833)
- chore(deps-dev): bump js-yaml from 4.1.1 to 4.2.0 in /frontend in the
  npm_and_yarn group across 1 directory, by @jovandeginste, in
  [#834](https://github.com/jovandeginste/workout-tracker/pull/834)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#832](https://github.com/jovandeginste/workout-tracker/pull/832)
  - Translated using Weblate (Turkish), by @BorATICI
- chore(deps-dev): bump shell-quote from 1.8.3 to 1.8.4 in /frontend in the
  npm_and_yarn group across 1 directory, by @jovandeginste, in
  [#831](https://github.com/jovandeginste/workout-tracker/pull/831)
- chore(deps): bump the all group with 2 updates, by @jovandeginste, in
  [#828](https://github.com/jovandeginste/workout-tracker/pull/828)
- chore(deps): bump actions/checkout from 6.0.2 to 6.0.3 in the all group across
  1 directory, by @jovandeginste, in
  [#827](https://github.com/jovandeginste/workout-tracker/pull/827)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#830](https://github.com/jovandeginste/workout-tracker/pull/830)
  - Translated using Weblate (Dutch), by @ka-mp-6765
  - Translated using Weblate (Swedish), by @ka-mp-6765
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#825](https://github.com/jovandeginste/workout-tracker/pull/825)
  - Translated using Weblate (Swedish), by @ka-mp-6765
  - Translated using Weblate (French), by @comedlm
- chore(deps): bump golangci/golangci-lint-action from 9.2.0 to 9.2.1 in the all
  group across 1 directory, by @jovandeginste, in
  [#822](https://github.com/jovandeginste/workout-tracker/pull/822)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#824](https://github.com/jovandeginste/workout-tracker/pull/824)
  - Translated using Weblate (Dutch)
  - Translated using Weblate (Chinese (Simplified Han script))

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.7.0...v2.8.0

## What's Changed in v2.7.0

- chore(deps): bump github.com/go-git/go-git/v5 from 5.19.0 to 5.19.1, by
  @jovandeginste, in
  [#817](https://github.com/jovandeginste/workout-tracker/pull/817)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#823](https://github.com/jovandeginste/workout-tracker/pull/823)
  - Translated using Weblate, by @weblate
- fix(auth): allow insecure token cookies, by @jovandeginste, in
  [#821](https://github.com/jovandeginste/workout-tracker/pull/821)
- Revert "fix: wrap translations FS to dynamically add top-level language key",
  by @jovandeginste, in
  [#819](https://github.com/jovandeginste/workout-tracker/pull/819)
- fix: wrap translations FS to dynamically add top-level language key, by
  @jovandeginste, in
  [#816](https://github.com/jovandeginste/workout-tracker/pull/816)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#814](https://github.com/jovandeginste/workout-tracker/pull/814)
  - Translated using Weblate (Swedish), by @Silensutu
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#807](https://github.com/jovandeginste/workout-tracker/pull/807)
  - Translated using Weblate (Swedish), by @Silensutu
  - Added translation using Weblate (Swedish)
  - Translated using Weblate (French), by @comedlm
- chore(deps): bump the all group across 1 directory with 11 updates, by
  @jovandeginste, in
  [#813](https://github.com/jovandeginste/workout-tracker/pull/813)
  - Re-generate templates with newest templ, by @jovandeginste
  - Implement security feature for cookies, by @jovandeginste
  - Upgrade Go to latest, by @jovandeginste
- chore(deps): bump github.com/go-git/go-git/v5 from 5.18.0 to 5.19.0, by
  @jovandeginste, in
  [#806](https://github.com/jovandeginste/workout-tracker/pull/806)
- chore(deps): bump github.com/gohugoio/hugo from 0.159.2 to 0.161.0, by
  @jovandeginste, in
  [#804](https://github.com/jovandeginste/workout-tracker/pull/804)
- Upgrade to Go v1.26, by @jovandeginste, in
  [#812](https://github.com/jovandeginste/workout-tracker/pull/812)
- feat(i18n): add Swedish language support, by @jovandeginste, in
  [#810](https://github.com/jovandeginste/workout-tracker/pull/810)
- chore(deps): Bump dependency gpxgo for timezone parsing, by @jovandeginste, in
  [#799](https://github.com/jovandeginste/workout-tracker/pull/799)
- chore(deps): bump postcss from 8.5.6 to 8.5.12 in /frontend in the
  npm_and_yarn group across 1 directory, by @jovandeginste, in
  [#797](https://github.com/jovandeginste/workout-tracker/pull/797)
- chore(deps): bump go.opentelemetry.io/otel from 1.40.0 to 1.41.0, by
  @jovandeginste, in
  [#796](https://github.com/jovandeginste/workout-tracker/pull/796)
- chore(deps): bump github.com/go-git/go-git/v5 from 5.17.1 to 5.18.0, by
  @jovandeginste, in
  [#791](https://github.com/jovandeginste/workout-tracker/pull/791)
- chore(deps): bump github.com/gohugoio/hugo from 0.149.1 to 0.159.2, by
  @jovandeginste, in
  [#788](https://github.com/jovandeginste/workout-tracker/pull/788)
- chore(deps-dev): bump @xmldom/xmldom from 0.8.12 to 0.8.13 in /frontend in the
  npm_and_yarn group across 1 directory, by @jovandeginste, in
  [#795](https://github.com/jovandeginste/workout-tracker/pull/795)
- chore(deps): bump github.com/jackc/pgx/v5 from 5.8.0 to 5.9.2, by
  @jovandeginste, in
  [#794](https://github.com/jovandeginste/workout-tracker/pull/794)
- updated documentation : file import via api examples, by @jovandeginste, in
  [#793](https://github.com/jovandeginste/workout-tracker/pull/793)
  - Update README with file upload instructions, by @jovandeginste
  - Merge pull request #1 from ka-mp-6765/ka-mp-6765-patch-1, by @ka-mp-6765
  - Update README.md, by @ka-mp-6765
- Fix latest measurement query, by @jovandeginste, in
  [#789](https://github.com/jovandeginste/workout-tracker/pull/789)
  - Only return most recent measurement from db, by @atomaka
  - Add test showing query issue, by @atomaka
- feat(route-segment): Create route segment from climb/descent, by
  @jovandeginste, in
  [#787](https://github.com/jovandeginste/workout-tracker/pull/787)
- feat(swimming): Improve parsing of swimming workouts from fit files, by
  @jovandeginste, in
  [#786](https://github.com/jovandeginste/workout-tracker/pull/786)
  - fix(calculations): Don't add location information when missing, by
    @jovandeginste
  - feat(swimming): Improve parsing of swimming workouts from fit files, by
    @jovandeginste
  - feat(swimming): Add stroke count for graphing, by @jovandeginste
- fix(nautical): Replace more occurences of units for nautical workouts, by
  @jovandeginste, in
  [#784](https://github.com/jovandeginste/workout-tracker/pull/784)
  - fix(pause): Fix calculation of AverageSpeedNoPause, by @jovandeginste
  - fix(nautical): Replace more occurences of units for nautical workouts, by
    @jovandeginste
- chore(deps): bump the all group with 5 updates, by @jovandeginste, in
  [#783](https://github.com/jovandeginste/workout-tracker/pull/783)
- chore(deps-dev): bump @xmldom/xmldom from 0.8.11 to 0.8.12 in /frontend in the
  npm_and_yarn group across 1 directory, by @jovandeginste, in
  [#782](https://github.com/jovandeginste/workout-tracker/pull/782)
- chore(deps): bump actions/setup-go from 6.3.0 to 6.4.0 in the all group across
  1 directory, by @jovandeginste, in
  [#781](https://github.com/jovandeginste/workout-tracker/pull/781)
- chore(deps): bump github.com/go-git/go-git/v5 from 5.16.5 to 5.17.1, by
  @jovandeginste, in
  [#780](https://github.com/jovandeginste/workout-tracker/pull/780)
- chore(deps): bump the npm_and_yarn group across 1 directory with 1 update, by
  @jovandeginste, in
  [#778](https://github.com/jovandeginste/workout-tracker/pull/778)
- fix(vendor): Install vendored dependencies in Docker container, by
  @jovandeginste, in
  [#777](https://github.com/jovandeginste/workout-tracker/pull/777)
- fix: Generate go mod vendor for dev environment, by @jovandeginste, in
  [#774](https://github.com/jovandeginste/workout-tracker/pull/774)
  - fix(docker): Run `go mod vendor` before starting dev environment, by
    @jovandeginste
  - fix: update README build instructions for vendor step and build path, by
    @Copilot
  - Initial plan, by @Copilot
- feat(server): make gzip compression configurable, by @jovandeginste, in
  [#776](https://github.com/jovandeginste/workout-tracker/pull/776)
- chore(cleanup): Remove vendored files from Git, by @jovandeginste, in
  [#773](https://github.com/jovandeginste/workout-tracker/pull/773)
- feat(distance): Allow TCX files with distance, but without coördinates, by
  @jovandeginste, in
  [#772](https://github.com/jovandeginste/workout-tracker/pull/772)
  - fix(nil): Guard against a potential nil, by @jovandeginste
  - Extend the TCX library with swimming metrics, by @jovandeginste
  - feat(distance): Allow TCX files with distance, but without coördinates, by
    @jovandeginste
  - fix(nil): Guard against a nil pointer, by @jovandeginste
- fix(workouts): update averages when updating manual workouts, by
  @jovandeginste, in
  [#771](https://github.com/jovandeginste/workout-tracker/pull/771)
- feat(sports): add nautical workouts, by @jovandeginste, in
  [#770](https://github.com/jovandeginste/workout-tracker/pull/770)
  - feat: add nautical units for sailing workouts, by @jovandeginste
  - feat(sports): add sailing workout type, by @jovandeginste
- fix(calendar): handle Z suffix in date query parameters, by @jovandeginste, in
  [#769](https://github.com/jovandeginste/workout-tracker/pull/769)
- fix: align dates according to bucket, by @jovandeginste, in
  [#763](https://github.com/jovandeginste/workout-tracker/pull/763)
- fix: make personal trend chart fill box vertically, by @jovandeginste, in
  [#766](https://github.com/jovandeginste/workout-tracker/pull/766)
  - fix(css): Use tailwind classes for personal times, by @jovandeginste
  - fix: make personal trend chart fill box vertically, by @pixelspark
- feat(climbs): add average speed to climb table, by @jovandeginste, in
  [#761](https://github.com/jovandeginste/workout-tracker/pull/761)
  - feat: show average speed for climbs/descents, by @pixelspark
- feat(workout): add chin-ups, pull-ups, and planking types, by @jovandeginste,
  in [#764](https://github.com/jovandeginste/workout-tracker/pull/764)
- fix: improve route segment matching for snowboarding and skiing, by
  @jovandeginste, in
  [#760](https://github.com/jovandeginste/workout-tracker/pull/760)
  - Apply suggestions from code review, by @pixelspark
  - fix: improve route segment matching for snowboarding and skiing, by
    @pixelspark
- chore(deps): bump the all group across 1 directory with 6 updates, by
  @jovandeginste, in
  [#758](https://github.com/jovandeginste/workout-tracker/pull/758)
- chore(deps): bump the all group with 7 updates, by @jovandeginste, in
  [#753](https://github.com/jovandeginste/workout-tracker/pull/753)
  - chore(templ): remove the version from generated templ files, by
    @jovandeginste
- chore(deps-dev): bump minimatch from 3.1.2 to 3.1.5 in /frontend in the
  npm_and_yarn group across 1 directory, by @jovandeginste, in
  [#751](https://github.com/jovandeginste/workout-tracker/pull/751)
- chore(deps): bump github.com/cloudflare/circl from 1.6.1 to 1.6.3, by
  @jovandeginste, in
  [#750](https://github.com/jovandeginste/workout-tracker/pull/750)
- chore(deps): bump filippo.io/edwards25519 from 1.1.0 to 1.1.1, by
  @jovandeginste, in
  [#749](https://github.com/jovandeginste/workout-tracker/pull/749)
- feat: route segment personal trend chart (rebase of PR #273), by
  @jovandeginste, in
  [#756](https://github.com/jovandeginste/workout-tracker/pull/756)
  - feat: add linear regression trend line and fix Y-axis precision in route
    segment chart, by @Copilot
  - feat: route segment personal trend chart (rebase of PR #273), by @Copilot

## New Contributors

- @Silensutu made their first contribution
- @comedlm made their first contribution
- @ka-mp-6765 made their first contribution
- @atomaka made their first contribution
- @Copilot made their first contribution

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.6.0...v2.7.0

## What's Changed in v2.6.0

- Update swagger, by @jovandeginste, in
  [#748](https://github.com/jovandeginste/workout-tracker/pull/748)
- feat(workout-types): add more workout types, by @jovandeginste, in
  [#747](https://github.com/jovandeginste/workout-tracker/pull/747)
  - Add maps for sit-ups and squats (and sort the list), by @jovandeginste
  - Reformat AGENTS.md, by @jovandeginste
  - refactor(workouts): use map for workout type aliases, by @jovandeginste
  - feat(workout-types): add more workout types, by @jovandeginste
- chore(deps): bump github.com/go-git/go-git/v5 from 5.16.2 to 5.16.5, by
  @jovandeginste, in
  [#745](https://github.com/jovandeginste/workout-tracker/pull/745)
- feat(workout-type): Add new workout types "indoor cycling" and "indoor
  running", by @jovandeginste, in
  [#744](https://github.com/jovandeginste/workout-tracker/pull/744)
  - feat(workout-type): Add new workout type "indoor running", by @jovandeginste
  - feat(workout-type): Add new workout type "indoor cycling", by @jovandeginste
- feat: Add support for Power metric, by @jovandeginste, in
  [#743](https://github.com/jovandeginste/workout-tracker/pull/743)
- Filter nil-positions when drawing points on the map, by @jovandeginste, in
  [#742](https://github.com/jovandeginste/workout-tracker/pull/742)
- Add calories and total calories from fit files, by @jovandeginste, in
  [#741](https://github.com/jovandeginste/workout-tracker/pull/741)
- Fix collision of extra distance data, by @jovandeginste, in
  [#740](https://github.com/jovandeginste/workout-tracker/pull/740)
- Add support for workouts with distance, but without GPS, by @jovandeginste, in
  [#738](https://github.com/jovandeginste/workout-tracker/pull/738)
- feat(health): Implement application and container health checks, by
  @jovandeginste, in
  [#736](https://github.com/jovandeginste/workout-tracker/pull/736)
- chore(deps): bump actions/checkout from 6.0.1 to 6.0.2 in the all group, by
  @jovandeginste, in
  [#730](https://github.com/jovandeginste/workout-tracker/pull/730)
- Bump templ to v0.3.960, by @jovandeginste, in
  [#734](https://github.com/jovandeginste/workout-tracker/pull/734)
- chore(deps): bump the all group with 7 updates, by @jovandeginste, in
  [#733](https://github.com/jovandeginste/workout-tracker/pull/733)
  - fix: use go tool, by @jovandeginste
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#732](https://github.com/jovandeginste/workout-tracker/pull/732)
  - Translated using Weblate (Russian), by @sikmir
- fix(gpx): Standardize GPX extension names more robustly, by @jovandeginste, in
  [#731](https://github.com/jovandeginste/workout-tracker/pull/731)
- fix(database): Support e-cycling and improve workout type matching, by
  @jovandeginste, in
  [#729](https://github.com/jovandeginste/workout-tracker/pull/729)
- Show workout icon when creating a manual workout, by @jovandeginste, in
  [#726](https://github.com/jovandeginste/workout-tracker/pull/726)
- feat: Add extra workout types, by @jovandeginste, in
  [#725](https://github.com/jovandeginste/workout-tracker/pull/725)
- fix: make reset api key button HTMX, by @jovandeginste, in
  [#724](https://github.com/jovandeginste/workout-tracker/pull/724)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#720](https://github.com/jovandeginste/workout-tracker/pull/720)
  - Translated using Weblate (Russian), by @sikmir
- docs/ci/devcontainer: development environment improvements, by @jovandeginste,
  in [#723](https://github.com/jovandeginste/workout-tracker/pull/723)
  - Incorporate suggestions from AI, by @jovandeginste
  - docs: wrap long lines in docs and track script, by @jovandeginste
  - docs: synchronize and update project documentation, by @jovandeginste
  - feat: add automated track animation generation, by @jovandeginste
  - docs: update agent guide with commit conventions, by @jovandeginste
  - chore: add agent guide and session configuration, by @jovandeginste
  - build: add Nix flake and direnv configuration, by @jovandeginste
- refactor(workouts): Improve climb detection logic and display, by
  @jovandeginste, in
  [#719](https://github.com/jovandeginste/workout-tracker/pull/719)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.5.1...v2.6.0

## What's Changed in v2.5.1

- chore(release): Update CI to use unified frontend build target, by
  @jovandeginste, in
  [#718](https://github.com/jovandeginste/workout-tracker/pull/718)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.5.0...v2.5.1

## What's Changed in v2.5.0

- Update changelog, by @jovandeginste, in
  [#717](https://github.com/jovandeginste/workout-tracker/pull/717)
- fix(background): Fix background task batch processing (again), by
  @jovandeginste, in
  [#716](https://github.com/jovandeginste/workout-tracker/pull/716)
  - chore(screenshot): Update all screenshots, by @jovandeginste
  - fix(profile): Reset `ShowTabs` when resetting profile boolean settings, by
    @jovandeginste
  - chore(i18n): Remove unused translation keys, by @jovandeginste
  - fix(background): Fix background task batch processing (again), by
    @jovandeginste
- fix(climb): Fix average climb slope rendering, by @jovandeginste, in
  [#715](https://github.com/jovandeginste/workout-tracker/pull/715)
- feat(assets): Introduce application logos and update UI elements, by
  @jovandeginste, in
  [#714](https://github.com/jovandeginste/workout-tracker/pull/714)
- feat: Implement tabbed content view for workout details, by @jovandeginste, in
  [#713](https://github.com/jovandeginste/workout-tracker/pull/713)
  - Final fix of the workout update routine, by @jovandeginste
  - style(ui): Improve responsiveness of workout climb table, by @jovandeginste
  - feat: Implement tabbed content view for workout details, by @jovandeginste
- fix(background): Correct variable scoping and add error logging for batch
  queries, by @jovandeginste, in
  [#712](https://github.com/jovandeginste/workout-tracker/pull/712)
- fix(background): Fix background job and improve logging structure, by
  @jovandeginste, in
  [#711](https://github.com/jovandeginste/workout-tracker/pull/711)
- build: let Git handle line-endings, by @jovandeginste, in
  [#683](https://github.com/jovandeginste/workout-tracker/pull/683)
  - build: let Git handle line-endings, by @mu88
- feat(background): Use worker pools to replace background loop, by
  @jovandeginste, in
  [#701](https://github.com/jovandeginste/workout-tracker/pull/701)
  - refactor(worker): Simplify background worker processing, by @jovandeginste
  - Fix and improve background pool logic, by @jovandeginste
  - Perform early (one-time) init of timezone finder, by @jovandeginste
  - feat(background): Use worker pools to replace background loop, by
    @jovandeginste
- fix(deps): Downgrade templ to v0.3.943, by @jovandeginste, in
  [#710](https://github.com/jovandeginste/workout-tracker/pull/710)
- chore(update): Update dependencies, by @jovandeginste, in
  [#709](https://github.com/jovandeginste/workout-tracker/pull/709)
  - Reformat all templates, by @jovandeginste
  - chore(update): Update dependencies, by @jovandeginste
- fix(database): Correct slope percentage checks for climb categories, by
  @jovandeginste, in
  [#708](https://github.com/jovandeginste/workout-tracker/pull/708)
- Revert "chore(deps): bump the all group across 1 directory with 12 updates",
  by @jovandeginste, in
  [#706](https://github.com/jovandeginste/workout-tracker/pull/706)
- chore(deps): bump the all group across 1 directory with 12 updates, by
  @jovandeginste, in
  [#703](https://github.com/jovandeginste/workout-tracker/pull/703)
  - Update templates with new version of templ, by @jovandeginste
- refactor(slope): Improve slope calculation and visualization, by
  @jovandeginste, in
  [#704](https://github.com/jovandeginste/workout-tracker/pull/704)
- feat(workout): Add support for 2D distance calculation and display, by
  @jovandeginste, in
  [#702](https://github.com/jovandeginste/workout-tracker/pull/702)
- refactor(database): Defer metric and address updates until `UpdateData`, by
  @jovandeginste, in
  [#700](https://github.com/jovandeginste/workout-tracker/pull/700)
- feat: Allow HTML content in notices, by @jovandeginste, in
  [#699](https://github.com/jovandeginste/workout-tracker/pull/699)
  - Fix dev environment via Makefile, by @jovandeginste
- chore(deps-dev): bump js-yaml from 4.1.0 to 4.1.1 in /frontend in the
  npm_and_yarn group across 1 directory, by @jovandeginste, in
  [#686](https://github.com/jovandeginste/workout-tracker/pull/686)
- chore(deps): bump golang.org/x/crypto from 0.42.0 to 0.45.0, by
  @jovandeginste, in
  [#687](https://github.com/jovandeginste/workout-tracker/pull/687)
- Add support for Portuguese, by @jovandeginste, in
  [#694](https://github.com/jovandeginste/workout-tracker/pull/694)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#689](https://github.com/jovandeginste/workout-tracker/pull/689)
  - Translated using Weblate (Portuguese), by @SantosSi
  - Added translation using Weblate (Portuguese), by @SantosSi
- chore(deps): bump the all group across 1 directory with 2 updates, by
  @jovandeginste, in
  [#693](https://github.com/jovandeginste/workout-tracker/pull/693)
- chore(deps): bump the all group with 3 updates, by @jovandeginste, in
  [#688](https://github.com/jovandeginste/workout-tracker/pull/688)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#678](https://github.com/jovandeginste/workout-tracker/pull/678)
  - Added translation using Weblate (Turkish (Ottoman))
- Dev Container, by @jovandeginste, in
  [#682](https://github.com/jovandeginste/workout-tracker/pull/682)
  - Merge .editorconfig into .prettierrc, by @jovandeginste
  - Re-format README, by @jovandeginste
  - fix(build): Build frontend and templates when building `build-server`, by
    @jovandeginste
  - ci: build Dev Container on Go version or Node.js packages change, by @mu88
  - build: provide Dev Container, by @mu88
- chore(deps): bump golangci/golangci-lint-action from 8.0.0 to 9.0.0 in the all
  group, by @jovandeginste, in
  [#684](https://github.com/jovandeginste/workout-tracker/pull/684)
- Verify if templates are actually formatted, by @jovandeginste, in
  [#685](https://github.com/jovandeginste/workout-tracker/pull/685)
  - Generate templ files after formatting, by @jovandeginste
  - Format all templ files, by @jovandeginste
  - Verify if templates are actually formatted, by @jovandeginste
- feat(geocoder): Add offline mode configuration, by @jovandeginste, in
  [#681](https://github.com/jovandeginste/workout-tracker/pull/681)
- feat(worker): Allow custom worker delay time, by @jovandeginste, in
  [#677](https://github.com/jovandeginste/workout-tracker/pull/677)
- feat(workout) smooth slope values to filter outliers, by @jovandeginste, in
  [#676](https://github.com/jovandeginste/workout-tracker/pull/676)
  - feat(workout) smooth slope values to filter outliers, by @bastianjoel
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#673](https://github.com/jovandeginste/workout-tracker/pull/673)
  - Translated using Weblate (Russian), by @sikmir
- build(deps): Update Go and frontend dependencies, by @jovandeginste, in
  [#672](https://github.com/jovandeginste/workout-tracker/pull/672)
  - fix(deps): Run npm update in frontend directory, by @jovandeginste
- fix(workout): fix fit file workout name date empty, by @bastianjoel, in
  [#670](https://github.com/jovandeginste/workout-tracker/pull/670)
- fix(workouts) fix workouts uploaded from zip file cannot be updated, by
  @bastianjoel, in
  [#669](https://github.com/jovandeginste/workout-tracker/pull/669)
- feat(i18n): Add Spanish (es) localization, by @jovandeginste, in
  [#668](https://github.com/jovandeginste/workout-tracker/pull/668)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#667](https://github.com/jovandeginste/workout-tracker/pull/667)
  - Translated using Weblate (Spanish), by @Gogmaghog
- feat(workout) Add workout chart distance x-axis, by @jovandeginste, in
  [#647](https://github.com/jovandeginste/workout-tracker/pull/647)
  - refactor(ui): Improve workout view headings and navigation placement, by
    @jovandeginste
  - feat(workout) Add workout chart distance x-axis, by @bastianjoel
- refactor(geocoder): Externalize client config and improve initialization, by
  @jovandeginste, in
  [#666](https://github.com/jovandeginste/workout-tracker/pull/666)
- feat(geocoder): Add automatic retries for HTTP requests, by @jovandeginste, in
  [#665](https://github.com/jovandeginste/workout-tracker/pull/665)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#663](https://github.com/jovandeginste/workout-tracker/pull/663)
  - Added translation using Weblate (Spanish)
  - Translated using Weblate (German)
  - Translated using Weblate (Chinese (Simplified Han script))
  - Translated using Weblate (French), by @Flyingfufu
- Improve slope detection, by @jovandeginste, in
  [#661](https://github.com/jovandeginste/workout-tracker/pull/661)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#659](https://github.com/jovandeginste/workout-tracker/pull/659)
  - Translated using Weblate (French), by @Flyingfufu
- feat(location): Improve location handling and display for workouts, by
  @jovandeginste, in
  [#660](https://github.com/jovandeginste/workout-tracker/pull/660)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#656](https://github.com/jovandeginste/workout-tracker/pull/656)
  - Translated using Weblate (German)
  - Translated using Weblate (French), by @Flyingfufu
- feat(workout): Display detected climbs on workout page, by @jovandeginste, in
  [#655](https://github.com/jovandeginste/workout-tracker/pull/655)
- fix(details): Show the lock correctly, by @jovandeginste, in
  [#654](https://github.com/jovandeginste/workout-tracker/pull/654)
- fix(database): Correct workout average update and map detail saving, by
  @jovandeginste, in
  [#653](https://github.com/jovandeginste/workout-tracker/pull/653)
- feat(workouts_slope): Introduce climb numbering for slope detection, by
  @jovandeginste, in
  [#652](https://github.com/jovandeginste/workout-tracker/pull/652)
- feat(workout): Add slope detection and visualization, by @jovandeginste, in
  [#649](https://github.com/jovandeginste/workout-tracker/pull/649)
- chore(deps): bump actions/setup-go from 5.5.0 to 6.0.0 in the all group, by
  @jovandeginste, in
  [#651](https://github.com/jovandeginste/workout-tracker/pull/651)
- feat(workout): Implement workout lock feature, by @jovandeginste, in
  [#648](https://github.com/jovandeginste/workout-tracker/pull/648)
- feat(workout): Add support for custom workout types, by @jovandeginste, in
  [#650](https://github.com/jovandeginste/workout-tracker/pull/650)
- refactor(docker): Consolidate Docker Compose setup to use profiles, by
  @jovandeginste, in
  [#646](https://github.com/jovandeginste/workout-tracker/pull/646)
- feat(workout) improve breakdown table, by @jovandeginste, in
  [#632](https://github.com/jovandeginste/workout-tracker/pull/632)
  - Breakdown table change requests, by @bastianjoel
  - Update chart time format, by @bastianjoel
  - Fix tempo unit not displayed, by @bastianjoel
  - Update page template, by @bastianjoel
  - Add missing map marker on chart hover, by @bastianjoel
  - Improve breakdown table horizontal scrolling, by @bastianjoel
  - Add lit localization, by @bastianjoel
  - Fix prettier, by @bastianjoel
  - Remove scrollIntoView, by @bastianjoel
  - Reset map zoom, by @bastianjoel
  - Switch workout chart to ChartJS, by @bastianjoel
  - Custom interval size selection, by @bastianjoel
  - Improve elevation column, by @bastianjoel
  - Change options for dev build, by @bastianjoel
  - Zoom in on chart, by @bastianjoel
  - Implement breakdown component, by @bastianjoel
  - Use lit, by @bastianjoel
  - WIP: Move breakdown logic to web component, by @bastianjoel
  - feat(workout) improve breakdown table, by @bastianjoel
- feat(secrets): Add support for reading secrets from files, by @jovandeginste,
  in [#645](https://github.com/jovandeginste/workout-tracker/pull/645)
- Add generated templ files check to test workflow, by @jovandeginste, in
  [#643](https://github.com/jovandeginste/workout-tracker/pull/643)
  - Add generated templ files check to test workflow, by @bastianjoel
- chore(deps): Update templ generated files to v0.3.943, by @jovandeginste, in
  [#641](https://github.com/jovandeginste/workout-tracker/pull/641)
- Update Dockerfile go version to `1.25.1`, by @jovandeginste, in
  [#642](https://github.com/jovandeginste/workout-tracker/pull/642)
  - Update Dockerfile go version to `1.25.1`, by @bastianjoel
- refactor(workouts): Extract workout data preparation logic, by @jovandeginste,
  in [#640](https://github.com/jovandeginste/workout-tracker/pull/640)
  - fix(workouts): Add nil check for workout details, by @jovandeginste
  - refactor(workouts): Extract workout data preparation logic, by
    @jovandeginste
- feat(equipment): Implement notes functionality, by @jovandeginste, in
  [#639](https://github.com/jovandeginste/workout-tracker/pull/639)
- fix(fit): Base the name of a workout on the local time, by @jovandeginste, in
  [#637](https://github.com/jovandeginste/workout-tracker/pull/637)
- chore(deps): bump the all group with 9 updates, by @jovandeginste, in
  [#634](https://github.com/jovandeginste/workout-tracker/pull/634)
- fix: heatmap config text in dark mode, by @jovandeginste, in
  [#631](https://github.com/jovandeginste/workout-tracker/pull/631)
  - fix: heatmap config text in dark mode, by @cjc7373
- feat: user can control some options in heatmap, by @jovandeginste, in
  [#623](https://github.com/jovandeginste/workout-tracker/pull/623)
  - Add toggle to only show traces, by @jovandeginste
  - run prettier, by @cjc7373
  - feat: user can control some options in heatmap, by @cjc7373
- chore(deps): bump github.com/go-viper/mapstructure/v2 from 2.3.0 to 2.4.0 in
  the go_modules group, by @jovandeginste, in
  [#629](https://github.com/jovandeginste/workout-tracker/pull/629)
- Minor workout chart improvements, by @jovandeginste, in
  [#626](https://github.com/jovandeginste/workout-tracker/pull/626)
  - Improve workout chart, by @bastianjoel
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#627](https://github.com/jovandeginste/workout-tracker/pull/627)
  - Translated using Weblate (Russian), by @yurtpage
- fix(user-registration): Make sure user can not register as admin / active, by
  @jovandeginste, in
  [#625](https://github.com/jovandeginste/workout-tracker/pull/625)
  - fix(ui): Keep the workout graph at 500px, by @jovandeginste
  - fix(user-registration): Make sure user can not register as admin / active,
    by @jovandeginste
- Improve map performance, by @jovandeginste, in
  [#624](https://github.com/jovandeginste/workout-tracker/pull/624)
  - Add tooltips for start/end, by @bastianjoel
  - Reduce workout page size, by @bastianjoel
  - Improve map performance, by @bastianjoel
- Update the README file with correct paths and base compose file, by
  @jovandeginste, in
  [#622](https://github.com/jovandeginste/workout-tracker/pull/622)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#621](https://github.com/jovandeginste/workout-tracker/pull/621)
  - Translated using Weblate (German)
- Improve release workflow documentation, by @jovandeginste, in
  [#612](https://github.com/jovandeginste/workout-tracker/pull/612)
  - refactor(docker): Move Docker configuration to dedicated directory, by
    @jovandeginste
  - chore(i18n): Remove Crowdin configuration, by @jovandeginste
  - Restructure docker-compose files to improve reuse, by @jovandeginste
  - Re-order to get Dockerfiles more or less in sync, by @jovandeginste
  - Fix the "native" building workflow (for now at least), by @jovandeginste
  - Improve release workflow documentation, by @jovandeginste
- chore(deps): bump golang from 1.24.1-alpine to 1.24.6-alpine, by
  @jovandeginste, in
  [#619](https://github.com/jovandeginste/workout-tracker/pull/619)
- chore(deps): bump actions/checkout from 4 to 5 in the all group, by
  @jovandeginste, in
  [#618](https://github.com/jovandeginste/workout-tracker/pull/618)
- feat(workout) improve workout detail chart, by @jovandeginste, in
  [#617](https://github.com/jovandeginste/workout-tracker/pull/617)
  - feat(workout) improve workout detail chart, by @bastianjoel
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#613](https://github.com/jovandeginste/workout-tracker/pull/613)
  - Translated using Weblate (Chinese (Simplified Han script))
- Feat: Import workout type from GPX name field., by @jovandeginste, in
  [#608](https://github.com/jovandeginste/workout-tracker/pull/608)
  - Feat: Import workout type from GPX name field., by @thomasrenes
- Feat: Add workout types inline-skating and horse-riding., by @jovandeginste,
  in [#607](https://github.com/jovandeginste/workout-tracker/pull/607)
  - Fix: Formatting., by @thomasrenes
  - Feat: Add workout types inline-skating and horse-riding., by @thomasrenes
- feat(stats) use weighted averages from MapData for stats, by @jovandeginste,
  in [#606](https://github.com/jovandeginste/workout-tracker/pull/606)
  - feat(stats) use weighted averages, by @bastianjoel
  - refactor(stats) use averages from MapData, by @bastianjoel
- feat(metrics) use enhanced speed readings from gpx files, by @jovandeginste,
  in [#605](https://github.com/jovandeginste/workout-tracker/pull/605)
  - feat(metrics) use enhanced speed readings from gpx files, by @bastianjoel
- Improve development workflow, by @jovandeginste, in
  [#547](https://github.com/jovandeginste/workout-tracker/pull/547)
  - feat(dev): Standardize local development environments, by @jovandeginste
  - Add sqlite dev setup, by @bastianjoel
  - Fix build-frontend, by @bastianjoel
  - Fix route segment create, by @bastianjoel
  - Merge branch 'master' into docker-compose-dev-workflow, by @bastianjoel
  - Review, by @bastianjoel
  - Fix Dockerfile, by @bastianjoel
  - Final cleanup, by @bastianjoel
  - Heatmap, by @bastianjoel
  - Statistics web component, by @bastianjoel
  - Fix prettier, by @bastianjoel
  - Merge branch 'master' into docker-compose-dev-workflow, by @bastianjoel
  - Create route segments, by @bastianjoel
  - Cleanup, by @bastianjoel
  - Move workout map to web component, by @bastianjoel
  - Run libraries directly, by @bastianjoel
  - templ proxy, by @bastianjoel
  - Merge branch 'master' into docker-compose-dev-workflow, by @bastianjoel
  - Revert "Generate templ files with version from go.mod", by @bastianjoel
  - Move workout stats into web component, by @bastianjoel
  - Use postgres in docker setup, by @bastianjoel
  - Use web component for profile_calendar, by @bastianjoel
  - Fix embed test, by @bastianjoel
  - Fix formatting, by @bastianjoel
  - Generate templ files with version from go.mod, by @bastianjoel
  - Pin docker image versions, by @bastianjoel
  - Add docker compose dev workflow, by @bastianjoel

## New Contributors

- @SantosSi made their first contribution
- @mu88 made their first contribution
- @Gogmaghog made their first contribution
- @Flyingfufu made their first contribution
- @cjc7373 made their first contribution
- @thomasrenes made their first contribution

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.4.1...v2.5.0

## What's Changed in v2.4.1

- feat(stats): Allow users to customize displayed total statistics, by
  @jovandeginste, in
  [#611](https://github.com/jovandeginste/workout-tracker/pull/611)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#604](https://github.com/jovandeginste/workout-tracker/pull/604)
  - Translated using Weblate (Russian), by @yurtpage
- feat(metrics): Add enhanced speed and temperature to workouts, by
  @jovandeginste, in
  [#603](https://github.com/jovandeginste/workout-tracker/pull/603)
- refactor(conversions): Replace strconv with spf13/cast, by @jovandeginste, in
  [#602](https://github.com/jovandeginste/workout-tracker/pull/602)
  - refactor(conversions): Replace strconv with spf13/cast or fmt, by
    @jovandeginste
- feat(config): Add web root configuration examples, by @jovandeginste, in
  [#601](https://github.com/jovandeginste/workout-tracker/pull/601)
- feat(calendar): Implement timezone support for calendar view, by
  @jovandeginste, in
  [#600](https://github.com/jovandeginste/workout-tracker/pull/600)
- Fix zero division errors for workouts with total duration of 0, by
  @jovandeginste, in
  [#596](https://github.com/jovandeginste/workout-tracker/pull/596)
  - Fix zero division errors for workouts with total duration of 0, by
    @bastianjoel
- feat(web): Add configurable web root, by @jovandeginste, in
  [#599](https://github.com/jovandeginste/workout-tracker/pull/599)
  - build(swagger): Automate committing generated documentation, by
    @jovandeginste
  - chore(templates): Generate templates with new version of templ, by
    @jovandeginste
  - feat(web): Add configurable web root, by @jovandeginste
- chore(deps): bump golang from 1.24.4-alpine to 1.24.5-alpine, by
  @jovandeginste, in
  [#589](https://github.com/jovandeginste/workout-tracker/pull/589)
- chore(deps): bump the all group with 9 updates, by @jovandeginste, in
  [#598](https://github.com/jovandeginste/workout-tracker/pull/598)
- Fix `AverageSpeedNoPause` not updated correctly, by @jovandeginste, in
  [#583](https://github.com/jovandeginste/workout-tracker/pull/583)
  - refactor(workout): Extract and refine average metric calculations, by
    @jovandeginste
  - Fix `AverageSpeedNoPause` not updated correctly, by @bastianjoel
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#584](https://github.com/jovandeginste/workout-tracker/pull/584)
  - Translated using Weblate (Chinese (Simplified Han script))
  - Translated using Weblate (German)
- fix(ui): restore the recent activities section, by @jovandeginste, in
  [#585](https://github.com/jovandeginste/workout-tracker/pull/585)
  - fix(ui): restore the recent activities section, by @nicosomb

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.4.0...v2.4.1

## What's Changed in v2.4.0

- Update changelog, by @jovandeginste, in
  [#582](https://github.com/jovandeginste/workout-tracker/pull/582)
- feat(calendar): Send workout end times to calendar, by @jovandeginste, in
  [#581](https://github.com/jovandeginste/workout-tracker/pull/581)
- feat(statistics): Distinguish aggregation bucket from representative day, by
  @jovandeginste, in
  [#580](https://github.com/jovandeginste/workout-tracker/pull/580)
- fix(user): Rebuild user show template, by @jovandeginste, in
  [#579](https://github.com/jovandeginste/workout-tracker/pull/579)
- Add cadence stats to workout details, by @jovandeginste, in
  [#576](https://github.com/jovandeginste/workout-tracker/pull/576)
  - Fix json, by @bastianjoel
  - Fix potention Zero division error, by @bastianjoel
  - Add cadence stats to workout details, by @bastianjoel
- refactor(handlers): Extract calendar API handler, by @jovandeginste, in
  [#578](https://github.com/jovandeginste/workout-tracker/pull/578)
- chore(deps): bump gorm.io/datatypes from 1.2.5 to 1.2.6 in the all group, by
  @jovandeginste, in
  [#575](https://github.com/jovandeginste/workout-tracker/pull/575)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#573](https://github.com/jovandeginste/workout-tracker/pull/573)
  - Translated using Weblate (Portuguese (Brazil)), by @matheuseduardo
  - Translated using Weblate (Polish), by @michal-stelmach
  - Translated using Weblate (Finnish), by @weblate
  - Translated using Weblate (Russian), by @weblate
  - Translated using Weblate (Dutch), by @weblate
  - Translated using Weblate (German), by @weblate
- fix(ui): change the test on other users sections, by @jovandeginste, in
  [#572](https://github.com/jovandeginste/workout-tracker/pull/572)
  - fix(ui): change the test on other users sections, by @nicosomb
- fix(ui): Rebuild code after changing templates, by @jovandeginste, in
  [#571](https://github.com/jovandeginste/workout-tracker/pull/571)
- refactor(workouts): Update icon for matching route segments, by
  @jovandeginste, in
  [#570](https://github.com/jovandeginste/workout-tracker/pull/570)
- Improve import of GPX files with time issues, by @jovandeginste, in
  [#569](https://github.com/jovandeginste/workout-tracker/pull/569)
  - fix(workout): Ensure data consistency after GPX import, by @jovandeginste
  - feat(gpx): Improve GPX time precision and parsing robustness, by
    @jovandeginste
- build(deps): Update Go and frontend dependencies, by @jovandeginste, in
  [#568](https://github.com/jovandeginste/workout-tracker/pull/568)
  - build(make): Automate dependency update workflow, by @jovandeginste
- chore(deps): bump github.com/go-viper/mapstructure/v2 from 2.2.1 to 2.3.0 in
  the go_modules group, by @jovandeginste, in
  [#567](https://github.com/jovandeginste/workout-tracker/pull/567)
- feat: add workout public link deletion, by @jovandeginste, in
  [#565](https://github.com/jovandeginste/workout-tracker/pull/565)
  - refactor(workouts): Improve workout sharing UI and text, by @jovandeginste
  - feat(htmx): Implement HTMX method override for workout share actions, by
    @jovandeginste
  - feat: add workout public link deletion, by @nicosomb
- Fix the way templ is run, by @jovandeginste, in
  [#566](https://github.com/jovandeginste/workout-tracker/pull/566)
  - style(makefile): Standardize indentation of multi-line commands, by
    @jovandeginste
  - Recompile with correct version of templ, by @jovandeginste
  - build: Use local paths for Go-installed tools in Makefile, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.3.0...v2.4.0

## What's Changed in v2.3.0

- Update changelog, by @jovandeginste, in
  [#564](https://github.com/jovandeginste/workout-tracker/pull/564)
- chore(deps): bump the all group with 5 updates, by @jovandeginste, in
  [#563](https://github.com/jovandeginste/workout-tracker/pull/563)
- chore(deps): bump node from 22-alpine to 24-alpine, by @jovandeginste, in
  [#562](https://github.com/jovandeginste/workout-tracker/pull/562)
- Use `asset` dir directly on development, by @jovandeginste, in
  [#560](https://github.com/jovandeginste/workout-tracker/pull/560)
  - Use `asset` dir directly on development, by @bastianjoel
- Specify used docker image versions in `Dockerfile`, by @jovandeginste, in
  [#559](https://github.com/jovandeginste/workout-tracker/pull/559)
  - Specify used docker image versions in `Dockerfile`, by @bastianjoel
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#555](https://github.com/jovandeginste/workout-tracker/pull/555)
  - Translated using Weblate (French), by @nicosomb
  - Translated using Weblate (Turkish), by @BorATICI
  - Translated using Weblate (French)
- Align templ version with version from go.mod, by @jovandeginste, in
  [#558](https://github.com/jovandeginste/workout-tracker/pull/558)
  - Align templ version with version from go.mod, by @bastianjoel
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#552](https://github.com/jovandeginste/workout-tracker/pull/552)
  - Translated using Weblate (Chinese (Simplified Han script))
  - Translated using Weblate (Turkish), by @BorATICI
  - Translated using Weblate (Portuguese (Brazil)), by @matheuseduardo
- Portuguese (brazilian) translation file, by @jovandeginste, in
  [#553](https://github.com/jovandeginste/workout-tracker/pull/553)
  - Portuguese (brazilian) translation file, by @matheuseduardo
- docs(readme): Add reference to Runtastic/Adidas Running import tool, by
  @jovandeginste, in
  [#551](https://github.com/jovandeginste/workout-tracker/pull/551)
- fix(database): Prevent pre-migration error on missing columns, by
  @jovandeginste, in
  [#550](https://github.com/jovandeginste/workout-tracker/pull/550)
- refactor(views): Move markdown rendering to helper, by @jovandeginste, in
  [#549](https://github.com/jovandeginste/workout-tracker/pull/549)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#546](https://github.com/jovandeginste/workout-tracker/pull/546)
  - Translated using Weblate (Russian), by @yurtpage
- feat(i18n): Add support for Brazilian Portuguese and Turkish languages, by
  @jovandeginste, in
  [#548](https://github.com/jovandeginste/workout-tracker/pull/548)
- chore(deps): bump github.com/a-h/templ from 0.3.865 to 0.3.887 in the all
  group, by @jovandeginste, in
  [#543](https://github.com/jovandeginste/workout-tracker/pull/543)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#545](https://github.com/jovandeginste/workout-tracker/pull/545)
  - Translated using Weblate (Finnish), by @sikmir
  - Translated using Weblate (Russian), by @sikmir
- feat(workouts): Add Open GPX Tracker for iOS to trusted altitude sources, by
  @jovandeginste, in
  [#541](https://github.com/jovandeginste/workout-tracker/pull/541)
- Small fixes, by @jovandeginste, in
  [#540](https://github.com/jovandeginste/workout-tracker/pull/540)
  - Add variable containing list of supported file types, by @jovandeginste
  - Update dependencies, by @jovandeginste
  - Rebuild after tooling upgrade, by @jovandeginste
- Check the lowercase file extension, by @jovandeginste, in
  [#538](https://github.com/jovandeginste/workout-tracker/pull/538)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#535](https://github.com/jovandeginste/workout-tracker/pull/535)
  - Translated using Weblate (Polish), by @michal-stelmach
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#533](https://github.com/jovandeginste/workout-tracker/pull/533)
  - Translated using Weblate (Chinese (Simplified Han script))
- fix(translation): Fix translation of update button for route route_segments,
  by @jovandeginste, in
  [#534](https://github.com/jovandeginste/workout-tracker/pull/534)
- chore(deps): bump actions/setup-go from 5.4.0 to 5.5.0 in the all group, by
  @jovandeginste, in
  [#530](https://github.com/jovandeginste/workout-tracker/pull/530)
- Add workout type other, by @jovandeginste, in
  [#529](https://github.com/jovandeginste/workout-tracker/pull/529)
  - style: Format workout type configuration map, by @jovandeginste
  - Add workout type other
- Bump all dependencies, by @jovandeginste, in
  [#528](https://github.com/jovandeginste/workout-tracker/pull/528)
- chore(deps): bump golangci/golangci-lint-action from 7.0.0 to 8.0.0 in the all
  group, by @jovandeginste, in
  [#527](https://github.com/jovandeginste/workout-tracker/pull/527)
- chore(deps): bump the all group with 2 updates, by @jovandeginste, in
  [#525](https://github.com/jovandeginste/workout-tracker/pull/525)
- fix(measurement): ensure correct measurement timezone handling, by
  @jovandeginste, in
  [#524](https://github.com/jovandeginste/workout-tracker/pull/524)
- fix(steps): Only update steps if they are not zero, by @jovandeginste, in
  [#523](https://github.com/jovandeginste/workout-tracker/pull/523)
- feat: expose SearchLocations function, by @jovandeginste, in
  [#520](https://github.com/jovandeginste/workout-tracker/pull/520)
- Add rowing as a workout type, by @jovandeginste, in
  [#519](https://github.com/jovandeginste/workout-tracker/pull/519)
- fix(statistics): translate statistics page, by @jovandeginste, in
  [#517](https://github.com/jovandeginste/workout-tracker/pull/517)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#513](https://github.com/jovandeginste/workout-tracker/pull/513)
  - Translated using Weblate (Chinese (Simplified Han script))
  - Translated using Weblate (German)

## New Contributors

- @nicosomb made their first contribution
- @BorATICI made their first contribution
- @matheuseduardo made their first contribution
- @yurtpage made their first contribution

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.2.2...v2.3.0

## What's Changed in v2.2.2

- fix(uint64): Match the bit size of the uint64 IDs, by @jovandeginste, in
  [#512](https://github.com/jovandeginste/workout-tracker/pull/512)
- fix(filters): Fix the different filters with translation keys, by
  @jovandeginste, in
  [#511](https://github.com/jovandeginste/workout-tracker/pull/511)
- Fix workout equipment not saved, by @jovandeginste, in
  [#509](https://github.com/jovandeginste/workout-tracker/pull/509)
  - fix(model): Undo json tags for base database model, by @jovandeginste
  - chore(type): Use uint64 for the ids, by @jovandeginste
  - Fix workout equipment not saved, by @bastianjoel
- Test user returned from API contains no sensitive information, by
  @jovandeginste, in
  [#506](https://github.com/jovandeginste/workout-tracker/pull/506)
  - Print new release url, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.2.1...v2.2.2

## What's Changed in v2.2.1

- Update swagger, by @jovandeginste, in
  [#505](https://github.com/jovandeginste/workout-tracker/pull/505)
  - Update all dependencies, by @jovandeginste
  - Hide user secrets in swagger docs, by @jovandeginste
- Replace delete with htmx, by @jovandeginste, in
  [#504](https://github.com/jovandeginste/workout-tracker/pull/504)
  - Update list of techs, by @jovandeginste
  - Remove legacy javascript, by @jovandeginste
  - Replace equipment delete with htmx, by @jovandeginste
  - Convert user deletion to htmx, by @jovandeginste
  - Convert route segment deletion to htmx, by @jovandeginste
  - Add missing translation, by @jovandeginste
  - Convert workout delete to htmx, by @jovandeginste
  - Bump version of templ, by @jovandeginste
- fix(api): whoami result not wrapped in APIResponse, by @jovandeginste, in
  [#503](https://github.com/jovandeginste/workout-tracker/pull/503)
  - fix(api): whoami result not wrapped in APIResponse, by @bastianjoel
- fix(api) Fix WorkoutData json names, by @jovandeginste, in
  [#502](https://github.com/jovandeginste/workout-tracker/pull/502)
  - fix(api) Fix WorkoutData json names, by @bastianjoel
- Update changelog, by @jovandeginste, in
  [#501](https://github.com/jovandeginste/workout-tracker/pull/501)
- Bump all dependencies, by @jovandeginste, in
  [#500](https://github.com/jovandeginste/workout-tracker/pull/500)
- fix(i18n): rename translation keys to order by options, by @jovandeginste, in
  [#499](https://github.com/jovandeginste/workout-tracker/pull/499)
- Align api field names with `swagger.yml`, by @jovandeginste, in
  [#496](https://github.com/jovandeginste/workout-tracker/pull/496)
  - Fix tests, by @bastianjoel
  - fix(docs): Update swagger docs with new field names, by @jovandeginste
  - fix(api): Export fields with canonical json names, by @jovandeginste
  - fix(api): Remove sensitive fields from user struct, by @jovandeginste
  - feat(lint): Update golangci-lint configuration to v2, by @jovandeginste
  - Update templates, by @bastianjoel
  - Align api field names with swagger.yml, by @bastianjoel
- chore(deps): bump the all group with 2 updates, by @jovandeginste, in
  [#493](https://github.com/jovandeginste/workout-tracker/pull/493)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#495](https://github.com/jovandeginste/workout-tracker/pull/495)
  - Translated using Weblate (Polish), by @michal-stelmach
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#494](https://github.com/jovandeginste/workout-tracker/pull/494)
  - Translated using Weblate (Chinese (Simplified Han script))

## New Contributors

- @bastianjoel made their first contribution

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.2.0...v2.2.1

## What's Changed in v2.2.0

- feat(release): Add release tooling, by @jovandeginste, in
  [#492](https://github.com/jovandeginste/workout-tracker/pull/492)
- feat(i18n): Enable Polish translation, by @jovandeginste, in
  [#491](https://github.com/jovandeginste/workout-tracker/pull/491)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#488](https://github.com/jovandeginste/workout-tracker/pull/488)
  - Translated using Weblate (Polish), by @michal-stelmach
  - Added translation using Weblate (Polish)
- feat(i18n): add polish language support, by @jovandeginste, in
  [#490](https://github.com/jovandeginste/workout-tracker/pull/490)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#487](https://github.com/jovandeginste/workout-tracker/pull/487)
  - Translated using Weblate (Dutch)
  - Translated using Weblate (Chinese (Simplified Han script)), by @weblate
  - Translated using Weblate (Finnish), by @weblate
  - Translated using Weblate (Dutch), by @weblate
  - Translated using Weblate (Italian), by @weblate
  - Translated using Weblate (French), by @weblate
  - Translated using Weblate (Persian), by @weblate
  - Translated using Weblate (German), by @weblate
- fix(i18n): Fix translation mishaps..., by @jovandeginste, in
  [#486](https://github.com/jovandeginste/workout-tracker/pull/486)
- fix(db): use bytes type for content fields, by @jovandeginste, in
  [#485](https://github.com/jovandeginste/workout-tracker/pull/485)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#484](https://github.com/jovandeginste/workout-tracker/pull/484)
  - Translated using Weblate (Russian), by @michal-stelmach
- fix(fit): skip invalid coordinates, by @jovandeginste, in
  [#483](https://github.com/jovandeginste/workout-tracker/pull/483)
- fix(i18n): Fix refactoring error, by @jovandeginste, in
  [#482](https://github.com/jovandeginste/workout-tracker/pull/482)
- Refactor translation keys, by @jovandeginste, in
  [#478](https://github.com/jovandeginste/workout-tracker/pull/478)
  - Convert all translation strings to keys, by @jovandeginste
  - refactor(translations): Remove unused sailboat translation, by
    @jovandeginste
  - refactor(translations): Refactor main element names, by @jovandeginste
  - refactor(translations): Refactor user profile content, by @jovandeginste
  - refactor(translations): Refactor units and menu items, by @jovandeginste
  - refactor: translations, by @jovandeginste
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#476](https://github.com/jovandeginste/workout-tracker/pull/476)
  - Translated using Weblate (Russian), by @sikmir
  - Translated using Weblate (Chinese (Simplified Han script))
  - Translated using Weblate (Dutch)
- chore(deps): bump golangci/golangci-lint-action from 6.5.0 to 6.5.1 in the all
  group, by @jovandeginste, in
  [#480](https://github.com/jovandeginste/workout-tracker/pull/480)
- chore(deps): bump github.com/golang-jwt/jwt/v5 from 5.2.1 to 5.2.2 in the
  go_modules group, by @jovandeginste, in
  [#481](https://github.com/jovandeginste/workout-tracker/pull/481)
- chore(test): Check if all workout types are defined in English, by
  @jovandeginste, in
  [#479](https://github.com/jovandeginste/workout-tracker/pull/479)
- fix(i18n): Re-set the user's requested language after authentication, by
  @jovandeginste, in
  [#477](https://github.com/jovandeginste/workout-tracker/pull/477)
- fix(i18n): Correct ellipsis in translations, by @jovandeginste, in
  [#475](https://github.com/jovandeginste/workout-tracker/pull/475)
- chore(translations): Refactor more translations to support pluralization, by
  @jovandeginste, in
  [#474](https://github.com/jovandeginste/workout-tracker/pull/474)
- Add more interpolation to translations, by @jovandeginste, in
  [#473](https://github.com/jovandeginste/workout-tracker/pull/473)
  - chore(context): Set context in a middleware, by @jovandeginste
  - Add more interpolation to translations, by @jovandeginste
- chore(translations): Use variable interpolation, by @jovandeginste, in
  [#472](https://github.com/jovandeginste/workout-tracker/pull/472)
- fix(translations): Fix alert / notification indentation, by @jovandeginste, in
  [#471](https://github.com/jovandeginste/workout-tracker/pull/471)
- chore(alerts): Restructure alerts and notification translation strings, by
  @jovandeginste, in
  [#470](https://github.com/jovandeginste/workout-tracker/pull/470)
  - Fix default print of error message, by @jovandeginste
  - Convert other language alerts and notifications, by @jovandeginste
  - chore(alerts): Restructure alerts and notification translation strings, by
    @jovandeginste
- fix(alerts): Store alerts in session manager, by @jovandeginste, in
  [#469](https://github.com/jovandeginste/workout-tracker/pull/469)
- chore(deps): Update all dependencies, by @jovandeginste, in
  [#468](https://github.com/jovandeginste/workout-tracker/pull/468)
- chore(simplify): Remove unused variables from the function, by @jovandeginste,
  in [#467](https://github.com/jovandeginste/workout-tracker/pull/467)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#465](https://github.com/jovandeginste/workout-tracker/pull/465)
  - Translated using Weblate (Chinese (Simplified Han script))
  - Translated using Weblate (Dutch)
- fix(json): Sanitize invalid JSON values from database, by @jovandeginste, in
  [#466](https://github.com/jovandeginste/workout-tracker/pull/466)
- chore(docs): Add resources to edit GPX files, by @jovandeginste, in
  [#464](https://github.com/jovandeginste/workout-tracker/pull/464)
- Update changelog, by @jovandeginste, in
  [#463](https://github.com/jovandeginste/workout-tracker/pull/463)
- feat(workouts): Allow uploading zip and ftb files, by @jovandeginste, in
  [#462](https://github.com/jovandeginste/workout-tracker/pull/462)
- fix(lint): Rename function consistent with conventions, by @jovandeginste, in
  [#461](https://github.com/jovandeginste/workout-tracker/pull/461)
- feat(zip): Add support for zip files, by @jovandeginste, in
  [#460](https://github.com/jovandeginste/workout-tracker/pull/460)
- Add support for FitoTrack backup files, by @jovandeginste, in
  [#459](https://github.com/jovandeginste/workout-tracker/pull/459)
  - feat(ftb): Add support for FitoTrack backup file, by @jovandeginste
  - chore(tests): Add tests for version, by @jovandeginste
  - feat(collections): Improve file / collection detection, implement FTB, by
    @jovandeginste
  - feat(push-ups): Change icon for push-ups, by @jovandeginste
  - feat(ftb): Add support for FitoTrack backup files, by @jovandeginste

## New Contributors

- @michal-stelmach made their first contribution

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.1.1...v2.2.0

## What's Changed in v2.1.1

- Translations update from Hosted Weblate, by @jovandeginste, in
  [#458](https://github.com/jovandeginste/workout-tracker/pull/458)
  - Translated using Weblate (Chinese (Simplified Han script))
- chore(deps): bump the all group with 4 updates, by @jovandeginste, in
  [#457](https://github.com/jovandeginste/workout-tracker/pull/457)
- Generate screenshots from separate database, by @jovandeginste, in
  [#456](https://github.com/jovandeginste/workout-tracker/pull/456)
- Update screenshot script to k6 v0.52+, by @jovandeginste, in
  [#455](https://github.com/jovandeginste/workout-tracker/pull/455)
- fix(profile): Remove name attribute from api_key input field, by
  @jovandeginste, in
  [#454](https://github.com/jovandeginste/workout-tracker/pull/454)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#453](https://github.com/jovandeginste/workout-tracker/pull/453)
  - Translated using Weblate (Dutch)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#451](https://github.com/jovandeginste/workout-tracker/pull/451)
  - Translated using Weblate (Chinese (Simplified Han script))
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#450](https://github.com/jovandeginste/workout-tracker/pull/450)
  - Translated using Weblate (Chinese (Simplified Han script))
  - Translated using Weblate (German)
  - Update Crowdin configuration file, by @jovandeginste
- fix(database): Set User in Workouts and Equipment, by @jovandeginste, in
  [#449](https://github.com/jovandeginste/workout-tracker/pull/449)
- Refactor(i18n): Rename Norwegian translation file, by @jovandeginste, in
  [#447](https://github.com/jovandeginste/workout-tracker/pull/447)
- fix(translations): Rename the file containing Simplified Chinese tran…, by
  @jovandeginste, in
  [#446](https://github.com/jovandeginste/workout-tracker/pull/446)
  - fix(translations): Rename the file containing Simplified Chinese
    translations, by @jovandeginste
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#445](https://github.com/jovandeginste/workout-tracker/pull/445)
  - Added translation using Weblate (Chinese (Simplified Han script))
- Add Simplified Chinese as a language, by @jovandeginste, in
  [#444](https://github.com/jovandeginste/workout-tracker/pull/444)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#443](https://github.com/jovandeginste/workout-tracker/pull/443)
  - Translated using Weblate (Finnish), by @Ricky-Tigg
- feat(cli): Add granular control over Fitbit data syncing, by @jovandeginste,
  in [#441](https://github.com/jovandeginste/workout-tracker/pull/441)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#438](https://github.com/jovandeginste/workout-tracker/pull/438)
  - Merge branch 'master' into weblate, by @jovandeginste
- chore(deps): bump golangci/golangci-lint-action from 6.3.2 to 6.5.0 in the all
  group, by @jovandeginste, in
  [#439](https://github.com/jovandeginste/workout-tracker/pull/439)
- chore(config): Remove nakedret override configuration, by @jovandeginste, in
  [#440](https://github.com/jovandeginste/workout-tracker/pull/440)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#437](https://github.com/jovandeginste/workout-tracker/pull/437)
  - Translated using Weblate (German), by @Atalanttore
- Update README and screenshots, by @jovandeginste, in
  [#436](https://github.com/jovandeginste/workout-tracker/pull/436)
- fix(Fitbit): Improve error handling from the Fitbit API, by @jovandeginste, in
  [#435](https://github.com/jovandeginste/workout-tracker/pull/435)
- feat(Fitbit): Sync recent activities from Fitbit, by @jovandeginste, in
  [#434](https://github.com/jovandeginste/workout-tracker/pull/434)
  - feat(database): Improve error returned to user, by @jovandeginste
  - feat(Fitbit): Sync recent activities from Fitbit, by @jovandeginste
  - Use Fitbit units, print activities, by @jovandeginste
- Update all dependencies, by @jovandeginste, in
  [#433](https://github.com/jovandeginste/workout-tracker/pull/433)
- fix(build): Improve Docker build process, by @jovandeginste, in
  [#432](https://github.com/jovandeginste/workout-tracker/pull/432)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#431](https://github.com/jovandeginste/workout-tracker/pull/431)
  - Translated using Weblate (Dutch)
- Fitbit sync cli, by @jovandeginste, in
  [#429](https://github.com/jovandeginste/workout-tracker/pull/429)
  - Implement the sync and update the README, by @jovandeginste
  - Restructure the code, by @jovandeginste
  - Add more information, by @jovandeginste
  - Add support for Fitbit activities, by @jovandeginste

## New Contributors

- @Ricky-Tigg made their first contribution

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.1.0...v2.1.1

## What's Changed in v2.1.0

- Update changelog, by @jovandeginste, in
  [#430](https://github.com/jovandeginste/workout-tracker/pull/430)
- Improve the measurement conversions and interface, by @jovandeginste, in
  [#428](https://github.com/jovandeginste/workout-tracker/pull/428)
  - Add parameter to choose number of measurements to show, by @jovandeginste
  - Improve the measurement conversions and interface, by @jovandeginste
- chore(deps): bump golangci/golangci-lint-action from 6.2.0 to 6.3.2 in the all
  group, by @jovandeginste, in
  [#426](https://github.com/jovandeginste/workout-tracker/pull/426)
- Add daily measurements, by @jovandeginste, in
  [#427](https://github.com/jovandeginste/workout-tracker/pull/427)
  - Calculate burned calories based on last recorded weight, by @jovandeginste
  - Add quick-edit button for daily measurements, by @jovandeginste
  - Add/fix unit conversions for height and weight, by @jovandeginste
  - Add forms and API to manage daily measurements, by @jovandeginste
  - Fix(build): Update TailwindCSS watch mode, by @jovandeginste
  - Remove dots from translation keys, by @jovandeginste
  - Move daily measurements to separate page, by @jovandeginste
- feat(api): Add endpoint to create manual workouts, by @jovandeginste, in
  [#425](https://github.com/jovandeginste/workout-tracker/pull/425)
- Bug fixes and debugging tools, by @jovandeginste, in
  [#424](https://github.com/jovandeginste/workout-tracker/pull/424)
  - Update the tests to reflect the improved distance calculations, by
    @jovandeginste
  - feat(database): Improve workout data handling and address calculation, by
    @jovandeginste
  - feat(cli): Add commands to parse and calculate workout files, by
    @jovandeginste
  - Finish live development environment, by @jovandeginste
- Ignore templ watch files, by @jovandeginste, in
  [#423](https://github.com/jovandeginste/workout-tracker/pull/423)
  - Update all dependencies, by @jovandeginste
  - Ignore templ watch files, by @jovandeginste
- Development improvements, by @jovandeginste, in
  [#422](https://github.com/jovandeginste/workout-tracker/pull/422)
  - feat(templ): Use live reloading in templ, by @jovandeginste
  - feat(css): Minimize generated css, by @jovandeginste
- fix(filter): Update the unscoped value for the `since` filter, by
  @jovandeginste, in
  [#420](https://github.com/jovandeginste/workout-tracker/pull/420)
  - chore(tailwind): Rebuilt css with new Tailwind version, by @jovandeginste
  - fix(filter): Update the unscoped value for the `since` filter, by
    @jovandeginste
- Bump all dependencies, by @jovandeginste, in
  [#419](https://github.com/jovandeginste/workout-tracker/pull/419)
- chore(deps): bump actions/setup-go from 5.2.0 to 5.3.0 in the all group, by
  @jovandeginste, in
  [#416](https://github.com/jovandeginste/workout-tracker/pull/416)
- chore(deps): bump the all group with 5 updates, by @jovandeginste, in
  [#418](https://github.com/jovandeginste/workout-tracker/pull/418)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#414](https://github.com/jovandeginste/workout-tracker/pull/414)
  - Translated using Weblate (German), by @Atalanttore
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#413](https://github.com/jovandeginste/workout-tracker/pull/413)
  - Translated using Weblate (German), by @Atalanttore
- fix(app): Fix redirect URLs after workout creation, by @jovandeginste, in
  [#415](https://github.com/jovandeginste/workout-tracker/pull/415)
- feat(import): Implement export and import CLI commands, by @jovandeginste, in
  [#410](https://github.com/jovandeginste/workout-tracker/pull/410)
- fix(database): Handle zero duration in workout average speed calculation, by
  @jovandeginste, in
  [#409](https://github.com/jovandeginste/workout-tracker/pull/409)
- chore(deps): bump golangci/golangci-lint-action from 6.1.1 to 6.2.0 in the all
  group, by @jovandeginste, in
  [#408](https://github.com/jovandeginste/workout-tracker/pull/408)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.0.3...v2.1.0

## What's Changed in v2.0.3

- Add generic diagnose command, by @jovandeginste, in
  [#407](https://github.com/jovandeginste/workout-tracker/pull/407)
  - Change all uints to uint64, by @jovandeginste
  - Add generic diagnose command, by @jovandeginste
- Add a debugger tool, by @jovandeginste, in
  [#405](https://github.com/jovandeginste/workout-tracker/pull/405)
- feat(database): Improve statistics query, by @jovandeginste, in
  [#404](https://github.com/jovandeginste/workout-tracker/pull/404)
- Refactor(build): Rename binary and restructure project, by @jovandeginste, in
  [#403](https://github.com/jovandeginste/workout-tracker/pull/403)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#400](https://github.com/jovandeginste/workout-tracker/pull/400)
  - Translated using Weblate (German)
- Finnish translations, by @jovandeginste, in
  [#398](https://github.com/jovandeginste/workout-tracker/pull/398)
  - Sort languages automatically, by @jovandeginste
  - Fix yaml syntax, by @jovandeginste
  - Create fi.yaml, by @tphakala
- Add route segment tests, by @jovandeginste, in
  [#397](https://github.com/jovandeginste/workout-tracker/pull/397)
- Add resources for route segments, by @jovandeginste, in
  [#396](https://github.com/jovandeginste/workout-tracker/pull/396)
- Update readme, by @jovandeginste, in
  [#395](https://github.com/jovandeginste/workout-tracker/pull/395)
  - Update screenshots, by @jovandeginste
  - Update the README, by @jovandeginste

## New Contributors

- @tphakala made their first contribution

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.0.2...v2.0.3

## What's Changed in v2.0.2

- Implement simple query caching, by @jovandeginste, in
  [#394](https://github.com/jovandeginste/workout-tracker/pull/394)
- Upgrade go.mod to v2, by @jovandeginste, in
  [#393](https://github.com/jovandeginste/workout-tracker/pull/393)
- Fix(gpx): Handle GPX files without track names, by @jovandeginste, in
  [#391](https://github.com/jovandeginste/workout-tracker/pull/391)
- refactor(converters): Improve name detection, by @jovandeginste, in
  [#390](https://github.com/jovandeginste/workout-tracker/pull/390)
- Refactor(views): Improve workout and route segment name display, by
  @jovandeginste, in
  [#389](https://github.com/jovandeginste/workout-tracker/pull/389)
- Refactor(template): Remove duplicate footer from statistics page, by
  @jovandeginste, in
  [#386](https://github.com/jovandeginste/workout-tracker/pull/386)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.0.1...v2.0.2

## What's Changed in v2.0.1

- Always show workout details in lists, by @jovandeginste, in
  [#385](https://github.com/jovandeginste/workout-tracker/pull/385)
- fix(user): Set context of user from request, by @jovandeginste, in
  [#384](https://github.com/jovandeginste/workout-tracker/pull/384)
- Improve the page options for scripts and stylesheets, by @jovandeginste, in
  [#382](https://github.com/jovandeginste/workout-tracker/pull/382)
- Convert the pages into a shared template, by @jovandeginste, in
  [#381](https://github.com/jovandeginste/workout-tracker/pull/381)
- Bump templates generated by templ, by @jovandeginste, in
  [#379](https://github.com/jovandeginste/workout-tracker/pull/379)
  - Convert floats using helper function, by @jovandeginste
  - Add helper function to convert any type to string, by @jovandeginste
  - Bump templ to v0.3, by @jovandeginste
- Add back a number of icons that went missing, by @jovandeginste, in
  [#378](https://github.com/jovandeginste/workout-tracker/pull/378)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v2.0.0...v2.0.1

## What's Changed in v2.0.0

- refactor: Improve error handling in equipment handlers, by @jovandeginste, in
  [#377](https://github.com/jovandeginste/workout-tracker/pull/377)
- Update changelog, by @jovandeginste, in
  [#376](https://github.com/jovandeginste/workout-tracker/pull/376)
- Fix a few more template errors, by @jovandeginste, in
  [#375](https://github.com/jovandeginste/workout-tracker/pull/375)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#373](https://github.com/jovandeginste/workout-tracker/pull/373)
  - Translated using Weblate (Dutch)
- Add more missing translations, by @jovandeginste, in
  [#374](https://github.com/jovandeginste/workout-tracker/pull/374)
  - Add helper for default value for selectable items, by @jovandeginste
  - Add more missing translations, by @jovandeginste
- Add all remaining missing translations, by @jovandeginste, in
  [#372](https://github.com/jovandeginste/workout-tracker/pull/372)
- More cleanups after templ + i18n switch, by @jovandeginste, in
  [#371](https://github.com/jovandeginste/workout-tracker/pull/371)
- Replace github.com/vorlif/spreak with github.com/sersh88/timeago, by
  @jovandeginste, in
  [#370](https://github.com/jovandeginste/workout-tracker/pull/370)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#368](https://github.com/jovandeginste/workout-tracker/pull/368)
  - Added translation using Weblate (Norwegian Bokmål), by @weblate
- Remove untranslated language files, by @jovandeginste, in
  [#369](https://github.com/jovandeginste/workout-tracker/pull/369)
- Switch i18n library to ctxi18n, by @jovandeginste, in
  [#367](https://github.com/jovandeginste/workout-tracker/pull/367)
- Fix the missing tailwind class generation, by @jovandeginste, in
  [#366](https://github.com/jovandeginste/workout-tracker/pull/366)
- Improve filters, by @jovandeginste, in
  [#365](https://github.com/jovandeginste/workout-tracker/pull/365)
  - Add back the missing translations, by @jovandeginste
  - Refactor(helpers): Improve OrderByOptions and OrderDirOptions functions, by
    @jovandeginste
- Remove html/template from markdown conversion, by @jovandeginste, in
  [#364](https://github.com/jovandeginste/workout-tracker/pull/364)
- Fix some more linting issues, by @jovandeginste, in
  [#363](https://github.com/jovandeginste/workout-tracker/pull/363)
- Update the swagger API docs, by @jovandeginste, in
  [#362](https://github.com/jovandeginste/workout-tracker/pull/362)
- Add tests for the API, by @jovandeginste, in
  [#360](https://github.com/jovandeginste/workout-tracker/pull/360)
- Fix workouts display at time 0, by @jovandeginste, in
  [#361](https://github.com/jovandeginste/workout-tracker/pull/361)
- chore(deps): bump the all group across 1 directory with 6 updates, by
  @jovandeginste, in
  [#358](https://github.com/jovandeginste/workout-tracker/pull/358)
- Further cleanup after switch to templ, by @jovandeginste, in
  [#359](https://github.com/jovandeginste/workout-tracker/pull/359)
  - Relocate partials to their respective package, by @jovandeginste
  - Further cleanup, by @jovandeginste
- Switch html/template to templ, by @jovandeginste, in
  [#357](https://github.com/jovandeginste/workout-tracker/pull/357)
  - Remove dead functions, by @jovandeginste
  - Fix remaining linting issues, by @jovandeginste
  - Fix all linting issues, by @jovandeginste
  - Fix all the tests, by @jovandeginste
  - Remove obsolete test, by @jovandeginste
  - Replace templ with go files where userful, by @jovandeginste
  - Remove the old templating engine code, by @jovandeginste
  - Convert the final html templates to templ, by @jovandeginste
  - Add final route segment templ, by @jovandeginste
  - Convert route segments to templ, by @jovandeginste
  - Remove old admin html templates, by @jovandeginste
  - Convert all equipment to templ, by @jovandeginste
  - Convert equipment list to templ, by @jovandeginste
  - Convert user editor to templ, by @jovandeginste
  - Convert admin root page to templ, by @jovandeginste
  - Convert user profile editor to templ, by @jovandeginste
  - Convert workout show to templ, by @jovandeginste
  - Convert workout list to templ, by @jovandeginste
  - Fix anonymous humanizer/translator, by @jovandeginste
  - Fix heatmap variables, by @jovandeginste
  - Convert statistics to templ, by @jovandeginste
  - Print details according to type, by @jovandeginste
  - Fix inconsistent naming, by @jovandeginste
  - Fix the profile calendar view, by @jovandeginste
  - Convert dashboard to templ, by @jovandeginste
  - Restructure the components into packages, by @jovandeginste
  - Let the IDE do the formatting, by @jovandeginste
  - Convert user sign-in form to templ, by @jovandeginste
  - Cleanup, add version update html, by @jovandeginste
  - Convert full heatmap to templ, by @jovandeginste
  - Add all parts for a full page to templ, by @jovandeginste
  - More learnings, by @jovandeginste
  - Trying to get more basics to work, by @jovandeginste
  - Switch from html/template to templ, by @jovandeginste
- A number of fixes, by @jovandeginste, in
  [#355](https://github.com/jovandeginste/workout-tracker/pull/355)
  - Fix the user auth flow for API endpoints, by @jovandeginste
  - Improve the workout tooltip on the heatmap, by @jovandeginste
  - Style(css): Increase default heatmap height, by @jovandeginste
  - fix(app): Correctly return error when parsing view templates, by
    @jovandeginste
- Style(css): Update notice colors, by @jovandeginste, in
  [#354](https://github.com/jovandeginste/workout-tracker/pull/354)
- Add markers per workout to the heatmap, by @jovandeginste, in
  [#353](https://github.com/jovandeginste/workout-tracker/pull/353)
  - Add workout details to heat map, by @jovandeginste
  - Add markers per workout to the heatmap, by @jovandeginste
- A bundle of fixes, by @jovandeginste, in
  [#352](https://github.com/jovandeginste/workout-tracker/pull/352)
  - Update extra metrics when adding workouts, by @jovandeginste
  - Collect extra metrics as separate field for quick lookups, by @jovandeginste
  - feat(workout): Add timezone support to manual workout creation, by
    @jovandeginste
- Draw all coordinates individually, by @jovandeginste, in
  [#351](https://github.com/jovandeginste/workout-tracker/pull/351)
  - Load the coordinates async, by @jovandeginste
  - Draw all coordinates individually, by @jovandeginste
- Add heat map of workouts, by @jovandeginste, in
  [#350](https://github.com/jovandeginste/workout-tracker/pull/350)
- feat(style): Add cursor pointer style and apply to filter summary, by
  @jovandeginste, in
  [#349](https://github.com/jovandeginste/workout-tracker/pull/349)
- chore(fit): Switch to different library for Garmin FIT, by @jovandeginste, in
  [#348](https://github.com/jovandeginste/workout-tracker/pull/348)
- feat(filter): Improved filter UI, by @jovandeginste, in
  [#347](https://github.com/jovandeginste/workout-tracker/pull/347)
- Parse and show workout timezone, by @jovandeginste, in
  [#346](https://github.com/jovandeginste/workout-tracker/pull/346)
- Fix timezone issues in workout statistics, by @jovandeginste, in
  [#345](https://github.com/jovandeginste/workout-tracker/pull/345)
- Fix struct alignment, by @jovandeginste, in
  [#344](https://github.com/jovandeginste/workout-tracker/pull/344)
  - feat(config): Improve configuration structure, by @jovandeginste
  - refactor(structs): Re-align structs, by @jovandeginste
  - docs: Add average speed and theme to docs, by @jovandeginste
- Add profile option to switch app theme, by @jovandeginste, in
  [#343](https://github.com/jovandeginste/workout-tracker/pull/343)
- Update changelog, by @jovandeginste, in
  [#342](https://github.com/jovandeginste/workout-tracker/pull/342)
- Fix the user lookup function for API calls, by @jovandeginste, in
  [#341](https://github.com/jovandeginste/workout-tracker/pull/341)
- chore(deps): bump golang.org/x/crypto from 0.27.0 to 0.31.0 in the go_modules
  group, by @jovandeginste, in
  [#336](https://github.com/jovandeginste/workout-tracker/pull/336)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#332](https://github.com/jovandeginste/workout-tracker/pull/332)
  - Translated using Weblate (German)
  - Translated using Weblate (Russian), by @sikmir
- chore(deps): bump actions/setup-go from 5.1.0 to 5.2.0 in the all group, by
  @jovandeginste, in
  [#339](https://github.com/jovandeginste/workout-tracker/pull/339)
- chore(deps): bump nanoid from 3.3.7 to 3.3.8 in the npm_and_yarn group across
  1 directory, by @jovandeginste, in
  [#337](https://github.com/jovandeginste/workout-tracker/pull/337)
- chore(deps): bump the all group across 1 directory with 5 updates, by
  @jovandeginste, in
  [#333](https://github.com/jovandeginste/workout-tracker/pull/333)
- chore(deps): update github.com/galeone/tcx, by @jovandeginste, in
  [#340](https://github.com/jovandeginste/workout-tracker/pull/340)
- feat(app): Add workout filtering and sorting, by @jovandeginste, in
  [#331](https://github.com/jovandeginste/workout-tracker/pull/331)
  - fix(app): Handle errors in workout filters, by @jovandeginste
  - feat(app): Add workout filtering and sorting, by @jovandeginste
- Style(css): Remove unused material icons link, by @jovandeginste, in
  [#328](https://github.com/jovandeginste/workout-tracker/pull/328)
- feat(database): Add pre-migration cleanup actions, by @jovandeginste, in
  [#327](https://github.com/jovandeginste/workout-tracker/pull/327)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#325](https://github.com/jovandeginste/workout-tracker/pull/325)
  - Translated using Weblate (German)
- Fix database constraints and improve data matching, by @jovandeginste, in
  [#326](https://github.com/jovandeginste/workout-tracker/pull/326)
  - Add docs about LastID, remember DeletedAt, by @jovandeginste
  - feat: add TotalRepetitions() method to Workout, by @jovandeginste
  - fix: admin: Handle user not found error, by @jovandeginste
- Dispatch all data functions used in the views, by @jovandeginste, in
  [#324](https://github.com/jovandeginste/workout-tracker/pull/324)
- feat(middleware): Validate user on all endpoints, by @jovandeginste, in
  [#323](https://github.com/jovandeginste/workout-tracker/pull/323)
- chore(deps): bump the all group across 1 directory with 2 updates, by
  @jovandeginste, in
  [#319](https://github.com/jovandeginste/workout-tracker/pull/319)
- chore(deps): bump the all group with 4 updates, by @jovandeginste, in
  [#312](https://github.com/jovandeginste/workout-tracker/pull/312)
- fix(importer): Remove Filename field reset, by @jovandeginste, in
  [#311](https://github.com/jovandeginste/workout-tracker/pull/311)
- Add postgres docker-compose file, by @jovandeginste, in
  [#308](https://github.com/jovandeginste/workout-tracker/pull/308)
  - Apply prettier changes, by @woernsn
  - Use postgres.env for docker-compose, by @woernsn
  - Add trailing new line in docker-compose.postgres.yaml, by @woernsn
  - Add postgres docker-compose file, by @woernsn
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#310](https://github.com/jovandeginste/workout-tracker/pull/310)
  - Translated using Weblate (German)
- fix: Use default file name "workout.gpx", by @jovandeginste, in
  [#309](https://github.com/jovandeginste/workout-tracker/pull/309)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#306](https://github.com/jovandeginste/workout-tracker/pull/306)
  - Translated using Weblate (Russian), by @sikmir
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#305](https://github.com/jovandeginste/workout-tracker/pull/305)
  - Translated using Weblate (Russian), by @sikmir
- Fix Russian translation file, by @jovandeginste, in
  [#304](https://github.com/jovandeginste/workout-tracker/pull/304)
  - Translated using Weblate (Russian), by @sikmir
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#302](https://github.com/jovandeginste/workout-tracker/pull/302)
  - Translated using Weblate (Russian), by @sikmir
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#303](https://github.com/jovandeginste/workout-tracker/pull/303)
  - Translated using Weblate (Russian), by @sikmir
- feat: Add Russian translation, by @jovandeginste, in
  [#301](https://github.com/jovandeginste/workout-tracker/pull/301)
- feat: add support for e-cycling, by @jovandeginste, in
  [#300](https://github.com/jovandeginste/workout-tracker/pull/300)
- Switch icon library from fontawesome to iconify, by @jovandeginste, in
  [#299](https://github.com/jovandeginste/workout-tracker/pull/299)
  - feat: Update route segment address based on track center, by @jovandeginste
  - Switch icon library from fontawesome to iconify, by @jovandeginste
- feat: Show elevation of route segment instead of speed, by @jovandeginste, in
  [#297](https://github.com/jovandeginste/workout-tracker/pull/297)
- feat: add workout sharing functionality, by @jovandeginste, in
  [#286](https://github.com/jovandeginste/workout-tracker/pull/286)
- chore(deps): bump the all group with 2 updates, by @jovandeginste, in
  [#292](https://github.com/jovandeginste/workout-tracker/pull/292)
- Update changelog, by @jovandeginste, in
  [#296](https://github.com/jovandeginste/workout-tracker/pull/296)
- fix: show min/mi value instead of min/km when using imperial units, by
  @jovandeginste, in
  [#295](https://github.com/jovandeginste/workout-tracker/pull/295)
- use map for icons, by @jovandeginste, in
  [#291](https://github.com/jovandeginste/workout-tracker/pull/291)
  - Add full comment, by @jovandeginste
  - add comment, by @Monirzadeh
  - combine maps, by @Monirzadeh
  - use gofumpt formater, by @Monirzadeh
  - use map for icons, by @Monirzadeh
- add golangci-lint, by @jovandeginste, in
  [#284](https://github.com/jovandeginste/workout-tracker/pull/284)
  - fix golangci-lint stylecheck, by @Monirzadeh
  - exportloopref deprecated replace with copyloopvar, by @Monirzadeh
  - done on new PR, by @Monirzadeh
  - add golangci-lint, by @Monirzadeh
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#290](https://github.com/jovandeginste/workout-tracker/pull/290)
  - Translated using Weblate (French), by @Leiasticot
- fix: wrong usage of Param for swagger, by @jovandeginste, in
  [#289](https://github.com/jovandeginste/workout-tracker/pull/289)
  - fix wrong usage of Param, by @Monirzadeh
- chore(deps): bump the all group with 6 updates, by @jovandeginste, in
  [#288](https://github.com/jovandeginste/workout-tracker/pull/288)
- chore(deps): bump docker/build-push-action from 5 to 6 in the all group, by
  @jovandeginste, in
  [#287](https://github.com/jovandeginste/workout-tracker/pull/287)
- add dependabot to take care of dependency update, by @jovandeginste, in
  [#285](https://github.com/jovandeginste/workout-tracker/pull/285)
  - add dependabot to take care of dependency update, by @Monirzadeh
- chore: Move the route handlers to their own files, by @jovandeginste, in
  [#283](https://github.com/jovandeginste/workout-tracker/pull/283)
- feat: Delay expensive workout actions to background routine, by
  @jovandeginste, in
  [#282](https://github.com/jovandeginste/workout-tracker/pull/282)
  - feat: Delay address reverse lookup for new workouts, by @jovandeginste
  - feat: Delay route segment matching, by @jovandeginste
- docs: Add a link to the Matrix chatroom, by @jovandeginste, in
  [#281](https://github.com/jovandeginste/workout-tracker/pull/281)
- feat: Add Matrix chat badge, by @jovandeginste, in
  [#279](https://github.com/jovandeginste/workout-tracker/pull/279)
- fix: place closing div of map in the right spot, by @jovandeginste, in
  [#276](https://github.com/jovandeginste/workout-tracker/pull/276)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#275](https://github.com/jovandeginste/workout-tracker/pull/275)
  - Translated using Weblate (Dutch)
  - Translated using Weblate (Persian)
- feat: Add map full screen toggle and aerial map option, by @jovandeginste, in
  [#274](https://github.com/jovandeginste/workout-tracker/pull/274)
  - feat: Add aerial map option, by @jovandeginste
  - feat: Add map full screen toggle, by @jovandeginste
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#271](https://github.com/jovandeginste/workout-tracker/pull/271)
  - Translated using Weblate (Dutch)
- fix: error saving route segment after matching, by @jovandeginste, in
  [#272](https://github.com/jovandeginste/workout-tracker/pull/272)
  - fix: error saving route segment after matching, by @pixelspark
- feat: Add translation strings for calorie burn estimation, by @jovandeginste,
  in [#270](https://github.com/jovandeginste/workout-tracker/pull/270)
- feat: add Persian language support, by @jovandeginste, in
  [#269](https://github.com/jovandeginste/workout-tracker/pull/269)
- feat: Add calorie calculation and display, by @jovandeginste, in
  [#268](https://github.com/jovandeginste/workout-tracker/pull/268)
- feat: add prettier configuration, by @jovandeginste, in
  [#266](https://github.com/jovandeginste/workout-tracker/pull/266)
- feat: Add donation section to README, by @jovandeginste, in
  [#265](https://github.com/jovandeginste/workout-tracker/pull/265)
- Remove location from dashboard tiles, cosmetic improvements, by
  @jovandeginste, in
  [#258](https://github.com/jovandeginste/workout-tracker/pull/258)
  - ui: make the details fixed width in the workout list, by @jovandeginste
  - Remove location from dashboard tiles, cosmetic improvements, by
    @jovandeginste
- feat: add golangci-lint configuration, by @jovandeginste, in
  [#264](https://github.com/jovandeginste/workout-tracker/pull/264)
- fix: do not show zero heart rate in chart, by @jovandeginste, in
  [#263](https://github.com/jovandeginste/workout-tracker/pull/263)
  - fix: do not show zero heart rate in chart, by @pixelspark
- Feature/batch matching, by @jovandeginste, in
  [#262](https://github.com/jovandeginste/workout-tracker/pull/262)
  - fix: typo and lint, by @pixelspark
  - fix: take a batch of 10 each time the worker runs in updateRouteSegments, by
    @pixelspark
  - perf: do route segment matching in batches, by @pixelspark
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#244](https://github.com/jovandeginste/workout-tracker/pull/244)
  - Translated using Weblate (Dutch)
- Show tempo for running (speed for others), by @jovandeginste, in
  [#254](https://github.com/jovandeginste/workout-tracker/pull/254)
  - Fix some (new) linting errors, by @jovandeginste
  - Switch more spans to abbrs when using titles, by @jovandeginste
  - Add speed vs tempo via hover information, by @jovandeginste
  - Show tempo for running (speed for others), by @jovandeginste
- Remove a single translation that is almost identical, by @jovandeginste, in
  [#255](https://github.com/jovandeginste/workout-tracker/pull/255)
- Split dependency installation in dev vs build, by @jovandeginste, in
  [#253](https://github.com/jovandeginste/workout-tracker/pull/253)
- chore(deps): bump micromatch from 4.0.7 to 4.0.8 in the npm_and_yarn group
  across 1 directory, by @jovandeginste, in
  [#249](https://github.com/jovandeginste/workout-tracker/pull/249)
- Add route segments, by @jovandeginste, in
  [#234](https://github.com/jovandeginste/workout-tracker/pull/234)
  - Show filename with other details, by @jovandeginste
  - Update route segments in the background, by @jovandeginste
  - Add web interface to create route segment from workout, by @jovandeginste
  - Add translatable strings, by @jovandeginste
  - Find matching route segments when adding or refreshing a workout, by
    @jovandeginste
  - Sort matching route segments, by @jovandeginste
  - Add database model for matches, by @jovandeginste
  - Add direction, circular and simplify to route segments, by @jovandeginste
  - Add support for circular segments, by @jovandeginste
  - Add translation strings, by @jovandeginste
  - Add code to calculate all matches for a route segment, by @jovandeginste
  - Add basic route segment REST routes and operations, by @jovandeginste
  - Cleanup translation Make targets, by @jovandeginste
- fix: add prettier and air dependencies, by @jovandeginste, in
  [#248](https://github.com/jovandeginste/workout-tracker/pull/248)
  - fix: add prettier and air dependencies, by @pixelspark
- fix: actually fix the English translation now, by @jovandeginste, in
  [#247](https://github.com/jovandeginste/workout-tracker/pull/247)
- fix: use English plural form, by @jovandeginste, in
  [#246](https://github.com/jovandeginste/workout-tracker/pull/246)
- feat: add Indonesian language, by @jovandeginste, in
  [#245](https://github.com/jovandeginste/workout-tracker/pull/245)
- fix: update default workout types when editing equipment, by @jovandeginste,
  in [#243](https://github.com/jovandeginste/workout-tracker/pull/243)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#241](https://github.com/jovandeginste/workout-tracker/pull/241)
  - Translated using Weblate (German), by @Atalanttore
- feat: Accept API query parameters for workout import, by @jovandeginste, in
  [#237](https://github.com/jovandeginste/workout-tracker/pull/237)
- Only keep the basename when storing the filename, by @jovandeginste, in
  [#235](https://github.com/jovandeginste/workout-tracker/pull/235)

## New Contributors

- @weblate made their first contribution
- @dependabot[bot] made their first contribution
- @sikmir made their first contribution
- @woernsn made their first contribution
- @Monirzadeh made their first contribution
- @Leiasticot made their first contribution
- @Atalanttore made their first contribution

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v1.18.1...v2.0.0

## What's Changed in v1.18.1

- fix: add function to get filename of workout, by @jovandeginste, in
  [#233](https://github.com/jovandeginste/workout-tracker/pull/233)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v1.18.0...v1.18.1

## What's Changed in v1.18.0

- chore: remove legacy attributes, by @jovandeginste, in
  [#232](https://github.com/jovandeginste/workout-tracker/pull/232)
- fix: updated README.md with correct badge links, by @jovandeginste, in
  [#231](https://github.com/jovandeginste/workout-tracker/pull/231)
- chore: update all dependencies, by @jovandeginste, in
  [#230](https://github.com/jovandeginste/workout-tracker/pull/230)
  - ci: improve go dependency updates, by @jovandeginste
- docs: add more badges and direct link to swagger spec editor, by
  @jovandeginste, in
  [#229](https://github.com/jovandeginste/workout-tracker/pull/229)
- Create FUNDING.yml, by @jovandeginste, in
  [#228](https://github.com/jovandeginste/workout-tracker/pull/228)
- docs: add generic upload API endpoint usage documentation, by @jovandeginste,
  in [#227](https://github.com/jovandeginste/workout-tracker/pull/227)
- feat: refactor workouts handlers to use HasFile method instead of nil…, by
  @jovandeginste, in
  [#224](https://github.com/jovandeginste/workout-tracker/pull/224)
  - feat: refactor workouts handlers to use HasFile method instead of nil
    checks, by @jovandeginste
- refactor: improve API button style and behavior, by @jovandeginste, in
  [#223](https://github.com/jovandeginste/workout-tracker/pull/223)
- fix: calculate rate limit time remaining, by @jovandeginste, in
  [#222](https://github.com/jovandeginste/workout-tracker/pull/222)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v1.17.1...v1.18.0

## What's Changed in v1.17.1

- Update changelog, by @jovandeginste, in
  [#221](https://github.com/jovandeginste/workout-tracker/pull/221)
- Translations update from Hosted Weblate, by @jovandeginste, in
  [#220](https://github.com/jovandeginste/workout-tracker/pull/220)
  - Translated using Weblate (Dutch)
- Fix the input files and configuration for better Weblate integration, by
  @jovandeginste, in
  [#219](https://github.com/jovandeginste/workout-tracker/pull/219)
  - fix: remove auto-added strings, by @jovandeginste
  - fix: add new translation strings, by @jovandeginste
- fix: support editing workouts using Imperial units, by @jovandeginste, in
  [#218](https://github.com/jovandeginste/workout-tracker/pull/218)
- fix: add version notice styles and template, by @jovandeginste, in
  [#216](https://github.com/jovandeginste/workout-tracker/pull/216)
  - fix: add version notice styles and template, by @invalid-email-address
  - feat: ignore Aider project files and outputs, by @invalid-email-address
- Show a message per user when the application was updated, by @jovandeginste,
  in [#215](https://github.com/jovandeginste/workout-tracker/pull/215)
- Add direct link to changelog in the footer, by @jovandeginste, in
  [#214](https://github.com/jovandeginste/workout-tracker/pull/214)

## New Contributors

- @invalid-email-address made their first contribution

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v1.17.0...v1.17.1

## What's Changed in v1.17.0

- Exclude some commits from the changelog, by @jovandeginste, in
  [#213](https://github.com/jovandeginste/workout-tracker/pull/213)
  - Update all screenshots, by @jovandeginste
  - Exclude some commits from the changelog, by @jovandeginste
- Automate changelog commit (and exclude changelog updates from changelog), by
  @jovandeginste, in
  [#212](https://github.com/jovandeginste/workout-tracker/pull/212)
- Update changelog, by @jovandeginste, in
  [#211](https://github.com/jovandeginste/workout-tracker/pull/211)
- Allow partial location, by @jovandeginste, in
  [#210](https://github.com/jovandeginste/workout-tracker/pull/210)
- Improve input of location for manual workouts, by @jovandeginste, in
  [#209](https://github.com/jovandeginste/workout-tracker/pull/209)
  - Allow any workout to have a location, by @jovandeginste
  - Use the new Address function on Workout, by @jovandeginste
  - Update Address when entering full (valid) location, by @jovandeginste
  - Perform lookups through nominatim when manually setting location, by
    @jovandeginste
- Add support to update manually added workouts, by @jovandeginste, in
  [#208](https://github.com/jovandeginste/workout-tracker/pull/208)
  - Update all metadata, by @jovandeginste
  - Add support for custom locations, by @jovandeginste
  - Add support to update manually added workouts, by @jovandeginste
  - Add values of workout if they are not empty, by @jovandeginste
  - Add sprig for extra template functions, by @jovandeginste
  - Replace the code to set workout details with a function, by @jovandeginste
  - Add Weight function to retrieve the weight of a workout, by @jovandeginste
  - Correct button text to "Update equipment", by @jovandeginste
- Update meta-information and add extra Weblate link, by @jovandeginste, in
  [#207](https://github.com/jovandeginste/workout-tracker/pull/207)
  - Add extra link to Weblate for translations, by @jovandeginste
  - Update all meta-information (screenshots, changelog, swagger), by
    @jovandeginste
- Add a changelog system and the changelog, by @jovandeginste, in
  [#204](https://github.com/jovandeginste/workout-tracker/pull/204)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v1.16.5...v1.17.0

## What's Changed in v1.16.5

- Skip updates for non-GPX based workouts, by @jovandeginste, in
  [#203](https://github.com/jovandeginste/workout-tracker/pull/203)
- Add more ranges, by @jovandeginste, in
  [#201](https://github.com/jovandeginste/workout-tracker/pull/201)
  - Add labels to the statistics update form, by @jovandeginste
  - Add more ranges, by @jovandeginste
- Add options to change the range and bucket size of statistics, by
  @jovandeginste, in
  [#200](https://github.com/jovandeginste/workout-tracker/pull/200)
- Add some basic way to show custom statistic ranges, by @jovandeginste, in
  [#199](https://github.com/jovandeginste/workout-tracker/pull/199)
- Add Norwegian as a language in the app, by @jovandeginste, in
  [#198](https://github.com/jovandeginste/workout-tracker/pull/198)
- Create nb_NO.json, by @jovandeginste, in
  [#197](https://github.com/jovandeginste/workout-tracker/pull/197)
- Parse extention nodes and standardize extra metric names, by @jovandeginste,
  in [#196](https://github.com/jovandeginste/workout-tracker/pull/196)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v1.16.4...v1.16.5

## What's Changed in v1.16.4

- Translations update from Hosted Weblate, by @jovandeginste, in
  [#194](https://github.com/jovandeginste/workout-tracker/pull/194)
  - Translated using Weblate (Dutch)
- Show what other metrics are contained in the workout, by @jovandeginste, in
  [#195](https://github.com/jovandeginste/workout-tracker/pull/195)
  - Update translation strings, by @jovandeginste
  - Restructure the icon switch case, by @jovandeginste
  - Show what other metrics are contained in the workout, by @jovandeginste
- Add Italian to the list of automatically-updated translations, by
  @jovandeginste, in
  [#193](https://github.com/jovandeginste/workout-tracker/pull/193)
- Explicitly show if no equipment was used, by @jovandeginste, in
  [#192](https://github.com/jovandeginste/workout-tracker/pull/192)
  - Format messages.json with prettier, by @jovandeginste
  - Explicitly show if no equipment was used, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v1.16.3...v1.16.4

## What's Changed in v1.16.3

- Don't ask for location when adding workout without location, by
  @jovandeginste, in
  [#191](https://github.com/jovandeginste/workout-tracker/pull/191)
- Set Creator (source) when adding workout via web ui, by @jovandeginste, in
  [#190](https://github.com/jovandeginste/workout-tracker/pull/190)
- Don't show missing location when not location based, by @jovandeginste, in
  [#189](https://github.com/jovandeginste/workout-tracker/pull/189)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v1.16.2...v1.16.3

## What's Changed in v1.16.2

- Improve the list of workout details, to show non-GPX-based workout de…, by
  @jovandeginste, in
  [#188](https://github.com/jovandeginste/workout-tracker/pull/188)
  - Improve the list of workout details, to show non-GPX-based workout details,
    by @jovandeginste
- Remove dependency on sorttable, by @jovandeginste, in
  [#187](https://github.com/jovandeginste/workout-tracker/pull/187)
- Add weight-based workout icons, by @jovandeginste, in
  [#186](https://github.com/jovandeginste/workout-tracker/pull/186)
- Add generic "import" endpoint to API, by @jovandeginste, in
  [#185](https://github.com/jovandeginste/workout-tracker/pull/185)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v1.16.1...v1.16.2

## What's Changed in v1.16.1

- Translations update from Hosted Weblate, by @jovandeginste, in
  [#182](https://github.com/jovandeginste/workout-tracker/pull/182)
  - Translated using Weblate (German)
- Translated using Weblate (Italian), by @jovandeginste, in
  [#181](https://github.com/jovandeginste/workout-tracker/pull/181)
- Translated using Weblate (French), by @jovandeginste, in
  [#180](https://github.com/jovandeginste/workout-tracker/pull/180)
- Add online translation notes and badges, by @jovandeginste, in
  [#179](https://github.com/jovandeginste/workout-tracker/pull/179)
  - Switch tabwidth in translations to 4 spaces, by @jovandeginste
  - Add link to online translation page, by @jovandeginste
  - Add badges, by @jovandeginste
  - Translated using Weblate (Dutch)

## New Contributors

- @ made their first contribution

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v1.16.0...v1.16.1

## What's Changed in v1.16.0

- New language: Italian, by @jovandeginste, in
  [#176](https://github.com/jovandeginste/workout-tracker/pull/176)
  - Update de.json, by @lukasitaly
  - Update it.json, by @lukasitaly
  - Create it.json, by @lukasitaly
- Add more terms (with custom workouts) and the Dutch translations, by
  @jovandeginste, in
  [#177](https://github.com/jovandeginste/workout-tracker/pull/177)
  - Update js dependencies, by @jovandeginste
- Add other types of workouts without location, by @jovandeginste, in
  [#174](https://github.com/jovandeginste/workout-tracker/pull/174)
- Convert screenshots to English, by @jovandeginste, in
  [#172](https://github.com/jovandeginste/workout-tracker/pull/172)

## New Contributors

- @lukasitaly made their first contribution

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v1.15.2...v1.16.0

## What's Changed in v1.15.2

- Fix disabling options in profile settings, by @jovandeginste, in
  [#171](https://github.com/jovandeginste/workout-tracker/pull/171)
- Updated German Translation, by @jovandeginste, in
  [#170](https://github.com/jovandeginste/workout-tracker/pull/170)
  - Updated German Translation, by @dabenzel

## New Contributors

- @dabenzel made their first contribution

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.15.1...v1.15.2

## What's Changed in v0.15.1

- Add hiking as a workout type, by @jovandeginste, in
  [#169](https://github.com/jovandeginste/workout-tracker/pull/169)
- Use our own reverse geocoding library, by @jovandeginste, in
  [#168](https://github.com/jovandeginste/workout-tracker/pull/168)
- Add even more debug output to reverse geocoding, by @jovandeginste, in
  [#165](https://github.com/jovandeginste/workout-tracker/pull/165)
- Retry geocoding request to openstreetmap, by @jovandeginste, in
  [#164](https://github.com/jovandeginste/workout-tracker/pull/164)
- Fix the layout of the equipment details, by @jovandeginste, in
  [#163](https://github.com/jovandeginste/workout-tracker/pull/163)
- Update screenshots, by @jovandeginste, in
  [#162](https://github.com/jovandeginste/workout-tracker/pull/162)
- Add equipment (or gear), by @jovandeginste, in
  [#161](https://github.com/jovandeginste/workout-tracker/pull/161)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.15.0...v0.15.1

## What's Changed in v0.15.0

- Fix the build time in Docker, by @jovandeginste, in
  [#159](https://github.com/jovandeginste/workout-tracker/pull/159)
- Convert leaflet controls & tooltip to dark scheme, by @jovandeginste, in
  [#158](https://github.com/jovandeginste/workout-tracker/pull/158)
- Feature/speed map, by @jovandeginste, in
  [#156](https://github.com/jovandeginste/workout-tracker/pull/156)
  - fix: copy over leaflet images, by @pixelspark
  - fix: stop prettier from complaining, by @pixelspark
  - feat: add option to show either elevation or speed on the map. Also tweak
    the colors a bit, by @pixelspark
- Fix/dark map colors, by @jovandeginste, in
  [#155](https://github.com/jovandeginste/workout-tracker/pull/155)
  - fix: make dark map completely monochrome for better discernability of the
    route, by @pixelspark
- fix: call date in a different way from the Makefile to fix build error on
  macOS, by @jovandeginste, in
  [#154](https://github.com/jovandeginste/workout-tracker/pull/154)
  - fix: call date in a different way from the Makefile to fix build error on
    macOS, by @pixelspark
- Move the time paused together with the total time, by @jovandeginste, in
  [#150](https://github.com/jovandeginste/workout-tracker/pull/150)
- Update all go dependencies, by @jovandeginste, in
  [#149](https://github.com/jovandeginste/workout-tracker/pull/149)
- Check for more location options, by @jovandeginste, in
  [#148](https://github.com/jovandeginste/workout-tracker/pull/148)
- Add more metrics to workout graph, by @jovandeginste, in
  [#147](https://github.com/jovandeginste/workout-tracker/pull/147)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.14.3...v0.15.0

## What's Changed in v0.14.3

- Improve the creation of a user profile, by @jovandeginste, in
  [#144](https://github.com/jovandeginste/workout-tracker/pull/144)
- Update fr.json, by @jovandeginste, in
  [#142](https://github.com/jovandeginste/workout-tracker/pull/142)
  - Update fr.json, by @s0rau
- Improve docs for Docker, add non-root explanation, by @jovandeginste, in
  [#138](https://github.com/jovandeginste/workout-tracker/pull/138)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.14.2...v0.14.3

## What's Changed in v0.14.2

- Add French language code, by @jovandeginste, in
  [#133](https://github.com/jovandeginste/workout-tracker/pull/133)
- Create fr.json, by @jovandeginste, in
  [#132](https://github.com/jovandeginste/workout-tracker/pull/132)
  - Merge pull request #1 from DavidHenryThoreau/DavidHenryThoreau-fr-translate,
    by @s0rau
  - Create fr.json, by @s0rau

## New Contributors

- @s0rau made their first contribution

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.14.1...v0.14.2

## What's Changed in v0.14.1

- Add per-user option to display full dates instead of relative dates, by
  @jovandeginste, in
  [#131](https://github.com/jovandeginste/workout-tracker/pull/131)
  - Be more intelligent when detecting workouts to migrate, by @jovandeginste
  - Improve the README, fix json after auto-updating, by @jovandeginste
  - Add per-user option to display full dates instead of relative dates, by
    @jovandeginste
- Automatically use most popular workout in totals, by @jovandeginste, in
  [#130](https://github.com/jovandeginste/workout-tracker/pull/130)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.14.0...v0.14.1

## What's Changed in v0.14.0

- Replace chart.js with apexcharts, by @jovandeginste, in
  [#128](https://github.com/jovandeginste/workout-tracker/pull/128)
- workout type golfing added, by @jovandeginste, in
  [#126](https://github.com/jovandeginste/workout-tracker/pull/126)
  - fix formatting issues, by @bbbutch
  - tailwind updated css, by @bbbutch
  - added to messages and generated translations, by @bbbutch
  - fixed german translations, by @bbbutch
  - workout type golfing added, by @bbbutch
- Update npm packages, by @jovandeginste, in
  [#125](https://github.com/jovandeginste/workout-tracker/pull/125)
- added german translations, by @jovandeginste, in
  [#124](https://github.com/jovandeginste/workout-tracker/pull/124)
  - added german translations, by @bbbutch

## New Contributors

- @bbbutch made their first contribution

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.13.4...v0.14.0

## What's Changed in v0.13.4

- Make the whole pill containing the username clickable, by @jovandeginste, in
  [#123](https://github.com/jovandeginste/workout-tracker/pull/123)
- Show the totals/records for the selected user, by @jovandeginste, in
  [#122](https://github.com/jovandeginste/workout-tracker/pull/122)
- Fix the graph async in the workout statistics, by @jovandeginste, in
  [#121](https://github.com/jovandeginste/workout-tracker/pull/121)
- Detect workouts without any GPS points, by @jovandeginste, in
  [#119](https://github.com/jovandeginste/workout-tracker/pull/119)
- Allow admins to manage some application-wide settings, by @jovandeginste, in
  [#117](https://github.com/jovandeginste/workout-tracker/pull/117)
- Add support for submitting workouts via API, by @jovandeginste, in
  [#116](https://github.com/jovandeginste/workout-tracker/pull/116)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.13.3...v0.13.4

## What's Changed in v0.13.3

- Improve responsive design of workout breakdown, by @jovandeginste, in
  [#115](https://github.com/jovandeginste/workout-tracker/pull/115)
- Add details to the stats markers, by @jovandeginste, in
  [#114](https://github.com/jovandeginste/workout-tracker/pull/114)
- Bump all go dependencies, by @jovandeginste, in
  [#112](https://github.com/jovandeginste/workout-tracker/pull/112)
- Remove the "x" from the tooltip, by @jovandeginste, in
  [#113](https://github.com/jovandeginste/workout-tracker/pull/113)
- Add more information to workout stats, by @jovandeginste, in
  [#111](https://github.com/jovandeginste/workout-tracker/pull/111)
- feat: Disable animations in map and graphs and disable screenshot ani…, by
  @jovandeginste, in
  [#110](https://github.com/jovandeginste/workout-tracker/pull/110)
  - feat: Disable animations in map and graphs and disable screenshot
    animations, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.13.2...v0.13.3

## What's Changed in v0.13.2

- Add "Garmin" to the list of correct altitude creators, by @jovandeginste, in
  [#109](https://github.com/jovandeginste/workout-tracker/pull/109)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.13.1...v0.13.2

## What's Changed in v0.13.1

- Improve support for fit-files, by @jovandeginste, in
  [#108](https://github.com/jovandeginste/workout-tracker/pull/108)
- Add code to auto-generate screenshots, by @jovandeginste, in
  [#107](https://github.com/jovandeginste/workout-tracker/pull/107)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.13.0...v0.13.1

## What's Changed in v0.13.0

- Ensure a user can not have two workouts with the same time, by @jovandeginste,
  in [#103](https://github.com/jovandeginste/workout-tracker/pull/103)
- Add support for TCX files, by @jovandeginste, in
  [#99](https://github.com/jovandeginste/workout-tracker/pull/99)
- Add swagger docs to document the API, by @jovandeginste, in
  [#105](https://github.com/jovandeginste/workout-tracker/pull/105)
- Show the max average speed when showing records, by @jovandeginste, in
  [#104](https://github.com/jovandeginste/workout-tracker/pull/104)
- Add postgresql support, by @jovandeginste, in
  [#92](https://github.com/jovandeginste/workout-tracker/pull/92)
  - sql dialect constant, by @icewind1991
  - rework record queries, by @icewind1991
  - rework db-specific query logic, by @icewind1991
  - fix statistics bucketing for postgresql, by @icewind1991
  - fix statistics query for postgresql, by @icewind1991
  - fix default value, by @icewind1991
  - switch from mediumtext to text, by @icewind1991
  - update vendor packages, by @icewind1991
  - add postgres support, by @icewind1991
- Ensure the workout-mapdata relation is a 1-1 mapping, by @jovandeginste, in
  [#102](https://github.com/jovandeginste/workout-tracker/pull/102)
- Calculate average of averages for statistics, by @jovandeginste, in
  [#101](https://github.com/jovandeginste/workout-tracker/pull/101)

## New Contributors

- @icewind1991 made their first contribution

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.12.3...v0.13.0

## What's Changed in v0.12.3

- Prepare code for showing different statistic ranges, by @jovandeginste, in
  [#97](https://github.com/jovandeginste/workout-tracker/pull/97)
- Switch the timestamp detection in a GPX file, by @jovandeginste, in
  [#96](https://github.com/jovandeginste/workout-tracker/pull/96)
- Fix download of workouts, by @jovandeginste, in
  [#95](https://github.com/jovandeginste/workout-tracker/pull/95)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.12.2...v0.12.3

## What's Changed in v0.12.2

- Several fixups in one PR, by @jovandeginste, in
  [#91](https://github.com/jovandeginste/workout-tracker/pull/91)
  - Add more bucket sizes and report the bucket format in the response, by
    @jovandeginste
  - Remove unused code and data, by @jovandeginste
  - Normalize lat & long degrees before calculating egm96 elevation, by
    @jovandeginste
- Prevent duplicate MapData entries, by @jovandeginste, in
  [#90](https://github.com/jovandeginste/workout-tracker/pull/90)
- Add API endpoint for single workout statistics (breakdown), by @jovandeginste,
  in [#89](https://github.com/jovandeginste/workout-tracker/pull/89)
- Add Distance method to Workout type and update user_profile_calendar.…, by
  @jovandeginste, in
  [#88](https://github.com/jovandeginste/workout-tracker/pull/88)
  - Add Distance method to Workout type and update user_profile_calendar.html,
    by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.12.1...v0.12.2

## What's Changed in v0.12.1

- Update statistics in per-workout and past-year to use preferred units, by
  @jovandeginste, in
  [#87](https://github.com/jovandeginste/workout-tracker/pull/87)
  - Refactor user_statistics.go, by @jovandeginste
  - Update statistics in per-workout and past-year to use preferred units, by
    @jovandeginste
  - Fix elevation unit abbreviation in UserPreferredUnits, by @jovandeginste
- Update Human\* functions to return values without units, by @jovandeginste, in
  [#86](https://github.com/jovandeginste/workout-tracker/pull/86)
- Use preferred units in the workout lap breakdown, by @jovandeginste, in
  [#85](https://github.com/jovandeginste/workout-tracker/pull/85)
  - Fix the tests for workout statistics, by @jovandeginste
  - Fix the bottom graph for workouts, by @jovandeginste
  - Use preferred units in the workout lap breakdown, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.12.0...v0.12.1

## What's Changed in v0.12.0

- Add per-user units to the user's profile, by @jovandeginste, in
  [#83](https://github.com/jovandeginste/workout-tracker/pull/83)
- Remove redundant workout statistics from workouts handlers and templates, by
  @jovandeginste, in
  [#82](https://github.com/jovandeginste/workout-tracker/pull/82)
- Convert user statistics to use the new function, by @jovandeginste, in
  [#81](https://github.com/jovandeginste/workout-tracker/pull/81)
- Switch per-workout records to use the new functions, by @jovandeginste, in
  [#80](https://github.com/jovandeginste/workout-tracker/pull/80)
- Show dashboard totals from new functions, by @jovandeginste, in
  [#79](https://github.com/jovandeginste/workout-tracker/pull/79)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.11.5...v0.12.0

## What's Changed in v0.11.5

- Convert data to functions, by @jovandeginste, in
  [#78](https://github.com/jovandeginste/workout-tracker/pull/78)
  - Add AppConfig as a function and get app settings from there, by
    @jovandeginste
  - Convert app version to a function in templates, by @jovandeginste
- Add per-user setting to disable social sharing buttons, by @jovandeginste, in
  [#77](https://github.com/jovandeginste/workout-tracker/pull/77)
- Remove top-level data "currentUser", replace with CurrentUser function, by
  @jovandeginste, in
  [#76](https://github.com/jovandeginste/workout-tracker/pull/76)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.11.4...v0.11.5

## What's Changed in v0.11.4

- Add extra information about Docker image tags, by @jovandeginste
- Add more tags when building Docker images, by @jovandeginste
- Enable caching on github action, by @jovandeginste
- Cleanup old variables and workflow items, by @jovandeginste
- Build on qemu arm64, by @jovandeginste
- Build Docker image for ARM, by @jovandeginste, in
  [#74](https://github.com/jovandeginste/workout-tracker/pull/74)
- Create the profile for the initial admin user, by @jovandeginste, in
  [#73](https://github.com/jovandeginste/workout-tracker/pull/73)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.11.3...v0.11.4

## What's Changed in v0.11.3

- Pre-select the current type when editing a workout, by @jovandeginste, in
  [#71](https://github.com/jovandeginste/workout-tracker/pull/71)
- Use the HumanDuration filter to properly print durations, by @jovandeginste,
  in [#70](https://github.com/jovandeginste/workout-tracker/pull/70)
- Add GPX details when refreshing a workout, by @jovandeginste, in
  [#69](https://github.com/jovandeginste/workout-tracker/pull/69)
- Add api endpoints to retrieve statistics, records, etc., by @jovandeginste, in
  [#62](https://github.com/jovandeginste/workout-tracker/pull/62)
- Add details when editing a workout, by @jovandeginste, in
  [#67](https://github.com/jovandeginste/workout-tracker/pull/67)
- Allow API access via JWT authentication, by @jovandeginste, in
  [#60](https://github.com/jovandeginste/workout-tracker/pull/60)
- Remove top-level user profile language and totals show from templates, by
  @jovandeginste, in
  [#59](https://github.com/jovandeginste/workout-tracker/pull/59)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.11.2...v0.11.3

## What's Changed in v0.11.2

- Disable API access when disabeld through profile, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.11.1...v0.11.2

## What's Changed in v0.11.1

- Create REST API routes, by @jovandeginste, in
  [#58](https://github.com/jovandeginste/workout-tracker/pull/58)
  - Add details to a workout via query parameter (API), by @jovandeginste
  - Add two new API endpoints for workout retrieval, by @jovandeginste
  - Add basic API authentication routes and middleware, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.11.0...v0.11.1

## What's Changed in v0.11.0

- Split Data from column to separate table, by @jovandeginste, in
  [#37](https://github.com/jovandeginste/workout-tracker/pull/37)
  - Split Data and Points from column to separate table, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.10.6...v0.11.0

## What's Changed in v0.10.6

- Add option to disable social sharing, by @jovandeginste, in
  [#54](https://github.com/jovandeginste/workout-tracker/pull/54)
- Add option to disable user registrations, by @jovandeginste, in
  [#51](https://github.com/jovandeginste/workout-tracker/pull/51)
- Add button to download files, by @jovandeginste, in
  [#48](https://github.com/jovandeginste/workout-tracker/pull/48)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.10.5...v0.10.6

## What's Changed in v0.10.5

- Convert builtTime to a static string, by @jovandeginste
- Render notes as Markdown, by @jovandeginste, in
  [#46](https://github.com/jovandeginste/workout-tracker/pull/46)
- Add auto-import feature, by @jovandeginste, in
  [#41](https://github.com/jovandeginste/workout-tracker/pull/41)
- Add (kind of) support for distance-less GPX and FIT, by @jovandeginste, in
  [#39](https://github.com/jovandeginste/workout-tracker/pull/39)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.10.4...v0.10.5

## What's Changed in v0.10.4

- Fix workout icons, add comments how and why, by @jovandeginste, in
  [#36](https://github.com/jovandeginste/workout-tracker/pull/36)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.10.3...v0.10.4

## What's Changed in v0.10.3

- Fix workout icons, add comments how and why, by @jovandeginste
- Remove GPX when removing workout, and fix not null constraint, by
  @jovandeginste, in
  [#35](https://github.com/jovandeginste/workout-tracker/pull/35)
- Add FA icons for the new workout types, by @jovandeginste, in
  [#34](https://github.com/jovandeginste/workout-tracker/pull/34)
- fix: prevent number and units from being wrapped, by @jovandeginste, in
  [#31](https://github.com/jovandeginste/workout-tracker/pull/31)
  - fix: show stat numbers in monospace font consistently, by @pixelspark
  - fix: doctype casing, by @pixelspark
  - fix: prevent number and units from being wrapped, by @pixelspark
- Remove named return values, by @jovandeginste, in
  [#32](https://github.com/jovandeginste/workout-tracker/pull/32)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.10.2...v0.10.3

## What's Changed in v0.10.2

- fix: ignore pause between segments for now in stats, by @jovandeginste, in
  [#30](https://github.com/jovandeginste/workout-tracker/pull/30)
  - fix: ignore pause between segments for now in stats, by @pixelspark
- feat: support skiing, snowboarding, kayaking, swimming workouts, by
  @jovandeginste, in
  [#27](https://github.com/jovandeginste/workout-tracker/pull/27)
  - chore: tidy code, by @pixelspark
  - chore: separate function workoutTypeFromGpxTrackType, by @pixelspark
  - fix: correctly capitalize German verbs, by @pixelspark
  - feat: support skiing, snowboarding, kayaking, swimming workouts, by
    @pixelspark

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.10.1...v0.10.2

## What's Changed in v0.10.1

- Preload GPX when updating workouts, by @jovandeginste, in
  [#29](https://github.com/jovandeginste/workout-tracker/pull/29)
- Fix the initial minimum elevation, by @jovandeginste, in
  [#28](https://github.com/jovandeginste/workout-tracker/pull/28)
  - Preload GPX when updating workouts, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.10.0...v0.10.1

## What's Changed in v0.10.0

- fix: deal correctly with GPX files that have multiple segments and count time
  between segments as pause time, by @jovandeginste, in
  [#20](https://github.com/jovandeginste/workout-tracker/pull/20)
  - fix: do add pause between segments to pause duration (but not distance), by
    @pixelspark
  - fix: do not take into account pauses between segments, by @pixelspark
  - fix: subtract pause distance (between segments) from total distance, by
    @pixelspark
  - fix: deal correctly with GPX files that have multiple segments and count
    time between segments as pause time, by @pixelspark
- Move original content of GPX file to separate table, by @jovandeginste, in
  [#26](https://github.com/jovandeginste/workout-tracker/pull/26)
- fix: do not fix altitude for Strava, by @jovandeginste, in
  [#24](https://github.com/jovandeginste/workout-tracker/pull/24)
  - fix: do not fix altitude for Strava, by @pixelspark
- fix: nil dereference in social template when address is missing, by
  @jovandeginste, in
  [#23](https://github.com/jovandeginste/workout-tracker/pull/23)
  - fix: nil dereference in social template when address is missing, by
    @pixelspark
- fix: format tempo as mm:s (where s is seconds), by @jovandeginste, in
  [#22](https://github.com/jovandeginste/workout-tracker/pull/22)
  - fix: format tempo as mm:s (where s is seconds), not mm.x (where x is
    fraction of a minute), by @pixelspark
- Do not apply altitude correction for files from Workoutdoors (Apple Watch), by
  @jovandeginste, in
  [#21](https://github.com/jovandeginste/workout-tracker/pull/21)
  - fix: do not apply altitude correction to files generated by Workoutdoors
    (creator="Apple Watch"), by @pixelspark
- Use per-user timezone to show local times, by @jovandeginste, in
  [#19](https://github.com/jovandeginste/workout-tracker/pull/19)
- Translate the workout types in dropdown selection, by @jovandeginste, in
  [#18](https://github.com/jovandeginste/workout-tracker/pull/18)
- Add German translation, by @jovandeginste, in
  [#16](https://github.com/jovandeginste/workout-tracker/pull/16)
- fix: when date is missing from metadata, use first track first segment first
  point's timestamp, by @jovandeginste, in
  [#14](https://github.com/jovandeginste/workout-tracker/pull/14)
  - docs: mention Workoutdoors compatibility, by @pixelspark
  - fix: when date is missing from metadata, use first track first segment first
    point's timestamp, by @pixelspark
  - Add timezone data in the base image, by @jovandeginste
- Put the graphs for elevation and speed together, by @jovandeginste, in
  [#13](https://github.com/jovandeginste/workout-tracker/pull/13)
- Show the filename at the top with the title, by @jovandeginste, in
  [#12](https://github.com/jovandeginste/workout-tracker/pull/12)
- Add styling hints for printing, by @jovandeginste, in
  [#11](https://github.com/jovandeginste/workout-tracker/pull/11)
  - Remove the copy-url share, by @jovandeginste
- Add a list of "share on" buttons to a workout, by @jovandeginste, in
  [#10](https://github.com/jovandeginste/workout-tracker/pull/10)
- Add API key to users, by @jovandeginste, in
  [#9](https://github.com/jovandeginste/workout-tracker/pull/9)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.9.1...v0.10.0

## What's Changed in v0.9.1

- Add list of environment variables to the README, by @jovandeginste
- Build the dist directory for the released binary, by @jovandeginste
- Add comments to TODO, by @jovandeginste
- Return an error to the user when parsing fails, by @jovandeginste, in
  [#6](https://github.com/jovandeginste/workout-tracker/pull/6)
- Add support for .fit files, by @jovandeginste, in
  [#5](https://github.com/jovandeginste/workout-tracker/pull/5)
  - Don't always correct altitude, by @jovandeginste
- Add docker compose, by @carteakey, in
  [#3](https://github.com/jovandeginste/workout-tracker/pull/3)
  - Fix typo in filename, by @jovandeginste
  - Make the layout of table form and login screen better on small screen, by
    @jovandeginste
  - Improve the spacing of the menu on small screens, by @jovandeginste
  - Move "add workout" to the workouts page, by @jovandeginste

## New Contributors

- @carteakey made their first contribution in
  [#3](https://github.com/jovandeginste/workout-tracker/pull/3)

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.9.0...v0.9.1

## What's Changed in v0.9.0

- Add dist build to the build targets, by @jovandeginste
- Convert the Docker build pipeline to fetch external deps via npm, by
  @jovandeginste
- Remove all assets from dist folder, by @jovandeginste
- Add note about OpenStreetMap, by @jovandeginste
- Add explicit note about external resources in this directory, by
  @jovandeginste
- Create LICENSE, by @jovandeginste
- Add note about compatibility, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.8.3...v0.9.0

## What's Changed in v0.8.3

- Add GPX source to the workout view, by @jovandeginste
- Add Creator as a field (from GPX), and test more parsing, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.8.2...v0.8.3

## What's Changed in v0.8.2

- Add statistics overview to responsive screenshot, by @jovandeginste
- Use png for transparancy, by @jovandeginste
- Crop the upload screenshot, add note about exporting env vars, by
  @jovandeginste
- Add extra notes, by @jovandeginste
- Add screenshot about light vs dark, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.8.1...v0.8.2

## What's Changed in v0.8.1

- Update screenshots, add responsive screenshots, by @jovandeginste
- Use a much higher limit for now, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.8.0...v0.8.1

## What's Changed in v0.8.0

- Add altitude corrections, by @jovandeginste
- Improve the line charts per workout, by @jovandeginste
- Prevent tests to go online, by @jovandeginste
- Reduce the number of HTML lines, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.7.1...v0.8.0

## What's Changed in v0.7.1

- Move mps to kph calculation to Go, by @jovandeginste
- Don't divide by nr of workouts (already done in the generator), by
  @jovandeginste
- Add breakdown per minute for graphs, by @jovandeginste
- Show time in local format, by @jovandeginste
- Remove the (currently unused) parameter t, by @jovandeginste
- Put the charts in buckets per minute, by @jovandeginste
- Add chart detailing elevation and average speed throughout the workout, by
  @jovandeginste
- Fix distance legend in statistics, by @jovandeginste
- Remove the @localhost for default admin user, by @jovandeginste
- Add more route testing, including localization testing, by @jovandeginste
- Embed the files in a testable way, add first echo tests, by @jovandeginste
- Add a large amount of tests, by @jovandeginste
- Add a bunch of tests, by @jovandeginste
- Add support for multiple sql drivers, by @jovandeginste
- Fix opacity for light theme, by @jovandeginste
- Allow usernames without domain, by @jovandeginste
- Make small tables fixed, by @jovandeginste
- Split theme in dark & light, and make the light theme bearable, by
  @jovandeginste
- Remove per-user custom theme, by @jovandeginste
- Add a profile option to decide which totals to show on the dashboard, by
  @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.6.3...v0.7.1

## What's Changed in v0.6.3

- Translate records titles, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.6.2...v0.6.3

## What's Changed in v0.6.2

- Translate workout type in statistics, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.6.1...v0.6.2

## What's Changed in v0.6.1

- Add walking as workout type and auto-detection, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.6.0...v0.6.1

## What's Changed in v0.6.0

- Show statistics per distance based workout, by @jovandeginste
- Show split statistics for different distance-based workouts, by @jovandeginste
- Catch problems with invalid GPX data, by @jovandeginste
- Prevent loading all workouts to update at once, by @jovandeginste
- Remove parameters (for now), by @jovandeginste
- Translate notices and errors too, by @jovandeginste
- Fix more views with Type to String conversion, by @jovandeginste
- Add spreak to the list of libs, by @jovandeginste
- Remove the extra conversion to safe html, by @jovandeginste
- Add concept of workouts by distance, add cycling, by @jovandeginste
- Remove a typo-function, by @jovandeginste
- Simplify the user profile information through the context, by @jovandeginste
- Fix linting issue in README, by @jovandeginste
- Commit latest compiled css, by @jovandeginste
- Add gif of translations, by @jovandeginste
- Add profile translations, by @jovandeginste
- Update screenshots, by @jovandeginste
- Don't fix when running tests, by @jovandeginste
- Improve statistics responsiveness, by @jovandeginste
- Improve dashboard responsiveness, by @jovandeginste
- Improve responsiveness of running totals, by @jovandeginste
- Imperative instead of infinitive, by @jovandeginste
- Improve language to flag conversion, by @jovandeginste
- Fix workouts table on smaller screens, by @jovandeginste
- Add titles to icon-only buttons, by @jovandeginste
- Finish all translations (I hope), by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.5.1...v0.6.0

## What's Changed in v0.5.1

- Add profile editing form, by @jovandeginste
- Improve responsive layout, by @jovandeginste
- Improve notes showing in workouts, by @jovandeginste
- Fix translation, by @jovandeginste
- Add more i18n strings, by @jovandeginste
- Translate workout add page, by @jovandeginste
- Translate statistics page, by @jovandeginste
- Add humanizer to the available functions in templates, by @jovandeginste
- Add back translations for total stats, by @jovandeginste
- Add more translations, by @jovandeginste
- Use a template keyword, by @jovandeginste
- Restart dev if json files changed, by @jovandeginste
- Use constants for default values, by @jovandeginste
- Convert the translator into a context-added function for templates, by
  @jovandeginste
- Improve version logging and showing, by @jovandeginste
- Move translation files to translations and embed them, by @jovandeginste
- Fix the tests, by @jovandeginste
- Add (minimal) support for i18n, by @jovandeginste
- Colorize the track depending on the elevation, by @jovandeginste
- Convert speed to function, refactor the breakdown code, use last point, by
  @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.5.0...v0.5.1

## What's Changed in v0.5.0

- Add a button to refresh all your workouts, by @jovandeginste
- Convert the "html-in-go" to a template, by @jovandeginste
- Fix the speed calculation to km/h, by @jovandeginste
- Exclude controlled string from gosec, by @jovandeginste
- Fix the icon test, by @jovandeginste
- Add note about workouts table to fix, by @jovandeginste
- Add note about final distance, and improve styling, by @jovandeginste
- Add marker on the map when hovering over the per-km breakdown rows, by
  @jovandeginste
- Remove unneeded config, by @jovandeginste
- Improve the leaflet map for mouse events, by @jovandeginste
- Fix more responsive issues, by @jovandeginste
- Fix the layout of workout detail/edit, by @jovandeginste
- Fix more responsive issues, by @jovandeginste
- Add support for smaller screens in most places, by @jovandeginste
- Update statistics screenshot, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.4.2...v0.5.0

## What's Changed in v0.4.2

- Add icons to statistics, by @jovandeginste
- Remove the todo, by @jovandeginste
- Add statistics screenshot, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.4.1...v0.4.2

## What's Changed in v0.4.1

- Fix the Y-labels and reuse code, by @jovandeginste
- Calculate more statistics and show them, by @jovandeginste
- Add our first statistics, by @jovandeginste
- Loose some detail in human duration, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.4.0...v0.4.1

## What's Changed in v0.4.0

- Add HumanDuration for days, by @jovandeginste
- Add tests for user struct, by @jovandeginste
- Use lib to generate random string, by @jovandeginste
- Write more tests for this small package, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.3.2...v0.4.0

## What's Changed in v0.3.2

- Fix the footer with new version information, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.3.1...v0.3.2

## What's Changed in v0.3.1

- Add more git info to the binary, by @jovandeginste
- Some more tests, by @jovandeginste
- Add build args to the github action, by @jovandeginste
- Try to add version info to the Docker image, by @jovandeginste
- Check what's in the Docker build environment, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.3.0...v0.3.1

## What's Changed in v0.3.0

- Add more build information in the binary, by @jovandeginste
- Improve user validation and error handling, by @jovandeginste
- Update default admin user and docs to mail address, by @jovandeginste
- Fix layout with large usernames, by @jovandeginste
- For the use of a mail address as username, by @jovandeginste
- Add first tests :smile:, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.2.5...v0.3.0

## What's Changed in v0.2.5

- Forget about 386 builds, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.2.4...v0.2.5

## What's Changed in v0.2.4

- Build for multiple architectures, by @jovandeginste
- Update the docs about prebuild binaries, by @jovandeginste
- Remove everything in ./tmp/ on clean, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.2.3...v0.2.4

## What's Changed in v0.2.3

- Use normal commands for tailwind updates, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.2.2...v0.2.3

## What's Changed in v0.2.2

- Grant write access to contents, by @jovandeginste
- Build tailwindcss when releasing, by @jovandeginste
- Only build when a Github release is created, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.2.1...v0.2.2

## What's Changed in v0.2.1

- Bump version for prettier action, by @jovandeginste
- Use a different action for prettier, by @jovandeginste
- Add prettier and Go tests, by @jovandeginste
- Make the ignore file for prettier more complete, by @jovandeginste
- Run all tests (not only Go), by @jovandeginste
- More renaming for Docker, by @jovandeginste
- Release binary on tag creation, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.2.0...v0.2.1

## What's Changed in v0.2.0

- Rename the project to workout-tracker, by @jovandeginste
- Add docs about running with data persistency, by @jovandeginste
- Fix the Dockerfile after project renaming, by @jovandeginste
- Add documentation on getting started, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.1.0...v0.2.0

## What's Changed in v0.1.0

- Only build on release, by @jovandeginste
- Build and publish go binary, by @jovandeginste
- Make the data storage location a volume (and rename it), by @jovandeginste
- Improve the logging again, by @jovandeginste
- Fetch all configuration values from env, by @jovandeginste
- Run tests on all branches, by @jovandeginste
- Bump all action versions, by @jovandeginste
- Add more startup documentation, by @jovandeginste
- Add colorized logging in interactive mode, by @jovandeginste
- Make the admin creation a warning, by @jovandeginste
- Add a message when starting the web server, by @jovandeginste
- Improve logging configuration, by @jovandeginste
- Fix the database logging configuration, by @jovandeginste
- Document installation of dependencies through Makefile, by @jovandeginste
- Remove the node modules on clean, by @jovandeginste
- Install node modules inside the Docker container, by @jovandeginste
- Drop postcss as explicit dependency, by @jovandeginste
- Remove fontawesome from node modules, by @jovandeginste
- Drop the folder with test-input files from the workdir, by @jovandeginste
- Add install-deps target and don't let rm fail, by @jovandeginste
- Fix the layout of views, by @jovandeginste
- Build Docker image for master and tags, by @jovandeginste
- Try and build a Docker image in Github workflow, by @jovandeginste
- Build with more recent version of Go, by @jovandeginste
- Set version to major.minor, by @jovandeginste
- Create go.yml, by @jovandeginste
- Motivate myself to write tests!, by @jovandeginste
- Refer to the example configuration file, by @jovandeginste
- Add section about configuration, by @jovandeginste
- Add gif with track demo, by @jovandeginste
- Add basic information about the project, by @jovandeginste
- Convert form to table, make the input fiels bigger, by @jovandeginste
- Be more specific about the file..., by @jovandeginste
- Add tooltips to tiles, build tailwind via Docker, by @jovandeginste
- Ignore the binary if it's built, by @jovandeginste
- Get rid of the float, by @jovandeginste
- Fix typo "pauze", by @jovandeginste
- Fix the workout tiles, by @jovandeginste
- Switch to JSON logging, fix some cosmetics, add example configuration, by
  @jovandeginste
- Use configuration values, by @jovandeginste
- Improve all form cosmetics, by @jovandeginste
- Add dev target to Makefile, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.0.3...v0.1.0

## What's Changed in v0.0.3

- Add configuration via viper, by @jovandeginste
- Keep total distance in kilometer, by @jovandeginste
- Add sortable hints to the table, by @jovandeginste
- Add country flags and make workouts table sortable, by @jovandeginste
- Fix problems when importing broken gpx files, by @jovandeginste
- Add a default title, by @jovandeginste
- Add more decoration to the dashboard, by @jovandeginste
- Split icon function into multiple functions, by @jovandeginste
- Manage icons via a template function, by @jovandeginste
- Add user discovery, by @jovandeginste
- Add icons to records, by @jovandeginste
- Make the dashboard usable for other users, by @jovandeginste
- Use singular for updating a workout, by @jovandeginste
- Use plural for creating workouts, by @jovandeginste
- Rename logged in user to currentUser, replace actions with reverse routes, by
  @jovandeginste
- Split routes in groups, iterate user_show, by @jovandeginste
- Rename handlers, split files, create user-show, by @jovandeginste
- Improve the make flow, by @jovandeginste
- Create package with generic template helpers, by @jovandeginste
- Move external resources in separate dir "dist", by @jovandeginste
- Build docker image when building all assets, by @jovandeginste
- Improve watchers, by @jovandeginste
- Embed views too, by @jovandeginste
- Convert all links to reverse path lookups, by @jovandeginste
- Use echo reverse routing, allow users to be edited, add salt to passwords, by
  @jovandeginste
- Rework the routes, by @jovandeginste
- Add average speed/tempo without pauzes, by @jovandeginste
- Now get it from the browser, by @jovandeginste
- Default the locale, by @jovandeginste
- Cleanup vendored deps, by @jovandeginste
- Add Docker build configuration, by @jovandeginste
- Give the admin user a name too, by @jovandeginste
- Add code to bootstrap first admin user on start, by @jovandeginste
- Show list of all users on admin root page, by @jovandeginste
- Add a stub for admin root, by @jovandeginste
- Split into multiple files, by @jovandeginste
- Replace all 'StatusMovedPermanently' with 'StatusFound', by @jovandeginste
- Add admin root route, by @jovandeginste
- Fix the footer information, by @jovandeginste
- Split workout actions to separate partial, fix some cosmetics, by
  @jovandeginste
- Add basic editing for workouts, by @jovandeginste
- Implement refresh and delete for workouts, by @jovandeginste
- Add modal and buttons to edit workout, by @jovandeginste
- Fix edge case where there are no points, by @jovandeginste
- Improve calendar view, by @jovandeginste
- Highlight table rows on hover, by @jovandeginste
- Satisfy the go linter, by @jovandeginste
- Split dashboard into partial views, by @jovandeginste
- Fix prettier issue, by @jovandeginste
- Add basic workout statistics (per kilometer), by @jovandeginste
- Fix the table spacing in general, by @jovandeginste
- Make the current style the only style, by @jovandeginste
- Add calendar view to dashboard, add records, remove "statistics", by
  @jovandeginste
- Add basic statistics for user, by @jovandeginste
- Merge database and user packages, by @jovandeginste
- Clean up template references, by @jovandeginste
- Cleanup css, restructure, by @jovandeginste
- Add map location to workouts, by @jovandeginste
- Convert FAIconName to template function, by @jovandeginste
- Add more information to workout list, use custom functions, by @jovandeginste
- Convert to table, add cosmetics, by @jovandeginste
- Move alerts outside content, add it's own div, by @jovandeginste
- Add top margin to alerts, by @jovandeginste
- Move pages into subdirs, by @jovandeginste
- Create user profile stub page, by @jovandeginste
- Make the template tree nested, by @jovandeginste
- Switch to table, and make alerts a partial template, by @jovandeginste
- Fix user validation when cookies don't match, by @jovandeginste
- Add link and fix cosmetics in footer, by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.0.2...v0.0.3

## What's Changed in v0.0.2

- Add footer with version etc., by @jovandeginste

**Full Changelog**:
https://github.com/jovandeginste/workout-tracker/compare/v0.0.1...v0.0.2

## What's Changed in v0.0.1

- Improve more cosmetics, by @jovandeginste
- Add function to update data, by @jovandeginste
- Store the map data in the database, by @jovandeginste
- Add a checksum for unique check, by @jovandeginste
- Fix leaflet css, by @jovandeginste
- Use partial templates, by @jovandeginste
- Fix multi-file uploads with unique names and multiple alerts, by
  @jovandeginste
- Fix the link color, by @jovandeginste
- Make the map work and tune some cosmetics, by @jovandeginste
- Check out a single workout, by @jovandeginste
- Fix logout, fix color consistency, by @jovandeginste
- Basic working webapp, by @jovandeginste

## New Contributors

- @jovandeginste made their first contribution

<!-- generated by git-cliff -->
