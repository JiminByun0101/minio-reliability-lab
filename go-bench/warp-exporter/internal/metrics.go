package internal

import (
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

type Metrics struct {
	PutThroughputMiB				prometheus.Gauge
	PutOpsPerSec						prometheus.Gauge

	PutThroughputWindowMiB	*prometheus.GaugeVec // window=fastest|median|slowest
	PutLatencyMs						*prometheus.GaugeVec // stat=avg|p50|p90|p99|fastest|slowest
	
	PutLastSuccess					prometheus.Gauge
	PutLastRunUnixTime			prometheus.Gauge
	PutLastRunDurationSecs	prometheus.Gauge
}

func NewMetrics(reg prometheus.Registerer) *Metrics {
	m := &Metrics{
		PutThroughputMiB: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "minio_warp_put_throughput_mib_per_sec",
   		Help: "Warp PUT average throughput in MiB/s",
		}),
		PutOpsPerSec: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "minio_warp_put_ops_per_sec",
   		Help: "Warp PUT average operations per second",
		}),
		PutThroughputWindowMiB: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "minio_warp_put_throughput_mib_per_sec_window",
   		Help: "Warp PUT throughput per 1s window slice in MiB/s",
		}, []string{"window"}),
		PutLatencyMs: prometheus.NewGaugeVec(prometheus.GaugeOpts{
			Name: "minio_warp_put_latency_ms",
   		Help: "Warp PUT latency in milliseconds",
		}, []string{"stat"}),

		PutLastSuccess: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "minio_warp_put_last_success",
   		Help: "1 if last PUT run succeeded (exit=0, parse ok, errs=0), else 0",
		}),
		PutLastRunUnixTime: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "minio_warp_put_last_run_unixtime",
   		Help: "Unix time when last PUT run finished",
		}),
		PutLastRunDurationSecs: prometheus.NewGauge(prometheus.GaugeOpts{
			Name: "minio_warp_put_last_run_duration_seconds",
   		Help: "Wall-clock duration of last PUT run in seconds",
		}),
	}

	reg.MustRegister(
		m.PutThroughputMiB,
		m.PutOpsPerSec,
		m.PutThroughputWindowMiB,
		m.PutLatencyMs,
		m.PutLastSuccess,
		m.PutLastRunUnixTime,
		m.PutLastRunDurationSecs,
	)
	return m
}

func (m *Metrics) MarkPutRun(success bool, finishedAt time.Time, runDuration time.Duration) {
	if success {
		m.PutLastSuccess.Set(1)
	} else {
		m.PutLastSuccess.Set(0)
	}
	m.PutLastRunUnixTime.Set(float64(finishedAt.Unix()))
	m.PutLastRunDurationSecs.Set(runDuration.Seconds())
}

func (m *Metrics) UpdatePut(summary WarpSummary) {
	m.PutThroughputMiB.Set(summary.AvgThroughputMiB)
	m.PutOpsPerSec.Set(summary.AvgOpsPerSec)

	for _, w := range []string{"fastest", "median", "slowest"} {
		if v, ok := summary.WindowThroughputMiB[w]; ok {
			m.PutThroughputWindowMiB.WithLabelValues(w).Set(v)
		}
	}

	for _, stat := range []string{"avg", "p50", "p90", "p99", "fastest", "slowest"} {
		if v, ok := summary.LatencyMs[stat]; ok {
			m.PutLatencyMs.WithLabelValues(stat).Set(v)
		}
	}
}