package runtime

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/desper1do/go-crutch/internal/platform/config"
	"github.com/desper1do/go-crutch/internal/platform/database"
	"github.com/desper1do/go-crutch/internal/platform/health"
	"github.com/go-chi/chi/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"google.golang.org/grpc"
	grpchealth "google.golang.org/grpc/health"
	pb "google.golang.org/grpc/health/grpc_health_v1"
)

type Service struct {
	HTTP chi.Router
	GRPC *grpc.Server
	DB   *pgxpool.Pool
}

func Run(ctx context.Context, cfg config.Config, register func(Service)) error {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil)).With("service", cfg.ServiceName)
	slog.SetDefault(logger)
	ctx, stop := signal.NotifyContext(ctx, syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	startup, cancel := context.WithTimeout(ctx, 10*time.Second)
	pool, err := database.Open(startup, cfg.DatabaseURL, cfg.DatabaseSchema)
	cancel()
	if err != nil {
		return err
	}
	defer pool.Close()
	check := func(ctx context.Context) error { return database.Check(ctx, pool, cfg.DatabaseSchema) }
	router := health.Handler(check)
	httpServer := &http.Server{
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       15 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
	listener, err := net.Listen("tcp", cfg.HTTPAddr)
	if err != nil {
		return fmt.Errorf("listen http: %w", err)
	}
	failures := make(chan error, 2)
	var rpc *grpc.Server
	var status *grpchealth.Server
	if cfg.GRPCAddr != "" {
		rpc = grpc.NewServer()
	}
	if register != nil {
		register(Service{HTTP: router, GRPC: rpc, DB: pool})
	}
	if rpc != nil {
		grpcListener, err := net.Listen("tcp", cfg.GRPCAddr)
		if err != nil {
			return errors.Join(fmt.Errorf("listen grpc: %w", err), listener.Close())
		}
		status = grpchealth.NewServer()
		pb.RegisterHealthServer(rpc, status)
		for service := range rpc.GetServiceInfo() {
			status.SetServingStatus(service, pb.HealthCheckResponse_SERVING)
		}
		go func() { failures <- rpc.Serve(grpcListener) }()
		go monitor(ctx, status, rpc, check)
	}
	go func() { failures <- httpServer.Serve(listener) }()
	logger.Info("started", "http", cfg.HTTPAddr, "grpc", cfg.GRPCAddr)
	select {
	case <-ctx.Done():
	case err = <-failures:
	}
	stop()
	deadline, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	httpDone := make(chan error, 1)
	go func() { httpDone <- httpServer.Shutdown(deadline) }()
	if rpc != nil {
		status.Shutdown()
		timer := time.AfterFunc(8*time.Second, rpc.Stop)
		rpc.GracefulStop()
		timer.Stop()
	}
	if closeErr := <-httpDone; closeErr != nil {
		err = errors.Join(err, closeErr, httpServer.Close())
	}
	logger.Info("stopped")
	return err
}

func monitor(ctx context.Context, status *grpchealth.Server, rpc *grpc.Server, check func(context.Context) error) {
	services := rpc.GetServiceInfo()
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			probe, cancel := context.WithTimeout(ctx, 2*time.Second)
			state := pb.HealthCheckResponse_SERVING
			if check(probe) != nil {
				state = pb.HealthCheckResponse_NOT_SERVING
			}
			cancel()
			status.SetServingStatus("", state)
			for service := range services {
				status.SetServingStatus(service, state)
			}
		}
	}
}
