package metrics

import (
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promauto"
)

var (
	// RequestsTotal счетчик общего количества запросов
	RequestsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "app_http_requests_total",
			Help: "Общее количество HTTP запросов",
		},
		[]string{"method", "path", "status"},
	)

	// RequestDuration гистограмма длительности запросов
	RequestDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "app_http_request_duration_seconds",
			Help:    "Длительность HTTP запросов в секундах",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"method", "path", "status"},
	)

	// DBQueriesTotal счетчик общего количества запросов к БД
	DBQueriesTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "app_db_queries_total",
			Help: "Общее количество запросов к базе данных",
		},
		[]string{"operation", "status"},
	)

	// DBQueryDuration гистограмма длительности запросов к БД
	DBQueryDuration = promauto.NewHistogramVec(
		prometheus.HistogramOpts{
			Name:    "app_db_query_duration_seconds",
			Help:    "Длительность запросов к базе данных в секундах",
			Buckets: prometheus.DefBuckets,
		},
		[]string{"operation"},
	)

	// ActiveConnections датчик активных соединений с БД
	ActiveConnections = promauto.NewGauge(
		prometheus.GaugeOpts{
			Name: "app_db_connections_active",
			Help: "Текущее количество активных соединений с базой данных",
		},
	)

	// ErrorsTotal счетчик ошибок
	ErrorsTotal = promauto.NewCounterVec(
		prometheus.CounterOpts{
			Name: "app_errors_total",
			Help: "Общее количество ошибок по типам",
		},
		[]string{"type", "module"},
	)
)

// RequestMetricsMiddleware миддлвар для сбора метрик HTTP запросов
func RequestMetricsMiddleware() fiber.Handler {
	return func(c *fiber.Ctx) error {
		if c.Path() == "/metrics" {
			// Если это запрос метрик, то просто пропускаем его, не увеличивая счетчики
			return c.Next()
		}

		start := time.Now()
		path := c.Route().Path
		method := c.Method()

		// Обработка запроса
		err := c.Next()

		// Сбор метрик
		// status := c.Response().StatusCode()
		duration := time.Since(start).Seconds()

		RequestsTotal.WithLabelValues(method, path, string(c.Response().Header.StatusMessage())).Inc()
		RequestDuration.WithLabelValues(method, path, string(c.Response().Header.StatusMessage())).Observe(duration)

		return err
	}
}

// ObserveDBQuery записывает метрику выполнения запроса к БД
func ObserveDBQuery(operation string, duration time.Duration, err error) {
	status := "success"
	if err != nil {
		status = "error"
	}

	DBQueriesTotal.WithLabelValues(operation, status).Inc()
	DBQueryDuration.WithLabelValues(operation).Observe(duration.Seconds())
}

// ObserveError записывает метрику ошибки
func ObserveError(errorType, module string) {
	ErrorsTotal.WithLabelValues(errorType, module).Inc()
}

// SetActiveConnections устанавливает значение активных соединений
func SetActiveConnections(count float64) {
	ActiveConnections.Set(count)
}
