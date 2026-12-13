# API usage

Import workouts, create them manually and keep daily measurements up to date.

The API is documented using
[swagger](https://editor.swagger.io/?url=https://raw.githubusercontent.com/jovandeginste/workout-tracker/master/swagger/swagger.yaml).
The app can also serve the Swagger UI itself: set `WT_SWAGGER_ENABLED=true` to
make it available at `/swagger/` (relative to the configured web root). You must
enable API access for your user, and copy the API key. You can use the API key
as a query parameter (`?api-key=${API_KEY}`) or as a header
(`Authorization: Bearer ${API_KEY}`).

You can configure some tools to automatically upload files to Workout Tracker,
using the `POST /api/v1/import/$program` API endpoint.

## Daily measurements

You can set or update a daily measurement record:

```bash
curl -sSL -H "Authorization: bearer your-api-key" \
  http://localhost:8080/api/v1/daily \
  --data @- <<EOF
{
  "date": "2025-01-13",
  "weight": 70,
  "weight_unit": "kg",
  "height": 178,
  "height_unit": "cm",
  "waist": 82,
  "steps": 8500
}
EOF
```

The waist is stored in centimeters; send it in inches together with
`"height_unit": "in"` and it is converted for you.

## Workouts

### Manual creation

You can create a workout manually:

```bash
curl -sSL -H "Authorization: bearer your-api-key" \
  http://localhost:8080/api/v1/workouts \
  --data @- <<EOF
{
  "name": "Workout name",
  "date": "2025-02-03T10:26",
  "duration_hours": 1,
  "duration_minutes": 10,
  "distance": 13,
  "type": "running"
}
EOF
```

### Update metadata

You can update the metadata of an existing workout without touching the recorded
GPS data. Only the fields you send are changed. The supported fields are the
same as for manual creation.

```bash
curl -sSL -X PATCH -H "Authorization: bearer your-api-key" \
  http://localhost:8080/api/v1/workouts/1 \
  --data @- <<EOF
{
  "type": "running",
  "notes": "Treadmill run"
}
EOF
```

### Delete

```bash
curl -sSL -X DELETE -H "Authorization: bearer your-api-key" \
  http://localhost:8080/api/v1/workouts/1
```

### Generic upload of a file

The generic upload endpoint takes the recording as body. Prepend the path with
`@` to tell `curl` to read the data from a file:

If you are uploading a GPX file (default):

```bash
curl -sSL -H "Authorization: bearer your-api-key" \
  http://localhost:8080/api/v1/import/generic \
  --data @path/to/recorded.gpx
```

If you upload FIT files or other file types, including GPX, include a query
parameter `name`:

```bash
curl -sSL -H "Authorization: bearer your-api-key" \
  http://localhost:8080/api/v1/import/generic?name=recorded.fit \
  --data @path/to/recorded.fit
```

### FitoTrack automatic GPX export

Read
[their documentation](https://codeberg.org/jannis/FitoTrack/wiki/Auto-Export)
before you continue.

The path to POST to is: `/api/v1/import/fitotrack?api-key=${API_KEY}`

[Back to the README](../README.md)
