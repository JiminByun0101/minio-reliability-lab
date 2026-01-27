package internal

import (
	"fmt"
	"os"
	"log"
	"regexp"
	"strconv"
	"strings"
)

type WarpSummary struct {
	Errors 					 	  int

	AvgThroughputMiB	  float64
 	AvgOpsPerSec    	  float64

	WindowThroughputMiB map[string]float64
	LatencyMs 					map[string]float64
}

var (
	reErrs = regexp.MustCompile(`Errs:\s*([0-9]+)`)

	reAvg = regexp.MustCompile(
		`\* Average:\s*([0-9]+(\.[0-9]+)?)\s*MiB/s,\s*([0-9]+(\.[0-9]+)?)\s*obj/s`,
	)

	reWinFastest = regexp.MustCompile(`\* Fastest:\s*([0-9]+(\.[0-9]+)?)\s*([KMG]iB)/s`)
 	reWinMedian  = regexp.MustCompile(`\* 50%\s*Median:\s*([0-9]+(\.[0-9]+)?)\s*([KMG]iB)/s`)
 	reWinSlowest = regexp.MustCompile(`\* Slowest:\s*([0-9]+(\.[0-9]+)?)\s*([KMG]iB)/s`)

	reReqs = regexp.MustCompile(
    `\* Reqs:\s*Avg:\s*([0-9]+(\.[0-9]+)?)(ms|s),\s*` +
    `50%:\s*([0-9]+(\.[0-9]+)?)(ms|s),\s*` +
    `90%:\s*([0-9]+(\.[0-9]+)?)(ms|s),\s*` +
    `99%:\s*([0-9]+(\.[0-9]+)?)(ms|s),\s*` +
    `Fastest:\s*([0-9]+(\.[0-9]+)?)(ms|s),\s*` +
    `Slowest:\s*([0-9]+(\.[0-9]+)?)(ms|s)`,
  )
)

