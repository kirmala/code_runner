package metrics

import (
	"strconv"
	"time"

	"github.com/prometheus/client_golang/prometheus"
)

const serviceName = "code_runner"

var (
	HttpRequests = prometheus.NewCounterVec(
		prometheus.CounterOpts{
			Name: "http_requests_total",
			Help: "Total number of HTTP requests",
		},
		[]string{"service", "method", "path", "status_group"},
	)

	HttpDuration = prometheus.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "http_request_duration_seconds",
			Help:    "HTTP request duration",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"service", "method", "path", "status_group"},
	)
)

func Register(reg prometheus.Registerer) {
	reg.MustRegister(HttpRequests)
	reg.MustRegister(HttpDuration)
}

func ObserveRequest(method, path string, status int, duration time.Duration) {
	labels := []string{serviceName, method, path, strconv.Itoa(status / 100)}

	HttpRequests.WithLabelValues(labels...).Inc()
	HttpDuration.WithLabelValues(labels...).Observe(duration.Seconds())
}
