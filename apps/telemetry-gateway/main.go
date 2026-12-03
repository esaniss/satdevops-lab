// telemetry-gateway: the ground-segment service that receives spacecraft telemetry
// frames, validates them, exposes Prometheus metrics (with trace exemplars), emits
// JSON logs for Loki and OTLP traces for Tempo, and gates telecommands behind a
// simulated "pass window" (a satellite is only reachable while it is over the antenna).
//
// Fault injection (for the incident/RCA exercise) is driven by env vars:
//
//	FAULT_LATENCY_MS   extra latency added to every telemetry request
//	FAULT_ERROR_RATE   0.0-1.0 probability of answering 503
//	FAULT_LEAK_KB      KB of memory leaked per request (simulates a memory leak)
package main

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math/rand"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
)

// Frame is one telemetry packet downlinked by a spacecraft.
type Frame struct {
	SatID    string    `json:"sat_id"`
	Seq      uint64    `json:"seq"`
	TS       time.Time `json:"ts"`
	BatteryV float64   `json:"battery_v"`
	TempC    float64   `json:"temp_c"`
	Mode     string    `json:"mode"` // NOMINAL | SAFE | PAYLOAD
}

// Command is a telecommand an operator wants to uplink.
type Command struct {
	SatID string `json:"sat_id"`
	Cmd   string `json:"cmd"`
}

var validModes = map[string]bool{"NOMINAL": true, "SAFE": true, "PAYLOAD": true}

var (
	framesTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gs_telemetry_frames_total",
		Help: "Telemetry frames received, by satellite and status (accepted|invalid|error).",
	}, []string{"sat_id", "status"})
	frameLatency = promauto.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "gs_telemetry_frame_latency_seconds",
		Help:    "Time between frame generation on board and acceptance on the ground.",
		Buckets: prometheus.ExponentialBuckets(0.005, 2, 12),
	}, []string{"sat_id"})
	seqGaps = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gs_telemetry_seq_gaps_total",
		Help: "Frames lost on the link, detected through sequence-number gaps.",
	}, []string{"sat_id"})
	battery = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "sat_battery_volts", Help: "Last reported battery voltage.",
	}, []string{"sat_id"})
	temperature = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "sat_temperature_celsius", Help: "Last reported platform temperature.",
	}, []string{"sat_id"})
	lastSeen = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "sat_last_seen_timestamp_seconds", Help: "Unix time of the last accepted frame.",
	}, []string{"sat_id"})
	safeMode = promauto.NewGaugeVec(prometheus.GaugeOpts{
		Name: "sat_safe_mode", Help: "1 if the satellite reports SAFE mode.",
	}, []string{"sat_id"})
	commandsTotal = promauto.NewCounterVec(prometheus.CounterOpts{
		Name: "gs_commands_total", Help: "Telecommands by result (sent|rejected_no_pass|invalid).",
	}, []string{"sat_id", "result"})
)

type faults struct {
	latency   time.Duration
	errorRate float64
	leakKB    int
}

type server struct {
	log    *slog.Logger
	mu     sync.RWMutex
	sats   map[string]Frame
	faults faults
	leak   [][]byte
	ready  atomic.Bool
	now    func() time.Time
}

func newServer(log *slog.Logger, f faults) *server {
	s := &server{log: log, sats: map[string]Frame{}, faults: f, now: time.Now}
	s.ready.Store(true)
	return s
}

func validate(f Frame) error {
	switch {
	case f.SatID == "":
		return errors.New("missing sat_id")
	case f.BatteryV < 0 || f.BatteryV > 40:
		return errors.New("battery_v out of range")
	case f.TempC < -150 || f.TempC > 150:
		return errors.New("temp_c out of range")
	case !validModes[f.Mode]:
		return errors.New("unknown mode")
	}
	return nil
}