func ParseWarpPutSummary(stdout string) (WarpSummary, error) {
	s := WarpSummary{
		WindowThroughputMiB: map[string]float64{},
		LatencyMs: 					 map[string]float64{},
	}

	if os.Getenv("DEBUG_WARP_PARSER") == "1" {
    log.Printf("[parser] raw warp output:\n%s", stdout)
	}

	// 0) Errs (optional — missing means zero)
	log.Printf("[parser] parsing Errs")
	if m := reErrs.FindStringSubmatch(stdout); len(m) == 2 {
		errs, err := strconv.Atoi(strings.TrimSpace(m[1]))
		if err != nil {
			return s, fmt.Errorf("parse failed: bad Errs value %q", m[1])
		}
		s.Errors = errs
		log.Printf("[parser] Errs=%d", errs)
	} else {
		s.Errors = 0
		log.Printf("[parser] Errs not present in warp output, defaulting to 0")
	}

	// 1) Average throughput/ops (required)
	log.Printf("[parser] parsing Average throughput")
	avg := reAvg.FindStringSubmatch(stdout)
	if len(avg) < 5 {
		log.Printf("[parser] Average line not found")
		return s, fmt.Errorf("parse failed: missing average line (* Average: ... MiB/s, ... obj/s)")
	}
	var err error
	s.AvgThroughputMiB, err = parseFloat(avg[1])
	if err != nil {
		return s, fmt.Errorf("parse failed: bad avg throughput: %w", err)
	}
	s.AvgOpsPerSec, err = parseFloat(avg[3])
 	if err != nil {
  	return s, fmt.Errorf("parse failed: bad avg ops/s: %w", err)
	}

 	log.Printf(
    "[parser] AvgThroughput=%.2f MiB/s AvgOps=%.2f ops/s",
    s.AvgThroughputMiB,
    s.AvgOpsPerSec,
	)
 
	// 2) Windowed throughput (optional)
	log.Printf("[parser] parsing windowed throughput")
 	if m:= reWinFastest.FindStringSubmatch(stdout); len(m) >= 4 {
		v, convErr := toMiBps(m[1], m[3])
		if convErr != nil {
			return s, fmt.Errorf("parse failed: bad fastest window throughput: %w", convErr)
		}
		s.WindowThroughputMiB["fastest"] = v
		log.Printf("[parser] fastest=%.2f MiB/s", v)
	}
	if m := reWinMedian.FindStringSubmatch(stdout); len(m) >= 4 {
		v, convErr := toMiBps(m[1], m[3])
		if convErr != nil {
			return s, fmt.Errorf("parse failed: bad median window throughput: %w", convErr)
		}
		s.WindowThroughputMiB["median"] = v
		log.Printf("[parser] median=%.2f MiB/s", v)
	}
	if m := reWinSlowest.FindStringSubmatch(stdout); len(m) >= 4 {
		v, convErr := toMiBps(m[1], m[3])
		if convErr != nil {
			return s, fmt.Errorf("parse failed: bad slowest window throughput: %w", convErr)
		}
		s.WindowThroughputMiB["slowest"] = v
		log.Printf("[parser] slowest=%.2f MiB/s", v)
	}

	// 3) Latency distribution (required)
	log.Printf("[parser] parsing latency distribution")
	req := reReqs.FindStringSubmatch(stdout)
	if len(req) < 19 {
		log.Printf("[parser] latency line not found")
		return s, fmt.Errorf("parse failed: missing latency line (* Reqs: Avg: ... 50%%: ... 99%%: ...)")
	}

	// Group index map:
 	// Avg(v,unit)=1,3 ; p50=4,6 ; p90=7,9 ; p99=10,12 ; fastest=13,15 ; slowest=16,18
	s.LatencyMs["avg"], err = toMs(req[1], req[3])
	if err != nil {
		return s, fmt.Errorf("parse failed: bad avg latency: %w", err)
	}
	s.LatencyMs["p50"], err = toMs(req[4], req[6])
	if err != nil {
		return s, fmt.Errorf("parse failed: bad p50 latency: %w", err)
	}
	s.LatencyMs["p90"], err = toMs(req[7], req[9])
	if err != nil {
		return s, fmt.Errorf("parse failed: bad p90 latency: %w", err)
	}
	s.LatencyMs["p99"], err = toMs(req[10], req[12])
	if err != nil {
		return s, fmt.Errorf("parse failed: bad p99 latency: %w", err)
	}
	s.LatencyMs["fastest"], err = toMs(req[13], req[15])
	if err != nil {
		return s, fmt.Errorf("parse failed: bad fastest latency: %w", err)
	}
	s.LatencyMs["slowest"], err = toMs(req[16], req[18])
	if err != nil {
		return s, fmt.Errorf("parse failed: bad slowest latency: %w", err)
	}
	log.Printf(
    "[parser] latency ms avg=%.2f p50=%.2f p90=%.2f p99=%.2f",
    s.LatencyMs["avg"],
    s.LatencyMs["p50"],
    s.LatencyMs["p90"],
    s.LatencyMs["p99"],
	)

	log.Printf("[parser] parse completed successfully")
	return s, nil

}

func parseFloat(s string) (float64, error) {
	return strconv.ParseFloat(strings.TrimSpace(s), 64)
}

func toMiBps(val string, unit string) (float64, error) {
	v, err := parseFloat(val)
	if err != nil {
		return 0, err
	}
	switch strings.TrimSpace(unit) {
	case "KiB":
		return v / 1024.0, nil
	case "MiB":
		return v, nil
	case "GiB":
		return v * 1024.0, nil
	default:
		return 0, fmt.Errorf("unknown throughput unit: %q", unit)
	}
}

func toMs(val string, unit string) (float64, error) {
	v, err := parseFloat(val)
	if err != nil {
		return 0, err
	}
	switch strings.TrimSpace(unit) {
	case "ms":
		return v, nil
	case "s":
		return v * 1000.0, nil
	default:
		return 0, fmt.Errorf("unknown latency unit: %q", unit)
	}
}
