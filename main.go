package main

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"math/rand"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"
)

const (
	baseURL       = "https://results.eci.gov.in/ResultAcGenMay2026/statewiseS25%d.htm"
	totalPages    = 15
	intervalSecs  = 600 // 10 minutes base
	jitterMinSecs = 300 // 5 minutes
	jitterMaxSecs = 600 // 10 minutes
	outputDir     = "data"
	listenAddr    = ":8080"
)

var httpClient = &http.Client{Timeout: 30 * time.Second}

// constituencyDistrict maps const_no → district name (WB Delimitation Commission)
var constituencyDistrict = map[string]string{
	"1": "Cooch Behar", "2": "Cooch Behar", "3": "Cooch Behar", "4": "Cooch Behar",
	"5": "Cooch Behar", "6": "Cooch Behar", "7": "Cooch Behar", "8": "Cooch Behar", "9": "Cooch Behar",
	"10": "Alipurduar", "11": "Alipurduar", "12": "Alipurduar", "13": "Alipurduar", "14": "Alipurduar",
	"15": "Jalpaiguri", "16": "Jalpaiguri", "17": "Jalpaiguri", "18": "Jalpaiguri", "19": "Jalpaiguri",
	"20": "Jalpaiguri", "21": "Jalpaiguri",
	"22": "Kalimpong",
	"23": "Darjeeling", "24": "Darjeeling", "25": "Darjeeling", "26": "Darjeeling", "27": "Darjeeling",
	"28": "Uttar Dinajpur", "29": "Uttar Dinajpur", "30": "Uttar Dinajpur", "31": "Uttar Dinajpur",
	"32": "Uttar Dinajpur", "33": "Uttar Dinajpur", "34": "Uttar Dinajpur", "35": "Uttar Dinajpur", "36": "Uttar Dinajpur",
	"37": "Dakshin Dinajpur", "38": "Dakshin Dinajpur", "39": "Dakshin Dinajpur", "40": "Dakshin Dinajpur",
	"41": "Dakshin Dinajpur", "42": "Dakshin Dinajpur",
	"43": "Malda", "44": "Malda", "45": "Malda", "46": "Malda", "47": "Malda", "48": "Malda",
	"49": "Malda", "50": "Malda", "51": "Malda", "52": "Malda", "53": "Malda", "54": "Malda",
	"55": "Murshidabad", "56": "Murshidabad", "57": "Murshidabad", "58": "Murshidabad", "59": "Murshidabad",
	"60": "Murshidabad", "61": "Murshidabad", "62": "Murshidabad", "63": "Murshidabad", "64": "Murshidabad",
	"65": "Murshidabad", "66": "Murshidabad", "67": "Murshidabad", "68": "Murshidabad", "69": "Murshidabad",
	"70": "Murshidabad", "71": "Murshidabad", "72": "Murshidabad", "73": "Murshidabad", "74": "Murshidabad",
	"75": "Murshidabad", "76": "Murshidabad",
	"77": "Nadia", "78": "Nadia", "79": "Nadia", "80": "Nadia", "81": "Nadia", "82": "Nadia",
	"83": "Nadia", "84": "Nadia", "85": "Nadia", "86": "Nadia", "87": "Nadia", "88": "Nadia",
	"89": "Nadia", "90": "Nadia", "91": "Nadia", "92": "Nadia", "93": "Nadia",
	"94": "North 24 Parganas", "95": "North 24 Parganas", "96": "North 24 Parganas", "97": "North 24 Parganas",
	"98": "North 24 Parganas", "99": "North 24 Parganas", "100": "North 24 Parganas", "101": "North 24 Parganas",
	"102": "North 24 Parganas", "103": "North 24 Parganas", "104": "North 24 Parganas", "105": "North 24 Parganas",
	"106": "North 24 Parganas", "107": "North 24 Parganas", "108": "North 24 Parganas", "109": "North 24 Parganas",
	"110": "North 24 Parganas", "111": "North 24 Parganas", "112": "North 24 Parganas", "113": "North 24 Parganas",
	"114": "North 24 Parganas", "115": "North 24 Parganas", "116": "North 24 Parganas", "117": "North 24 Parganas",
	"118": "North 24 Parganas", "119": "North 24 Parganas", "120": "North 24 Parganas", "121": "North 24 Parganas",
	"122": "North 24 Parganas", "123": "North 24 Parganas", "124": "North 24 Parganas", "125": "North 24 Parganas",
	"126": "North 24 Parganas",
	"127": "South 24 Parganas", "128": "South 24 Parganas", "129": "South 24 Parganas", "130": "South 24 Parganas",
	"131": "South 24 Parganas", "132": "South 24 Parganas", "133": "South 24 Parganas", "134": "South 24 Parganas",
	"135": "South 24 Parganas", "136": "South 24 Parganas", "137": "South 24 Parganas", "138": "South 24 Parganas",
	"139": "South 24 Parganas", "140": "South 24 Parganas", "141": "South 24 Parganas", "142": "South 24 Parganas",
	"143": "South 24 Parganas", "144": "South 24 Parganas", "145": "South 24 Parganas", "146": "South 24 Parganas",
	"147": "South 24 Parganas", "148": "South 24 Parganas",
	"149": "Kolkata", "150": "Kolkata", "151": "South 24 Parganas", "152": "Kolkata", "153": "Kolkata",
	"154": "Kolkata", "155": "South 24 Parganas", "156": "South 24 Parganas", "157": "Kolkata", "158": "Kolkata",
	"159": "Kolkata", "160": "Kolkata", "161": "Kolkata", "162": "Kolkata", "163": "Kolkata", "164": "Kolkata",
	"165": "Kolkata", "166": "Kolkata", "167": "Kolkata", "168": "Kolkata",
	"169": "Howrah", "170": "Howrah", "171": "Howrah", "172": "Howrah", "173": "Howrah", "174": "Howrah",
	"175": "Howrah", "176": "Howrah", "177": "Howrah", "178": "Howrah", "179": "Howrah", "180": "Howrah",
	"181": "Howrah", "182": "Howrah", "183": "Howrah", "184": "Howrah",
	"185": "Hooghly", "186": "Hooghly", "187": "Hooghly", "188": "Hooghly", "189": "Hooghly", "190": "Hooghly",
	"191": "Hooghly", "192": "Hooghly", "193": "Hooghly", "194": "Hooghly", "195": "Hooghly", "196": "Hooghly",
	"197": "Hooghly", "198": "Hooghly", "199": "Hooghly", "200": "Hooghly", "201": "Hooghly", "202": "Hooghly",
	"203": "Purba Medinipur", "204": "Purba Medinipur", "205": "Purba Medinipur", "206": "Purba Medinipur",
	"207": "Purba Medinipur", "208": "Purba Medinipur", "209": "Purba Medinipur", "210": "Purba Medinipur",
	"211": "Purba Medinipur", "212": "Purba Medinipur", "213": "Purba Medinipur", "214": "Purba Medinipur",
	"215": "Purba Medinipur", "216": "Purba Medinipur", "217": "Purba Medinipur", "218": "Purba Medinipur",
	"219": "Paschim Medinipur", "220": "Paschim Medinipur", "221": "Jhargram", "222": "Jhargram",
	"223": "Paschim Medinipur", "224": "Paschim Medinipur", "225": "Paschim Medinipur", "226": "Paschim Medinipur",
	"227": "Paschim Medinipur", "228": "Paschim Medinipur", "229": "Paschim Medinipur", "230": "Paschim Medinipur",
	"231": "Paschim Medinipur", "232": "Paschim Medinipur", "233": "Paschim Medinipur", "234": "Paschim Medinipur",
	"235": "Paschim Medinipur", "236": "Paschim Medinipur", "237": "Jhargram",
	"238": "Purulia", "239": "Purulia", "240": "Purulia", "241": "Purulia", "242": "Purulia",
	"243": "Purulia", "244": "Purulia", "245": "Purulia", "246": "Purulia",
	"247": "Bankura", "248": "Bankura", "249": "Bankura", "250": "Bankura", "251": "Bankura",
	"252": "Bankura", "253": "Bankura", "254": "Bankura", "255": "Bankura", "256": "Bankura",
	"257": "Bankura", "258": "Bankura",
	"259": "Purba Bardhaman", "260": "Purba Bardhaman", "261": "Purba Bardhaman", "262": "Purba Bardhaman",
	"263": "Purba Bardhaman", "264": "Purba Bardhaman", "265": "Purba Bardhaman", "266": "Purba Bardhaman",
	"267": "Purba Bardhaman", "268": "Purba Bardhaman", "269": "Purba Bardhaman", "270": "Purba Bardhaman",
	"271": "Purba Bardhaman", "272": "Purba Bardhaman", "273": "Purba Bardhaman", "274": "Purba Bardhaman",
	"275": "Paschim Bardhaman", "276": "Paschim Bardhaman", "277": "Paschim Bardhaman", "278": "Paschim Bardhaman",
	"279": "Paschim Bardhaman", "280": "Paschim Bardhaman", "281": "Paschim Bardhaman", "282": "Paschim Bardhaman",
	"283": "Paschim Bardhaman",
	"284": "Birbhum", "285": "Birbhum", "286": "Birbhum", "287": "Birbhum", "288": "Birbhum",
	"289": "Birbhum", "290": "Birbhum", "291": "Birbhum", "292": "Birbhum", "293": "Birbhum", "294": "Birbhum",
}

