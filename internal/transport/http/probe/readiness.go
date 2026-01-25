package probe

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"sync"

	"github.com/Kenji-Uema/clockEmulator/internal/config"
	"github.com/Kenji-Uema/clockEmulator/internal/infra/mq"
)

func ReadinessHandler(rabbitMqClient *mq.RabbitMqConnection) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var wg sync.WaitGroup
		wg.Add(3)

		go func() {
			defer wg.Done()
			if !rabbitMqClient.IsConnectionOpen() {
				http.Error(w, "rabbitmq connection closed", http.StatusServiceUnavailable)
				return
			}
		}()

		go func() {
			defer wg.Done()
			if err := checkOtelCollector(r.Context()); err != nil {
				http.Error(w, "otel collector unreachable", http.StatusServiceUnavailable)
				return
			}
		}()

		go func() {
			defer wg.Done()
			if err := checkGrpcNow(r.Context()); err != nil {
				http.Error(w, "grpc now failed", http.StatusServiceUnavailable)
				return
			}
		}()

		wg.Wait()
		w.WriteHeader(http.StatusOK)
	}
}

func checkOtelCollector(ctx context.Context) error {
	cfg := config.LoadConfig[config.TelemetryConfig]()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, cfg.HealthEndpoint, nil)
	if err != nil {
		return err
	}

	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return err
	}
	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			slog.Error("close response body", "error", err)
		}
	}(resp.Body)

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("otel collector health check failed: status %d", resp.StatusCode)
	}
	return nil
}
