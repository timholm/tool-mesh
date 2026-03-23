package observability

import (
	"encoding/json"
	"sync"
	"sync/atomic"
	"time"
)

// Counter is a monotonically increasing integer metric.
type Counter struct {
	name  string
	value int64
}

// Inc increments the counter by 1.
func (c *Counter) Inc() { atomic.AddInt64(&c.value, 1) }

// Add increments the counter by delta.
func (c *Counter) Add(delta int64) { atomic.AddInt64(&c.value, delta) }

// Value returns the current counter value.
func (c *Counter) Value() int64 { return atomic.LoadInt64(&c.value) }

// Histogram tracks the distribution of a numeric metric.
type Histogram struct {
	mu      sync.Mutex
	name    string
	count   int64
	sum     float64
	min     float64
	max     float64
	buckets []histogramBucket
}

type histogramBucket struct {
	Upper    float64 `json:"le"`
	Count    int64   `json:"count"`
}

// Observe records a single measurement.
func (h *Histogram) Observe(value float64) {
	h.mu.Lock()
	defer h.mu.Unlock()

	h.count++
	h.sum += value
	if h.count == 1 || value < h.min {
		h.min = value
	}
	if value > h.max {
		h.max = value
	}
	for i := range h.buckets {
		if value <= h.buckets[i].Upper {
			h.buckets[i].Count++
		}
	}
}

// Stats returns a snapshot of histogram statistics.
func (h *Histogram) Stats() HistogramStats {
	h.mu.Lock()
	defer h.mu.Unlock()

	var avg float64
	if h.count > 0 {
		avg = h.sum / float64(h.count)
	}
	return HistogramStats{
		Name:  h.name,
		Count: h.count,
		Sum:   h.sum,
		Min:   h.min,
		Max:   h.max,
		Avg:   avg,
	}
}

// HistogramStats is a snapshot of a histogram.
type HistogramStats struct {
	Name  string  `json:"name"`
	Count int64   `json:"count"`
	Sum   float64 `json:"sum"`
	Min   float64 `json:"min"`
	Max   float64 `json:"max"`
	Avg   float64 `json:"avg"`
}

// Gauge holds a floating-point value that can go up or down.
type Gauge struct {
	mu    sync.Mutex
	name  string
	value float64
}

// Set assigns the gauge value.
func (g *Gauge) Set(v float64) {
	g.mu.Lock()
	g.value = v
	g.mu.Unlock()
}

// Value returns the current gauge value.
func (g *Gauge) Value() float64 {
	g.mu.Lock()
	defer g.mu.Unlock()
	return g.value
}

// Metrics is the central registry of all metrics.
type Metrics struct {
	mu         sync.RWMutex
	counters   map[string]*Counter
	histograms map[string]*Histogram
	gauges     map[string]*Gauge

	// Pre-registered tool-mesh metrics
	ToolCallsTotal    *Counter
	ToolCallErrors    *Counter
	ToolCallDuration  *Histogram
	ToolsRegistered   *Gauge
	CacheHits         *Counter
	CacheMisses       *Counter
	RateLimitDrops    *Counter
}

// NewMetrics creates and initialises a Metrics registry with standard buckets.
func NewMetrics() *Metrics {
	defaultBuckets := []float64{5, 10, 25, 50, 100, 250, 500, 1000, 2500, 5000}

	m := &Metrics{
		counters:   make(map[string]*Counter),
		histograms: make(map[string]*Histogram),
		gauges:     make(map[string]*Gauge),
	}

	m.ToolCallsTotal = m.Counter("tool_calls_total")
	m.ToolCallErrors = m.Counter("tool_call_errors")
	m.ToolCallDuration = m.Histogram("tool_call_duration_ms", defaultBuckets)
	m.ToolsRegistered = m.Gauge("tools_registered")
	m.CacheHits = m.Counter("cache_hits")
	m.CacheMisses = m.Counter("cache_misses")
	m.RateLimitDrops = m.Counter("rate_limit_drops")

	return m
}

// Counter returns (creating if needed) a named counter.
func (m *Metrics) Counter(name string) *Counter {
	m.mu.Lock()
	defer m.mu.Unlock()

	if c, ok := m.counters[name]; ok {
		return c
	}
	c := &Counter{name: name}
	m.counters[name] = c
	return c
}

// Histogram returns (creating if needed) a named histogram with the given upper bucket boundaries.
func (m *Metrics) Histogram(name string, buckets []float64) *Histogram {
	m.mu.Lock()
	defer m.mu.Unlock()

	if h, ok := m.histograms[name]; ok {
		return h
	}
	hb := make([]histogramBucket, len(buckets))
	for i, b := range buckets {
		hb[i] = histogramBucket{Upper: b}
	}
	h := &Histogram{name: name, buckets: hb}
	m.histograms[name] = h
	return h
}

// Gauge returns (creating if needed) a named gauge.
func (m *Metrics) Gauge(name string) *Gauge {
	m.mu.Lock()
	defer m.mu.Unlock()

	if g, ok := m.gauges[name]; ok {
		return g
	}
	g := &Gauge{name: name}
	m.gauges[name] = g
	return g
}

// MetricsSnapshot is the JSON-serialisable export of all current metric values.
type MetricsSnapshot struct {
	Timestamp  time.Time              `json:"timestamp"`
	Counters   map[string]int64       `json:"counters"`
	Histograms []HistogramStats       `json:"histograms"`
	Gauges     map[string]float64     `json:"gauges"`
}

// Snapshot exports all metric values at the current moment.
func (m *Metrics) Snapshot() MetricsSnapshot {
	m.mu.RLock()
	defer m.mu.RUnlock()

	counters := make(map[string]int64, len(m.counters))
	for name, c := range m.counters {
		counters[name] = c.Value()
	}

	histograms := make([]HistogramStats, 0, len(m.histograms))
	for _, h := range m.histograms {
		histograms = append(histograms, h.Stats())
	}

	gauges := make(map[string]float64, len(m.gauges))
	for name, g := range m.gauges {
		gauges[name] = g.Value()
	}

	return MetricsSnapshot{
		Timestamp:  time.Now(),
		Counters:   counters,
		Histograms: histograms,
		Gauges:     gauges,
	}
}

// SnapshotJSON returns the current snapshot as indented JSON.
func (m *Metrics) SnapshotJSON() ([]byte, error) {
	snap := m.Snapshot()
	return json.MarshalIndent(snap, "", "  ")
}