// ConstituencyResult maps exactly to one row of the ECI table.
type ConstituencyResult struct {
	Constituency      string `json:"constituency"`
	ConstNo           string `json:"const_no"`
	District          string `json:"district"`
	LeadingCandidate  string `json:"leading_candidate"`
	LeadingParty      string `json:"leading_party"`
	TrailingCandidate string `json:"trailing_candidate"`
	TrailingParty     string `json:"trailing_party"`
	Margin            string `json:"margin"`
	Round             string `json:"round"`
	Status            string `json:"status"`
}

// PageSnapshot is one timestamped fetch of a state page.
type PageSnapshot struct {
	FetchedAt time.Time            `json:"fetched_at"`
	PageNum   int                  `json:"page_num"`
	URL       string               `json:"url"`
	Rows      []ConstituencyResult `json:"rows"`
}

// --- Scraper ---

func fetchPage(pageNum int) (*PageSnapshot, error) {
	url := fmt.Sprintf(baseURL, pageNum)

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("accept", "text/html,application/xhtml+xml,application/xml;q=0.9,*/*;q=0.8")
	req.Header.Set("accept-language", "en-GB,en-US;q=0.9,en;q=0.8")
	req.Header.Set("user-agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/147.0.0.0 Safari/537.36")
	req.Header.Set("referer", "https://results.eci.gov.in/ResultAcGenMay2026/")

	resp, err := httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("HTTP %d for page %d", resp.StatusCode, pageNum)
	}

	rows := parseHTML(resp.Body)

	return &PageSnapshot{
		FetchedAt: time.Now().UTC(),
		PageNum:   pageNum,
		URL:       url,
		Rows:      rows,
	}, nil
}

