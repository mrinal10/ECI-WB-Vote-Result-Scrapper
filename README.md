# West Bengal Election Results Scraper 2026

A real-time web scraper and dashboard for tracking West Bengal Assembly Constituency results from the Election Commission of India (ECI) portal for the May 2026 General Elections.

## Table of Contents

- [Features](#features)
- [Quick Start](#quick-start)
- [System Architecture](#system-architecture)
- [Technical Implementation](#technical-implementation)
- [API Documentation](#api-documentation)
- [Data Model](#data-model)
- [Performance & Scalability](#performance--scalability)
- [Deployment](#deployment)
- [Development](#development)
- [Advanced Usage](#advanced-usage)
- [Monitoring & Observability](#monitoring--observability)
- [Troubleshooting](#troubleshooting)

---

## TL;DR - Run Locally in 30 Seconds

```bash
# Prerequisites: Go 1.18+ installed
go version

# Clone and run
git clone <repo-url>
cd "VOte results"
go mod download
go run main.go

# Open browser: http://localhost:8080
# Data appears in ~30 seconds after first scraping cycle
```

**Using Docker:**
```bash
docker-compose up -d
# Open browser: http://localhost:8080
```

**Stop running instance:**
```bash
# If port 8080 already in use:
# Windows: taskkill /F /IM vote-scraper.exe
# Linux/Mac: pkill vote-scraper
```

---

## Features

- **Automated Scraping**: Fetches results from 15 ECI pages every 60-120 seconds with jitter
- **Real-time Dashboard**: Live web interface showing constituency-wise results
- **Historical Tracking**: Stores all snapshots in NDJSON format for trend analysis
- **Interactive Visualizations**:
  - Margin trends by round
  - District-wise party tallies
  - BJP vs TMC head-to-head comparison
- **REST API**: JSON endpoints for programmatic access
- **District Mapping**: All 294 constituencies mapped to their respective districts
- **Zero External Dependencies**: Self-contained binary with embedded static assets
- **Graceful Error Handling**: Continues operation despite individual page failures

## Quick Start

### Option 1: Using Docker (Recommended)

```bash
# Build and run
docker-compose up -d

# View logs
docker-compose logs -f

# Stop
docker-compose down
```

The dashboard will be available at: **http://localhost:8080**

### Option 2: Running Locally

**Prerequisites:**
- Go 1.18 or later ([Download](https://golang.org/dl/))

**Installation & Execution:**

```bash
# Clone the repository
git clone <repository-url>
cd "VOte results"

# Download dependencies
go mod download

# Option A: Run directly (development)
go run main.go

# Option B: Build and run executable (production)
go build -o vote-scraper main.go
./vote-scraper                    # Linux/Mac
./vote-scraper.exe                # Windows
```

**Verification:**
```bash
# Application logs should show:
# ECI scraper — base 1m + jitter 0-1m | HTTP :8080
# [cycle] Starting fetch of 15 pages
# [ok] page 01 — 20 rows
# ...
```

The dashboard will be available at: **http://localhost:8080**

**First-time users**: Initial data population takes ~20-30 seconds (15 pages × ~1-2s per page).

---

## System Architecture

### High-Level Overview

```
┌─────────────────────────────────────────────────────────────┐
│                      ECI Results Portal                      │
│         (15 statewise HTML pages, ~294 constituencies)       │
└────────────────────┬────────────────────────────────────────┘
                     │ HTTP GET (60-120s intervals w/ jitter)
                     │
┌────────────────────▼────────────────────────────────────────┐
│                   Scraper Engine (Go)                        │
│  ┌──────────────────────────────────────────────────────┐   │
│  │  - HTML Parser (golang.org/x/net/html)               │   │
│  │  - Constituency Extractor                            │   │
│  │  - District Mapper (294 const → 23 districts)        │   │
│  │  - NDJSON Writer (append-only, timestamped)          │   │
│  └──────────────────────────────────────────────────────┘   │
└────────────────────┬────────────────────────────────────────┘
                     │
                     ▼
        ┌────────────────────────┐
        │   data/page_XX.ndjson  │  (15 files, append-only)
        └────────────┬───────────┘
                     │
                     ▼
┌────────────────────────────────────────────────────────────┐
│                  HTTP Server (Go net/http)                  │
│  ┌──────────────────────────────────────────────────────┐  │
│  │ REST API                                             │  │
│  │  - /api/all        → Latest aggregated data          │  │
│  │  - /api/history    → Time-series margin trends       │  │
│  │  - /api/districts  → District-level aggregations     │  │
│  │  - /               → SPA (index.html)                │  │
│  └──────────────────────────────────────────────────────┘  │
└────────────────────┬───────────────────────────────────────┘
                     │ HTTP/JSON
                     ▼
        ┌────────────────────────┐
        │   Browser Dashboard    │
        │  - Vanilla JS (no deps)│
        │  - Canvas charts        │
        │  - 30s auto-refresh     │
        └────────────────────────┘
```

### Core Components

#### 1. **Scraper Engine** ([main.go:130-273](main.go#L130-L273))

**Responsibilities:**
- Periodic HTTP polling with exponential jitter to avoid detection
- HTML DOM traversal using `golang.org/x/net/html`
- Table row extraction and validation
- Party name sanitization (removes ECI tooltip artifacts)
- Atomic file writes with `O_APPEND` for crash safety

**Key Functions:**
- `fetchPage(pageNum int)` - HTTP client with custom headers to mimic browser
- `parseHTML(r io.Reader)` - SAX-style DOM walker extracting `<tr>` elements
- `cleanParty(s string)` - Strips `"iParty Wise State Trends..."` tooltip pollution
- `appendSnapshot(snap *PageSnapshot)` - Thread-safe NDJSON append

**Anti-Rate-Limiting Strategy:**
```go
// Per-page delay: 500-1500ms random
time.Sleep(time.Duration(500+rand.Intn(1000)) * time.Millisecond)

// Inter-cycle delay: 60-120s random
jitter := jitterMinSecs + rand.Intn(jitterMaxSecs-jitterMinSecs+1)
wait := time.Duration(intervalSecs+jitter) * time.Second
```

#### 2. **REST API Server** ([main.go:274-505](main.go#L274-L505))

**Endpoints:**

| Endpoint | Method | Description | Time Complexity |
|----------|--------|-------------|-----------------|
| `/api/all` | GET | Latest snapshot (all 294 constituencies) | O(P×R) where P=15 pages, R=avg rows/page |
| `/api/history?const_no=N` | GET | Per-constituency margin time-series | O(S×R) where S=total snapshots |
| `/api/districts` | GET | District-level party aggregations | O(P×R) |
| `/` | GET | SPA static file serve | O(1) |

**Design Patterns:**
- **Last-write-wins**: `lastSnapshot()` scans NDJSON backwards for latest data
- **In-memory aggregation**: No database; reads from disk on-demand
- **CORS wildcard**: `Access-Control-Allow-Origin: *` for public API access
- **Deduplication**: Uses `seen` map to prevent duplicate constituencies across pages

**Example: `/api/history` Algorithm:**
```go
// 1. Scan all 15 page NDJSON files
// 2. Extract rows matching const_no across all snapshots
// 3. Group by round (e.g., "14/21") → keep latest FetchedAt per round
// 4. Sort rounds numerically (not lexicographically)
// 5. Compute signed_margin: +ve if BJP leads, -ve if TMC leads
// 6. Return time-series sorted by round progression
```

#### 3. **Frontend Dashboard** ([index.html](index.html))

**Tech Stack:**
- Vanilla JavaScript (zero npm dependencies)
- CSS Grid + Flexbox for responsive layout
- Canvas 2D API for time-series charts
- 30-second polling interval (`setTimeout(loadAll, 30_000)`)

**Key Features:**
- **Client-side filtering**: Fuzzy search across constituency, candidate, party
- **Sortable columns**: Click-to-sort with visual indicators
- **Paginated table**: 25 rows/page to maintain 60fps scrolling
- **Modal drill-down**: Constituency → Round-by-round margin chart
- **District drill-down**: District summary → Filtered constituency results

**Chart Implementation** ([index.html:644-730](index.html#L644-L730)):
- Fixed convention: BJP = positive (orange), TMC = negative (green)
- Linear gradient area fill
- Dynamic Y-axis scaling based on `max(|signed_margin|)`
- Round-based X-axis (not time-based for clarity)

---

## Technical Implementation

### Data Structure & Schema

**PageSnapshot** (stored in `data/page_XX.ndjson`):
```json
{
  "fetched_at": "2026-05-05T10:30:00Z",
  "page_num": 1,
  "url": "https://results.eci.gov.in/...",
  "rows": [
    {
      "constituency": "Cooch Behar Uttar",
      "const_no": "1",
      "district": "Cooch Behar",
      "leading_candidate": "Candidate Name",
      "leading_party": "Bharatiya Janata Party",
      "trailing_candidate": "Candidate Name",
      "trailing_party": "All India Trinamool Congress",
      "margin": "12345",
      "round": "14/21",
      "status": "Result Declared"
    }
  ]
}
```

### District Mapping

All 294 constituencies are mapped to their respective districts (Cooch Behar, Alipurduar, Jalpaiguri, Darjeeling, Kolkata, North 24 Parganas, etc.) based on the West Bengal Delimitation Commission.

**Static Mapping** ([main.go:34-104](main.go#L34-L104)):
```go
var constituencyDistrict = map[string]string{
    "1": "Cooch Behar", "2": "Cooch Behar", ...,  // 294 entries
}
```

**Coverage:** 23 districts, 294 constituencies

---

## Data Model

### Entity Relationship

```
PageSnapshot (1) ──┬──> (N) ConstituencyResult
                   │
                   └──> timestamp (fetched_at)
                   └──> source (page_num, url)

ConstituencyResult ──> District (via const_no mapping)
```

### Schema Details

**ConstituencyResult:**
```go
type ConstituencyResult struct {
    Constituency      string `json:"constituency"`       // e.g., "Cooch Behar Uttar"
    ConstNo           string `json:"const_no"`           // "1" to "294"
    District          string `json:"district"`           // Derived from mapping
    LeadingCandidate  string `json:"leading_candidate"`  // Full name
    LeadingParty      string `json:"leading_party"`      // After cleanParty()
    TrailingCandidate string `json:"trailing_candidate"`
    TrailingParty     string `json:"trailing_party"`
    Margin            string `json:"margin"`             // Raw string "12,345"
    Round             string `json:"round"`              // "14/21" format
    Status            string `json:"status"`             // "Result Declared", etc.
}
```

**Storage Format (NDJSON):**
```
{"fetched_at":"2026-05-05T10:00:00Z","page_num":1,...}\n
{"fetched_at":"2026-05-05T10:02:15Z","page_num":1,...}\n
{"fetched_at":"2026-05-05T10:04:42Z","page_num":1,...}\n
```

**Why NDJSON?**
- **Append-only**: No file locking for concurrent reads
- **Streaming-friendly**: Can process without loading full file
- **Crash-safe**: Partial writes don't corrupt existing data
- **Simple replay**: Chronological iteration for historical analysis

---

## Performance & Scalability

### Current Metrics

| Metric | Value | Notes |
|--------|-------|-------|
| **Scraping Latency** | ~20-30s/cycle | 15 pages × ~1.5s avg + network jitter |
| **Data Growth Rate** | ~50KB/cycle | 294 constituencies × ~170 bytes/row |
| **Disk Usage (24h)** | ~43 MB | 720 cycles × 50KB (assuming 120s interval) |
| **API Response Time** | <100ms | `/api/all` with 294 constituencies |
| **Memory Footprint** | ~15 MB | Go runtime + in-memory aggregations |
| **Concurrent Requests** | Unlimited | Read-only, stateless API |

### Bottlenecks & Mitigations

**1. Disk I/O for `/api/history`**
- **Issue**: Scans all 15 NDJSON files on every request
- **Mitigation**:
  - Use `bufio.Scanner` with 2MB buffer ([main.go:394](main.go#L394))
  - Consider LRU cache for hot constituencies
  - Future: SQLite for indexed queries

**2. Frontend Re-rendering**
- **Issue**: 294 rows × 9 columns = 2646 DOM nodes
- **Mitigation**:
  - Client-side pagination (25 rows/page)
  - Virtual scrolling for large datasets (future)

**3. Network Bandwidth**
- **Issue**: `/api/all` returns ~50KB JSON every 30s
- **Mitigation**:
  - gzip compression (future)
  - ETag/If-None-Match caching (future)

### Scaling Considerations

**Horizontal Scaling:**
- Current design: Single-instance scraper (no coordination needed)
- If scaling needed:
  - Partition pages across workers (worker 1 → pages 1-5, etc.)
  - Shared filesystem (NFS, S3) for NDJSON files
  - Load balancer for read-only API layer

**Vertical Scaling:**
- CPU: Negligible (<5% on modern hardware)
- RAM: ~15MB baseline + ~1MB per 10K snapshots
- Disk: SSD recommended for sub-millisecond seeks

---

## Deployment

### Production Deployment (Docker)

**Using Docker Compose:**
```bash
docker-compose up -d
```

**What This Does:**
1. Builds Go binary inside Alpine container
2. Mounts `./data` volume for persistence
3. Exposes port 8080
4. Restarts on crash (`unless-stopped`)

**Production Configuration:**

[docker-compose.yml](docker-compose.yml):
```yaml
services:
  vote-scraper:
    build: .
    ports:
      - "8080:8080"
    volumes:
      - ./data:/app/data   # Persistent storage
    restart: unless-stopped
    environment:
      - TZ=Asia/Kolkata    # Match ECI timezone
```

### Systemd Service (Linux)

For non-Docker deployments:

```ini
[Unit]
Description=WB Election Results Scraper
After=network.target

[Service]
Type=simple
User=scraper
WorkingDirectory=/opt/vote-scraper
ExecStart=/opt/vote-scraper/vote-scraper
Restart=always
RestartSec=10

[Install]
WantedBy=multi-user.target
```

**Install:**
```bash
sudo cp vote-scraper.service /etc/systemd/system/
sudo systemctl daemon-reload
sudo systemctl enable vote-scraper
sudo systemctl start vote-scraper
```

### Reverse Proxy (Nginx)

```nginx
server {
    listen 80;
    server_name results.yourdomain.com;

    location / {
        proxy_pass http://localhost:8080;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_http_version 1.1;
        proxy_cache_bypass $http_upgrade;
    }

    # Optional: Cache static assets
    location ~* \.(html|css|js)$ {
        proxy_pass http://localhost:8080;
        expires 5m;
        add_header Cache-Control "public, must-revalidate";
    }
}
```

### Cloud Deployment

**AWS (Lightsail/EC2):**
```bash
# Instance requirements: t2.micro (1 vCPU, 1GB RAM) sufficient
ssh -i key.pem ubuntu@<instance-ip>
sudo apt update && sudo apt install -y docker.io docker-compose
git clone <repo>
cd "VOte results"
sudo docker-compose up -d
```

**Google Cloud Run:**
```bash
gcloud builds submit --tag gcr.io/PROJECT_ID/vote-scraper
gcloud run deploy vote-scraper \
  --image gcr.io/PROJECT_ID/vote-scraper \
  --platform managed \
  --port 8080 \
  --allow-unauthenticated
```

**Note**: Cloud Run is stateless; use Cloud Storage for NDJSON persistence.

---

## Configuration

Edit constants in [main.go](main.go:21-29):

```go
const (
    baseURL       = "https://results.eci.gov.in/ResultAcGenMay2026/statewiseS25%d.htm"
    totalPages    = 15
    intervalSecs  = 60  // Base interval
    jitterMinSecs = 30  // Min jitter
    jitterMaxSecs = 60  // Max jitter
    outputDir     = "data"
    listenAddr    = ":8080"
)
```

## API Documentation

### GET /api/all

Returns the latest snapshot of all constituencies.

**Response:**
```json
{
  "fetched_at": "2026-05-05T10:30:00Z",
  "rows": [...]
}
```

### GET /api/history?const_no=57

Returns margin trend for constituency #57 across all rounds.

**Query Parameters:**
- `const_no` (required) - Constituency number (1-294)

**Response:**
```json
[
  {
    "fetched_at": "2026-05-05T10:00:00Z",
    "leading_party": "Bharatiya Janata Party",
    "trailing_party": "All India Trinamool Congress",
    "margin": 5234,
    "signed_margin": 5234,
    "round": "14/21",
    "status": "Counting In Progress"
  }
]
```

**Note:** `signed_margin` is positive when BJP leads, negative when TMC leads.

### GET /api/districts

Returns party-wise tally grouped by district.

**Response:**
```json
[
  {
    "district": "Kolkata",
    "total": 20,
    "bjp_leading": 3,
    "bjp_won": 1,
    "tmc_leading": 15,
    "tmc_won": 0,
    "other_leading": 1,
    "other_won": 0
  }
]
```

## Dashboard Features

### Constituency Results Tab
- Search by constituency name, candidate, or party
- Filter by district and status (In Progress / Declared / Won)
- Sort by any column
- Click any row for detailed margin trend chart
- Pagination (25 rows per page)

### District Summary Tab
- Party tally by district
- Visual split bars showing BJP/TMC/Others percentage
- Click any district row to drill down to constituency results

### District Banner
- Appears when filtering by a specific district
- Shows aggregated stats: total seats, BJP won/leading, TMC won/leading, others

## Data Storage

- Historical data stored in `data/page_01.ndjson` through `data/page_15.ndjson`
- Each line is a complete snapshot from one fetch cycle
- Files grow append-only, enabling full historical replay
- Uses newline-delimited JSON (NDJSON) for efficient streaming

## Development

### Project Structure
```
.
├── main.go              # Scraper + API server (535 LOC)
│   ├── Lines 21-29      → Configuration constants
│   ├── Lines 34-104     → District mapping (294 constituencies)
│   ├── Lines 107-126    → Data structures (ConstituencyResult, PageSnapshot)
│   ├── Lines 130-273    → Scraper engine (fetch, parse, store)
│   ├── Lines 276-505    → HTTP API handlers
│   └── Lines 508-535    → Main loop (scheduler + server)
│
├── index.html           # Frontend dashboard (789 LOC)
│   ├── Lines 7-161      → CSS (dark theme, responsive grid)
│   ├── Lines 165-317    → HTML structure (tabs, table, modal)
│   └── Lines 319-787    → JavaScript (data fetching, charting, interactions)
│
├── go.mod               # Go module definition
├── go.sum               # Dependency checksums
├── Dockerfile           # Multi-stage build (Alpine base, ~15MB image)
├── docker-compose.yml   # Single-service orchestration
├── .dockerignore        # Exclude data/ from image
└── data/                # Runtime-generated NDJSON files
    ├── page_01.ndjson   # ~3KB per snapshot × N snapshots
    ├── page_02.ndjson
    └── ...
```

### Dependencies

**Go Modules:**
```
golang.org/x/net v0.33.0
  └── golang.org/x/net/html  (HTML5-compliant parser)
```

**Zero runtime dependencies** for frontend (no npm, webpack, etc.)

### Development Workflow

**1. Local Development:**
```bash
# Watch mode (auto-rebuild on save)
# Option 1: Using entr (Linux/Mac)
ls *.go | entr -r go run main.go

# Option 2: Using nodemon (cross-platform)
npm install -g nodemon
nodemon --exec go run main.go --signal SIGTERM

# Option 3: Manual rebuild
go run main.go
# Edit files, Ctrl+C, re-run
```

**2. Testing API Endpoints:**
```bash
# Latest results
curl http://localhost:8080/api/all | jq '.rows | length'

# Specific constituency history
curl "http://localhost:8080/api/history?const_no=57" | jq '.[].round'

# District summary
curl http://localhost:8080/api/districts | jq '.[] | select(.district=="Kolkata")'
```

**3. Analyzing Historical Data:**
```bash
# Count total snapshots for page 1
wc -l data/page_01.ndjson

# Extract all timestamps
jq -r '.fetched_at' data/page_01.ndjson

# Find constituencies with margin flips
jq -r 'select(.rows[].leading_party | contains("TMC")) | .fetched_at' data/*.ndjson
```

**4. Performance Profiling:**
```bash
# CPU profiling
go build -o vote-scraper main.go
./vote-scraper &
curl http://localhost:8080/debug/pprof/profile?seconds=30 > cpu.prof
go tool pprof -http=:6060 cpu.prof

# Memory profiling
curl http://localhost:8080/debug/pprof/heap > mem.prof
go tool pprof -http=:6060 mem.prof
```

### Code Quality Tools

```bash
# Linting
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
golangci-lint run

# Security scanning
go install github.com/securego/gosec/v2/cmd/gosec@latest
gosec ./...

# Dependency audit
go list -json -m all | nancy sleuth

# Format code
gofmt -w main.go
```

### Adding New Features

**Example: Add a new API endpoint for per-party statistics**

1. **Define handler** in [main.go](main.go):
```go
// GET /api/party-stats
func handlePartyStats(w http.ResponseWriter, r *http.Request) {
    stats := map[string]int{}
    for i := 1; i <= totalPages; i++ {
        snap := lastSnapshot(i)
        if snap == nil { continue }
        for _, row := range snap.Rows {
            stats[row.LeadingParty]++
        }
    }
    writeJSON(w, stats)
}
```

2. **Register route** in `main()`:
```go
mux.HandleFunc("/api/party-stats", handlePartyStats)
```

3. **Test**:
```bash
curl http://localhost:8080/api/party-stats
```

---

## Advanced Usage

### Data Export & Analysis

**Export to CSV:**
```bash
# Latest snapshot only
curl http://localhost:8080/api/all | \
  jq -r '.rows[] | [.const_no, .constituency, .leading_party, .margin] | @csv' \
  > results.csv

# Full historical data
for f in data/*.ndjson; do
  jq -r '.rows[] | [.fetched_at, .const_no, .margin] | @csv' "$f"
done > historical.csv
```

**Import to PostgreSQL:**
```sql
CREATE TABLE snapshots (
    fetched_at TIMESTAMPTZ,
    page_num INT,
    const_no INT,
    constituency TEXT,
    leading_party TEXT,
    margin INT,
    round TEXT,
    status TEXT
);

COPY snapshots FROM '/path/to/historical.csv' CSV;

-- Query: Margin trends for Kolkata constituencies
SELECT const_no, fetched_at, margin
FROM snapshots
WHERE const_no BETWEEN 149 AND 168
ORDER BY const_no, fetched_at;
```

### Real-time Alerts

**Webhook integration for margin flips:**
```go
// Add to parseHTML() in main.go
if previousLeader[row.ConstNo] != "" && previousLeader[row.ConstNo] != row.LeadingParty {
    // Send alert
    payload := fmt.Sprintf("FLIP: %s now leading in %s", row.LeadingParty, row.Constituency)
    http.Post("https://hooks.slack.com/...", "application/json",
              bytes.NewBuffer([]byte(payload)))
}
previousLeader[row.ConstNo] = row.LeadingParty
```

### Grafana Dashboard

**Prometheus exporter (add to main.go):**
```go
import "github.com/prometheus/client_golang/prometheus"

var (
    bjpLeading = prometheus.NewGauge(prometheus.GaugeOpts{
        Name: "wb_elections_bjp_leading_total",
    })
    tmcLeading = prometheus.NewGauge(prometheus.GaugeOpts{
        Name: "wb_elections_tmc_leading_total",
    })
)

func updateMetrics() {
    // Count and update gauges
    bjpLeading.Set(float64(bjpCount))
    tmcLeading.Set(float64(tmcCount))
}
```

### Historical Replay

**Replay data at 10x speed:**
```go
func replayHistory(pageNum int, speedMultiplier float64) {
    snaps, _ := allSnapshots(pageNum)
    for i := 1; i < len(snaps); i++ {
        prev := snaps[i-1].FetchedAt
        curr := snaps[i].FetchedAt
        delay := curr.Sub(prev).Seconds() / speedMultiplier
        time.Sleep(time.Duration(delay) * time.Second)
        // Emit snapshot to websocket/SSE
        broadcastSnapshot(snaps[i])
    }
}
```

---

## Monitoring & Observability

### Logs

**Log Levels:**
- `[cycle]` - Scraping cycle events
- `[ok]` - Successful page fetch
- `[error]` - HTTP errors, parse failures

**Example Log Output:**
```
2026/05/05 10:56:50.956130 ECI scraper — base 1m + jitter 0-1m | HTTP :8080
2026/05/05 10:56:50.956680 [cycle] Starting fetch of 15 pages
2026/05/05 10:56:51.169709 [ok] page 01 — 20 rows
2026/05/05 10:56:51.180245 [error] page 02: HTTP 503 for page 2
2026/05/05 10:58:15.123456 [scheduler] Next run in 1m47s
```

### Health Checks

**Add health endpoint:**
```go
mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
    // Check if data exists
    if _, err := os.Stat(filepath.Join(outputDir, "page_01.ndjson")); err != nil {
        http.Error(w, "No data", http.StatusServiceUnavailable)
        return
    }
    json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
})
```

**Kubernetes liveness probe:**
```yaml
livenessProbe:
  httpGet:
    path: /health
    port: 8080
  initialDelaySeconds: 30
  periodSeconds: 10
```

## License

This project is for educational and informational purposes. Election data is sourced from the official Election Commission of India portal.

## Disclaimer

This is an unofficial scraper. For official results, please visit [results.eci.gov.in](https://results.eci.gov.in/).

## Contributing

Contributions are welcome! Please open an issue or submit a pull request.

## Troubleshooting

**Dashboard shows "No data yet"**
- Wait 1-2 minutes for the first scraping cycle to complete
- Check logs: `docker-compose logs -f` or terminal output

**HTTP timeout errors**
- ECI servers may be under heavy load during counting
- Scraper will retry on next cycle automatically

**Port 8080 already in use**
- Change `listenAddr` in main.go or map a different port in docker-compose.yml
