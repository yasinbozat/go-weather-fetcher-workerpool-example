# 🌤️ Concurrent Weather Fetcher

A Go application that fetches real-time weather data for cities around the world concurrently.

## How It Works

Uses a worker pool pattern to fetch multiple cities at the same time. You decide how many workers run; each worker picks a city from the queue, hits the OpenWeatherMap API, and sends the result to a shared channel where it gets collected.

```
City List → processChannel → Workers → responseChannel → WeatherData
```

## Getting Started

```bash
git clone https://github.com/yasinbozat/weather-fetcher
cd weather-fetcher
go run main.go
```

## Configuration

Two things you can tweak in `main.go`:

**Worker count** — how many requests go out at the same time. Setting this too high may trigger API rate limits.
```go
workerCount: 10,
```

**City list** — add or remove cities from the `Process.Cities` slice.
```go
Cities: []string{"Sivas", "Tokyo", "London"},
```

## API Key

The app uses [OpenWeatherMap](https://openweathermap.org). Sign up for a free account, grab your key, and replace the `appid` value in the `URL` constant.

## Notes

- The free OpenWeatherMap plan is limited to 60 requests per minute, keep your worker count in mind.
- City names with special characters (`İstanbul`, `São Paulo`) may cause issues — consider wrapping them with `url.QueryEscape()`.