// parseHTML extracts rows from the ECI results table.
// Columns: Constituency | Const.No | Leading Candidate | Leading Party | Trailing Candidate | Trailing Party | Margin | Round | Status
func parseHTML(r io.Reader) []ConstituencyResult {
	doc, err := html.Parse(r)
	if err != nil {
		return nil
	}

	var rows []ConstituencyResult
	var walk func(*html.Node)
	walk = func(n *html.Node) {
		if n.Type == html.ElementNode && n.Data == "tr" {
			cells := extractCells(n)
			if len(cells) >= 9 {
				// Skip header rows (first cell would be "Constituency" text)
				if strings.EqualFold(cells[0], "constituency") {
					goto next
				}
				// Skip summary/status rows that don't have a const number
				if _, err := strconv.Atoi(strings.TrimSpace(cells[1])); err != nil {
					goto next
				}
				rows = append(rows, ConstituencyResult{
					Constituency:      cells[0],
					ConstNo:           cells[1],
					District:          constituencyDistrict[cells[1]],
					LeadingCandidate:  cells[2],
					LeadingParty:      cleanParty(cells[3]),
					TrailingCandidate: cells[4],
					TrailingParty:     cleanParty(cells[5]),
					Margin:            cells[6],
					Round:             cells[7],
					Status:            cells[8],
				})
			}
		}
	next:
		for c := n.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(doc)
	return rows
}

func extractCells(tr *html.Node) []string {
	var cells []string
	for n := tr.FirstChild; n != nil; n = n.NextSibling {
		if n.Type == html.ElementNode && (n.Data == "td" || n.Data == "th") {
			cells = append(cells, strings.TrimSpace(textContent(n)))
		}
	}
	return cells
}

func textContent(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	var sb strings.Builder
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		sb.WriteString(textContent(c))
	}
	return sb.String()
}

// cleanParty strips junk text the ECI site appends after the party name
// e.g. "Bharatiya Janata PartyiParty Wise State TrendsLeading In:184..."
func cleanParty(s string) string {
	// The real party name ends before the lowercase 'i' tooltip artifact
	if idx := strings.Index(s, "iParty"); idx > 0 {
		s = s[:idx]
	}
	return strings.TrimSpace(s)
}