// passOpen simulates ground-station visibility: each satellite is visible
// 4 minutes out of every 10, with an offset derived from its id.
func passOpen(satID string, now time.Time) bool {
	offset := 0
	for _, c := range satID {
		offset += int(c)
	}
	return (now.Minute()+offset)%10 < 4
}

func (s *server) handleTelemetry(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ctx := r.Context()

	// --- injected faults (incident exercise) ---
	if s.faults.latency > 0 {
		time.Sleep(s.faults.latency)
	}
	if s.faults.leakKB > 0 {
		s.mu.Lock()
		s.leak = append(s.leak, make([]byte, s.faults.leakKB*1024))
		s.mu.Unlock()
	}
	if s.faults.errorRate > 0 && rand.Float64() < s.faults.errorRate {
		framesTotal.WithLabelValues("unknown", "error").Inc()
		s.log.ErrorContext(ctx, "downstream unavailable", "trace_id", traceID(ctx))
		http.Error(w, "temporarily unavailable", http.StatusServiceUnavailable)
		return
	}

	var f Frame
	if err := json.NewDecoder(io.LimitReader(r.Body, 64<<10)).Decode(&f); err != nil {
		framesTotal.WithLabelValues("unknown", "invalid").Inc()
		s.log.WarnContext(ctx, "malformed frame", "err", err.Error(), "trace_id", traceID(ctx))
		http.Error(w, "malformed frame", http.StatusBadRequest)
		return
	}
	if err := validate(f); err != nil {
		framesTotal.WithLabelValues(f.SatID, "invalid").Inc()
		s.log.WarnContext(ctx, "invalid frame", "sat_id", f.SatID, "err", err.Error(), "trace_id", traceID(ctx))
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	s.mu.Lock()
	prev, seen := s.sats[f.SatID]
	if seen && f.Seq > prev.Seq+1 {
		gap := f.Seq - prev.Seq - 1
		seqGaps.WithLabelValues(f.SatID).Add(float64(gap))
		s.log.WarnContext(ctx, "sequence gap", "sat_id", f.SatID, "missing", gap, "trace_id", traceID(ctx))
	}
	s.sats[f.SatID] = f
	s.mu.Unlock()

	trace.SpanFromContext(ctx).SetAttributes(
		attribute.String("sat.id", f.SatID),
		attribute.Int64("sat.seq", int64(f.Seq)),
		attribute.String("sat.mode", f.Mode),
	)

	framesTotal.WithLabelValues(f.SatID, "accepted").Inc()
	observeWithExemplar(ctx, frameLatency.WithLabelValues(f.SatID), s.now().Sub(f.TS).Seconds())
	battery.WithLabelValues(f.SatID).Set(f.BatteryV)
	temperature.WithLabelValues(f.SatID).Set(f.TempC)
	lastSeen.WithLabelValues(f.SatID).Set(float64(s.now().Unix()))
	if f.Mode == "SAFE" {
		safeMode.WithLabelValues(f.SatID).Set(1)
	} else {
		safeMode.WithLabelValues(f.SatID).Set(0)
	}
	w.WriteHeader(http.StatusAccepted)
}

func (s *server) handleSatellites(w http.ResponseWriter, _ *http.Request) {
	s.mu.RLock()
	out := make([]Frame, 0, len(s.sats))
	for _, f := range s.sats {
		out = append(out, f)
	}
	s.mu.RUnlock()
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(out)
}

func (s *server) handleCommand(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	ctx := r.Context()
	var c Command
	if err := json.NewDecoder(io.LimitReader(r.Body, 4<<10)).Decode(&c); err != nil || c.SatID == "" || c.Cmd == "" {
		commandsTotal.WithLabelValues("unknown", "invalid").Inc()
		http.Error(w, "invalid command", http.StatusBadRequest)
		return
	}
	if !passOpen(c.SatID, s.now()) {
		commandsTotal.WithLabelValues(c.SatID, "rejected_no_pass").Inc()
		s.log.InfoContext(ctx, "command rejected: no pass", "sat_id", c.SatID, "cmd", c.Cmd, "trace_id", traceID(ctx))
		http.Error(w, "satellite not in view; retry during next pass", http.StatusConflict)
		return
	}
	commandsTotal.WithLabelValues(c.SatID, "sent").Inc()
	s.log.InfoContext(ctx, "command uplinked", "sat_id", c.SatID, "cmd", c.Cmd, "trace_id", traceID(ctx))
	w.WriteHeader(http.StatusAccepted)
}

func (s *server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/telemetry", s.handleTelemetry)
	mux.HandleFunc("/v1/satellites", s.handleSatellites)
	mux.HandleFunc("/v1/commands", s.handleCommand)
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, _ *http.Request) {
		if !s.ready.Load() {
			http.Error(w, "shutting down", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
	})
	// OpenMetrics is required for Prometheus to scrape exemplars.
	mux.Handle("/metrics", promhttp.HandlerFor(prometheus.DefaultGatherer, promhttp.HandlerOpts{EnableOpenMetrics: true}))
	return otelhttp.NewHandler(mux, "telemetry-gateway")
}

func traceID(ctx context.Context) string {
	sc := trace.SpanContextFromContext(ctx)
	if !sc.HasTraceID() {
		return ""
	}
	return sc.TraceID().String()
}

func observeWithExemplar(ctx context.Context, o prometheus.Observer, v float64) {
	if id := traceID(ctx); id != "" {
		if eo, ok := o.(prometheus.ExemplarObserver); ok {
			eo.ObserveWithExemplar(v, prometheus.Labels{"trace_id": id})
			return
		}
	}
	o.Observe(v)
}

// initTracing exports spans over OTLP/HTTP when OTEL_EXPORTER_OTLP_ENDPOINT is set.
// Service name comes from OTEL_SERVICE_NAME (read by resource.Default()).
func initTracing(ctx context.Context) (func(context.Context) error, error) {
	otel.SetTextMapPropagator(propagation.TraceContext{})
	if os.Getenv("OTEL_EXPORTER_OTLP_ENDPOINT") == "" {
		return func(context.Context) error { return nil }, nil
	}
	exp, err := otlptracehttp.New(ctx)
	if err != nil {
		return nil, err
	}
	tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exp), sdktrace.WithResource(resource.Default()))
	otel.SetTracerProvider(tp)
	return tp.Shutdown, nil
}

