# trovoada

A tiny terminal weather app. Shows the current temperature (°C) plus today's max and min.

```
$ trovoada
Curitiba, Brazil  23.8°C  (max 32.6° / min 21.7°)
```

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

- Weather and city geocoding: [Open-Meteo](https://open-meteo.com) (free, no API key).
- Auto-detection: [ipwho.is](https://ipwho.is). Your public IP is sent to this service; use `--city` to avoid it.
- IP geolocation is approximate, and on a VPN it reports the VPN's location.

## Layout

```
cmd/trovoada/        CLI entry point and flags
internal/location/   IP detection and city geocoding
internal/weather/    Open-Meteo forecast client
internal/tui/        Bubble Tea interactive view
```
