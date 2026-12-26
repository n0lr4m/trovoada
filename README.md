# trovoada

A tiny terminal weather app. Shows the current temperature (°C), today's max and min, and a 7-day forecast with conditions and chance of rain.

```
$ trovoada
Curitiba, Brazil  23.7°C  (max 32.6° / min 21.7°)

Today    21.7° /  32.6°  Thunderstorm    92%
Sat 26   21.5° /  32.4°  Thunderstorm    68%
Sun 27   19.1° /  28.3°  Thunderstorm    97%
Mon 28   18.1° /  24.6°  Drizzle         69%
...
```

Each forecast row is `min / max`, a weather description and the chance of rain (`–` when unknown). "Today" and the dates follow the time zone of the location shown.

## Usage

```
trovoada                  # location auto-detected from your public IP
trovoada --city Lisbon    # override the location
trovoada --tui            # interactive view (r refresh, q quit); combine with --city
```

Errors go to stderr with a non-zero exit code.

## Build

Requires Go 1.27+ (as declared in `go.mod`).

```
go build -o trovoada ./cmd/trovoada
go test ./...
```

## Data sources and privacy

- Weather, forecast and city geocoding: [Open-Meteo](https://open-meteo.com) (free, no API key).
- Auto-detection: [ipwho.is](https://ipwho.is). Your public IP is sent to this service; use `--city` to avoid it.
- IP geolocation is approximate, and on a VPN it reports the VPN's location.

## Layout

```
cmd/trovoada/        CLI entry point and flags
internal/location/   IP detection and city geocoding
internal/weather/    Open-Meteo forecast client
internal/tui/        Bubble Tea interactive view
```