func appendSnapshot(snap *PageSnapshot) error {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return err
	}
	fname := filepath.Join(outputDir, fmt.Sprintf("page_%02d.ndjson", snap.PageNum))
	f, err := os.OpenFile(fname, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}
	defer f.Close()
	return json.NewEncoder(f).Encode(snap)
}

func runCycle() {
	log.Printf("[cycle] Starting fetch of %d pages", totalPages)
	for i := 1; i <= totalPages; i++ {
		snap, err := fetchPage(i)
		if err != nil {
			log.Printf("[error] page %d: %v", i, err)
			continue
		}
		if err := appendSnapshot(snap); err != nil {
			log.Printf("[error] writing page %d: %v", i, err)
			continue
		}
		log.Printf("[ok] page %02d — %d rows", i, len(snap.Rows))
		time.Sleep(time.Duration(500+rand.Intn(1000)) * time.Millisecond)
	}
	log.Printf("[cycle] Done")
}

func nextWait() time.Duration {
	jitter := jitterMinSecs + rand.Intn(jitterMaxSecs-jitterMinSecs+1)
	return time.Duration(intervalSecs+jitter) * time.Second
}

// --- API ---

// GET /api/all — latest rows from all pages merged, with fetched_at
func handleAll(w http.ResponseWriter, r *http.Request) {
	type Response struct {
		FetchedAt time.Time            `json:"fetched_at"`
		Rows      []ConstituencyResult `json:"rows"`
	}
	var allRows []ConstituencyResult
	var latestFetch time.Time
	seen := map[string]bool{}
	for i := 1; i <= totalPages; i++ {
		snap := lastSnapshot(i)
		if snap == nil {
			continue
		}
		if snap.FetchedAt.After(latestFetch) {
			latestFetch = snap.FetchedAt
		}
		for _, row := range snap.Rows {
			if !seen[row.ConstNo] {
				seen[row.ConstNo] = true
				allRows = append(allRows, row)
			}
		}
	}
	writeJSON(w, Response{FetchedAt: latestFetch, Rows: allRows})
}

// GET /api/history?const_no=57 — signed margin trend for one constituency.
// SignedMargin is positive when LeadingParty leads, negative when it trails
// relative to the first-seen leading party — so flips show as zero-crossings.
func handleHistory(w http.ResponseWriter, r *http.Request) {
	constNo := r.URL.Query().Get("const_no")
	if constNo == "" {
		http.Error(w, "missing const_no", http.StatusBadRequest)
		return
	}
	type Point struct {
		FetchedAt     time.Time `json:"fetched_at"`
		LeadingParty  string    `json:"leading_party"`
		TrailingParty string    `json:"trailing_party"`
		Margin        int       `json:"margin"`
		SignedMargin  int       `json:"signed_margin"` // +ve = refParty leads, -ve = refParty trails
		Round         string    `json:"round"`
		Status        string    `json:"status"`
	}

	// roundMap: round string -> latest Point for that round
	type roundEntry struct {
		FetchedAt time.Time
		Point     Point
	}
	roundMap := map[string]roundEntry{}

	for i := 1; i <= totalPages; i++ {
		snaps, err := allSnapshots(i)
		if err != nil {
			continue
		}
		for _, snap := range snaps {
			for _, row := range snap.Rows {
				if row.ConstNo != constNo {
					continue
				}
				margin, _ := strconv.Atoi(strings.ReplaceAll(row.Margin, ",", ""))
				// Sign is determined per-point by who is leading:
				// BJP leading → positive, TMC leading → negative, others → positive
				lp := strings.ToLower(row.LeadingParty)
				signed := margin
				if strings.Contains(lp, "trinamool") {
					signed = -margin
				}
				p := Point{
					FetchedAt:     snap.FetchedAt,
					LeadingParty:  row.LeadingParty,
					TrailingParty: row.TrailingParty,
					Margin:        margin,
					SignedMargin:  signed,
					Round:         row.Round,
					Status:        row.Status,
				}
				// Keep the latest fetch for each round
				if existing, ok := roundMap[row.Round]; !ok || snap.FetchedAt.After(existing.FetchedAt) {
					roundMap[row.Round] = roundEntry{FetchedAt: snap.FetchedAt, Point: p}
				}
				break
			}
		}
	}

	// Sort rounds numerically (format is "N/Total" e.g. "4/21")
	type roundKey struct {
		num   int
		round string
	}
	var keys []roundKey
	for k := range roundMap {
		num := 0
		fmt.Sscanf(strings.SplitN(k, "/", 2)[0], "%d", &num)
		keys = append(keys, roundKey{num: num, round: k})
	}
	sort.Slice(keys, func(i, j int) bool { return keys[i].num < keys[j].num })

	var points []Point
	for _, k := range keys {
		points = append(points, roundMap[k.round].Point)
	}
	writeJSON(w, points)
}