func envFloat(k string) float64 { v, _ := strconv.ParseFloat(os.Getenv(k), 64); return v }
func envInt(k string) int       { v, _ := strconv.Atoi(os.Getenv(k)); return v }

func main() {
	log := slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: slog.LevelInfo}))
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	shutdownTracing, err := initTracing(ctx)
	if err != nil {
		log.Error("tracing init failed", "err", err.Error())
		os.Exit(1)
	}

	s := newServer(log, faults{
		latency:   time.Duration(envInt("FAULT_LATENCY_MS")) * time.Millisecond,
		errorRate: envFloat("FAULT_ERROR_RATE"),
		leakKB:    envInt("FAULT_LEAK_KB"),
	})

	addr := ":8080"
	if p := os.Getenv("PORT"); p != "" {
		addr = ":" + p
	}
	srv := &http.Server{Addr: addr, Handler: s.routes(), ReadHeaderTimeout: 5 * time.Second}

	go func() {
		log.Info("telemetry-gateway listening", "addr", addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Error("server failed", "err", err.Error())
			os.Exit(1)
		}
	}()

	<-ctx.Done()
	// Graceful shutdown: fail readiness first so the Service stops routing to us,
	// give kube-proxy/Cilium time to converge, then drain in-flight requests.
	s.ready.Store(false)
	log.Info("shutdown requested, draining")
	time.Sleep(5 * time.Second)
	shCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_ = srv.Shutdown(shCtx)
	_ = shutdownTracing(shCtx)
	log.Info("bye")
}
