package middleware_test

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"github.com/kirmala/code_runner/http_server/internal/api/httpx/middleware"
	"github.com/kirmala/code_runner/http_server/internal/metrics"
	"github.com/labstack/echo/v5"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/testutil"
)

const service = "code_runner"

func serve(t *testing.T, method, route string, handler echo.HandlerFunc) error {
	t.Helper()
	req := httptest.NewRequest(method, route, nil)
	c := echo.NewContext(req, echo.NewResponse(httptest.NewRecorder(), nil))
	c.SetPath(route)
	return middleware.Metrics(handler)(c)
}

func respond(status int) echo.HandlerFunc {
	return func(c *echo.Context) error { return c.NoContent(status) }
}

func requests(method, route, statusGroup string) float64 {
	return testutil.ToFloat64(metrics.HttpRequests.WithLabelValues(service, method, route, statusGroup))
}

func durationStats(t *testing.T, method, route, statusGroup string) (count uint64, sum float64) {
	t.Helper()
	reg := prometheus.NewRegistry()
	metrics.Register(reg)
	families, err := reg.Gather()
	if err != nil {
		t.Fatalf("gather metrics: %v", err)
	}
	want := map[string]string{"service": service, "method": method, "path": route, "status_group": statusGroup}
	for _, f := range families {
		if f.GetName() != "http_request_duration_seconds" {
			continue
		}
		for _, m := range f.GetMetric() {
			got := map[string]string{}
			for _, l := range m.GetLabel() {
				got[l.GetName()] = l.GetValue()
			}
			if len(got) == len(want) && got["service"] == want["service"] && got["method"] == want["method"] &&
				got["path"] == want["path"] && got["status_group"] == want["status_group"] {
				return m.GetHistogram().GetSampleCount(), m.GetHistogram().GetSampleSum()
			}
		}
	}
	return 0, 0
}

func TestMetrics_SuccessfulRequest_IncrementsRequestCounter(t *testing.T) {
	route := "/nominal"
	before := requests(http.MethodGet, route, "2")

	err := serve(t, http.MethodGet, route, respond(http.StatusOK))

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if got := requests(http.MethodGet, route, "2") - before; got != 1 {
		t.Errorf("want counter +1, got +%v", got)
	}
}

func TestMetrics_SuccessfulRequest_RecordsOneDurationObservation(t *testing.T) {
	route := "/duration-once"
	before, _ := durationStats(t, http.MethodGet, route, "2")

	_ = serve(t, http.MethodGet, route, respond(http.StatusOK))

	after, _ := durationStats(t, http.MethodGet, route, "2")
	if after-before != 1 {
		t.Errorf("want 1 new observation, got %d", after-before)
	}
}

func TestMetrics_SlowHandler_DurationIsAtLeastHandlerTime(t *testing.T) {
	route := "/slow"
	const delay = 30 * time.Millisecond

	_ = serve(t, http.MethodGet, route, func(c *echo.Context) error {
		time.Sleep(delay)
		return c.NoContent(http.StatusOK)
	})

	_, sum := durationStats(t, http.MethodGet, route, "2")
	if sum < delay.Seconds() {
		t.Errorf("want duration >= %v s, got %v s", delay.Seconds(), sum)
	}
}

func TestMetrics_StatusClasses_AreGroupedByHundreds(t *testing.T) {
	cases := []struct {
		status int
		group  string
	}{
		{http.StatusCreated, "2"},
		{http.StatusFound, "3"},
		{http.StatusNotFound, "4"},
		{http.StatusInternalServerError, "5"},
	}
	for _, tc := range cases {
		t.Run(strconv.Itoa(tc.status), func(t *testing.T) {
			route := "/class-" + strconv.Itoa(tc.status)
			before := requests(http.MethodGet, route, tc.group)

			_ = serve(t, http.MethodGet, route, respond(tc.status))

			if got := requests(http.MethodGet, route, tc.group) - before; got != 1 {
				t.Errorf("status %d: want group %q +1, got +%v", tc.status, tc.group, got)
			}
		})
	}
}

func TestMetrics_StatusOnClassBorders_IsGroupedCorrectly(t *testing.T) {
	cases := []struct {
		status int
		group  string
	}{
		{199, "1"}, {200, "2"}, {299, "2"}, {300, "3"}, {399, "3"}, {400, "4"}, {499, "4"}, {500, "5"}, {599, "5"},
	}
	for _, tc := range cases {
		t.Run(strconv.Itoa(tc.status), func(t *testing.T) {
			route := "/border-" + strconv.Itoa(tc.status)
			before := requests(http.MethodGet, route, tc.group)

			_ = serve(t, http.MethodGet, route, respond(tc.status))

			if got := requests(http.MethodGet, route, tc.group) - before; got != 1 {
				t.Errorf("status %d: want group %q +1, got +%v", tc.status, tc.group, got)
			}
		})
	}
}

func TestMetrics_DifferentMethods_AreCountedSeparately(t *testing.T) {
	route := "/methods"
	getBefore := requests(http.MethodGet, route, "2")
	postBefore := requests(http.MethodPost, route, "2")

	_ = serve(t, http.MethodPost, route, respond(http.StatusCreated))

	if got := requests(http.MethodPost, route, "2") - postBefore; got != 1 {
		t.Errorf("POST: want +1, got +%v", got)
	}
	if got := requests(http.MethodGet, route, "2") - getBefore; got != 0 {
		t.Errorf("GET must not change, got +%v", got)
	}
}

func TestMetrics_PathLabel_UsesRouteTemplateNotURL(t *testing.T) {
	template := "/task/status/:id"
	before := requests(http.MethodGet, template, "2")

	req := httptest.NewRequest(http.MethodGet, "/task/status/6f1c2a7e-3b4d-4c5e-9f60-718293a4b5c6", nil)
	c := echo.NewContext(req, echo.NewResponse(httptest.NewRecorder(), nil))
	c.SetPath(template)
	_ = middleware.Metrics(respond(http.StatusOK))(c)

	if got := requests(http.MethodGet, template, "2") - before; got != 1 {
		t.Errorf("want template series +1, got +%v", got)
	}
}

func TestMetrics_HandlerError_IsReturnedUnchanged(t *testing.T) {
	wantErr := errors.New("boom")

	err := serve(t, http.MethodGet, "/error", func(c *echo.Context) error {
		_ = c.NoContent(http.StatusInternalServerError)
		return wantErr
	})

	if !errors.Is(err, wantErr) {
		t.Fatalf("want %v, got %v", wantErr, err)
	}
}

func TestMetrics_ErrorWithoutResponse_IsCountedInGroupZero(t *testing.T) {
	route := "/error-unwritten"
	before := requests(http.MethodGet, route, "0")

	_ = serve(t, http.MethodGet, route, func(c *echo.Context) error {
		return errors.New("failed before writing")
	})

	if got := requests(http.MethodGet, route, "0") - before; got != 1 {
		t.Errorf("want group \"0\" +1, got +%v", got)
	}
}

func TestMetrics_SeveralRequests_AreAllCounted(t *testing.T) {
	route := "/several"
	before := requests(http.MethodGet, route, "2")

	for range 3 {
		_ = serve(t, http.MethodGet, route, respond(http.StatusOK))
	}

	if got := requests(http.MethodGet, route, "2") - before; got != 3 {
		t.Errorf("want +3, got +%v", got)
	}
}