func lastSnapshot(pageNum int) *PageSnapshot {
	fname := filepath.Join(outputDir, fmt.Sprintf("page_%02d.ndjson", pageNum))
	f, err := os.Open(fname)
	if err != nil {
		return nil
	}
	defer f.Close()
	var last *PageSnapshot
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 2<<20), 2<<20)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var s PageSnapshot
		if json.Unmarshal(line, &s) == nil {
			last = &s
		}
	}
	return last
}

func allSnapshots(pageNum int) ([]PageSnapshot, error) {
	fname := filepath.Join(outputDir, fmt.Sprintf("page_%02d.ndjson", pageNum))
	f, err := os.Open(fname)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	var snaps []PageSnapshot
	scanner := bufio.NewScanner(f)
	scanner.Buffer(make([]byte, 2<<20), 2<<20)
	for scanner.Scan() {
		line := scanner.Bytes()
		if len(line) == 0 {
			continue
		}
		var s PageSnapshot
		if json.Unmarshal(line, &s) == nil {
			snaps = append(snaps, s)
		}
	}
	return snaps, nil
}

// GET /api/districts — party tally grouped by district
func handleDistricts(w http.ResponseWriter, r *http.Request) {
	type DistrictRow struct {
		District   string `json:"district"`
		Total      int    `json:"total"`
		BJPLeading int    `json:"bjp_leading"`
		BJPWon     int    `json:"bjp_won"`
		TMCLeading int    `json:"tmc_leading"`
		TMCWon     int    `json:"tmc_won"`
		OtherLead  int    `json:"other_leading"`
		OtherWon   int    `json:"other_won"`
	}

	tally := map[string]*DistrictRow{}
	seen := map[string]bool{}

	for i := 1; i <= totalPages; i++ {
		snap := lastSnapshot(i)
		if snap == nil {
			continue
		}
		for _, row := range snap.Rows {
			if seen[row.ConstNo] {
				continue
			}
			seen[row.ConstNo] = true
			district, ok := constituencyDistrict[row.ConstNo]
			if !ok {
				district = "Unknown"
			}
			if tally[district] == nil {
				tally[district] = &DistrictRow{District: district}
			}
			d := tally[district]
			d.Total++
			lp := strings.ToLower(row.LeadingParty)
			sl := strings.ToLower(row.Status)
			won := strings.Contains(sl, "won") || strings.Contains(sl, "declared")
			switch {
			case strings.Contains(lp, "bharatiya janata"):
				if won {
					d.BJPWon++
				} else {
					d.BJPLeading++
				}
			case strings.Contains(lp, "trinamool"):
				if won {
					d.TMCWon++
				} else {
					d.TMCLeading++
				}
			default:
				if won {
					d.OtherWon++
				} else {
					d.OtherLead++
				}
			}
		}
	}

	var rows []*DistrictRow
	for _, v := range tally {
		rows = append(rows, v)
	}
	sort.Slice(rows, func(i, j int) bool { return rows[i].District < rows[j].District })
	writeJSON(w, rows)
}

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Access-Control-Allow-Origin", "*")
	json.NewEncoder(w).Encode(v)
}

// --- Main ---

func main() {
	log.SetFlags(log.Ldate | log.Ltime | log.Lmicroseconds)
	log.Printf("ECI scraper — base %dm + jitter %d-%dm | HTTP %s",
		intervalSecs/60, jitterMinSecs/60, jitterMaxSecs/60, listenAddr)

	go func() {
		runCycle()
		for {
			wait := nextWait()
			log.Printf("[scheduler] Next run in %v", wait.Round(time.Second))
			time.Sleep(wait)
			runCycle()
		}
	}()

	mux := http.NewServeMux()
	mux.HandleFunc("/api/all", handleAll)
	mux.HandleFunc("/api/history", handleHistory)
	mux.HandleFunc("/api/districts", handleDistricts)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "index.html")
	})

	log.Printf("SPA at http://localhost%s", listenAddr)
	if err := http.ListenAndServe(listenAddr, mux); err != nil {
		log.Fatal(err)
	}
}
