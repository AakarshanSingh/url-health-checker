# URL Health Checker

A concurrent URL health checker written in Go. It reads a list of URLs from a file, checks each one in parallel using a worker pool, and prints a summary table with the HTTP status code, response time, and retry count.

## Features

- Concurrent URL checking with a configurable worker pool (default: 100 workers)
- Automatic retries on failure (default: 2 retries)
- Configurable HTTP timeout (default: 10 seconds)
- Tabular results showing URL, status code, retries, and response time in milliseconds

## Requirements

- Go 1.22+

## Usage

1. Add the URLs you want to check to `test.txt`, one URL per line.
2. Run the program:

```bash
go run .
```

### Example output

```
=== URL Health Check Results ===
+------+---------------------------------------+---------+---------+-----------+
|  No  | URL                                   | Status  | Retries | Time (ms) |
+------+---------------------------------------+---------+---------+-----------+
| 9999 | https://example.com                   | 200     | 0       | 123.45    |
| 10000| https://www.google.com                | 200     | 0       | 87.21     |
+----+---------------------------------------+---------+---------+-----------+
```

## Configuration

Constants in `main.go` can be adjusted to tune behaviour:

| Constant | Default | Description                        |
|----------|---------|------------------------------------|
| `Worker` | `100`   | Number of concurrent goroutines    |
| `Retries`| `2`     | Maximum retry attempts per URL     |
| `Timeout`| `10`    | HTTP request timeout in seconds    |

## Project Structure

```
.
├── main.go      # Entry point, result printing, and shared types
├── reader.go    # Reads URLs from a text file
├── worker.go    # Worker pool and HTTP health-check logic
├── test.txt     # Input file with URLs to check
└── urls.txt     # Sample URL list
```
