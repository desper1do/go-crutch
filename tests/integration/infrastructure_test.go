//go:build integration

package integration

import (
	"context"
	"fmt"
	"net"
	"net/http"
	"os"
	"testing"
	"time"

	"github.com/desper1do/go-crutch/internal/platform/config"
	"github.com/desper1do/go-crutch/internal/platform/migrate"
	"github.com/desper1do/go-crutch/internal/platform/runtime"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/stretchr/testify/require"
	tc "github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	pb "google.golang.org/grpc/health/grpc_health_v1"
)

func TestPostgresSchemaIsolation(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Minute)
	defer cancel()
	services := []string{"catalog", "cart", "orders", "loyalty"}
	env := map[string]string{"POSTGRES_DB": "isolated", "POSTGRES_PASSWORD": "test-admin"}
	for _, name := range []string{"CATALOG", "CART", "ORDERS", "LOYALTY"} {
		env[name+"_DB_PASSWORD"] = "app-test"
		env[name+"_MIGRATOR_PASSWORD"] = "migration-test"
	}
	db, err := tc.Run(ctx, "postgres:19.0", tc.WithEnv(env), tc.WithExposedPorts("5432/tcp"),
		tc.WithFiles(tc.ContainerFile{HostFilePath: "../../deploy/postgres/init.sh", ContainerFilePath: "/docker-entrypoint-initdb.d/init.sh", FileMode: 0755}),
		tc.WithWaitStrategy(wait.ForLog("database system is ready to accept connections").WithOccurrence(2)))
	tc.CleanupContainer(t, db)
	require.NoError(t, err)
	addr, err := db.PortEndpoint(ctx, "5432/tcp", "")
	require.NoError(t, err)
	connect := func(t *testing.T, role, password string) *pgx.Conn {
		t.Helper()
		conn, err := pgx.Connect(ctx, fmt.Sprintf("postgres://%s:%s@%s/isolated?sslmode=disable", role, password, addr))
		require.NoError(t, err)
		t.Cleanup(func() { require.NoError(t, conn.Close(context.Background())) })
		return conn
	}
	for _, name := range services {
		dsn := fmt.Sprintf("postgres://%s_migrator:migration-test@%s/isolated?sslmode=disable", name, addr)
		files := os.DirFS("../../services/" + name + "/migrations")
		results := make(chan error, 2)
		for range 2 {
			go func() { results <- migrate.Up(ctx, dsn, name, files) }()
		}
		for range 2 {
			require.NoError(t, <-results)
		}
		require.NoError(t, migrate.Up(ctx, dsn, name, files))
		owner := connect(t, name+"_migrator", "migration-test")
		_, err = owner.Exec(ctx, "CREATE TABLE probe(id bigserial PRIMARY KEY, body text)")
		require.NoError(t, err)
	}
	t.Run("service", func(t *testing.T) { testService(t, addr) })
	for _, name := range services {
		t.Run(name, func(t *testing.T) {
			app := connect(t, name+"_app", "app-test")
			migrator := connect(t, name+"_migrator", "migration-test")
			denied := func(conn *pgx.Conn, sql string) {
				t.Helper()
				_, err := conn.Exec(ctx, sql)
				var pgErr *pgconn.PgError
				require.ErrorAs(t, err, &pgErr, sql)
				require.Equal(t, "42501", pgErr.Code, sql)
			}
			for _, conn := range []*pgx.Conn{app, migrator} {
				var schema string
				require.NoError(t, conn.QueryRow(ctx, "SELECT current_schema()").Scan(&schema))
				require.Equal(t, name, schema)
				denied(conn, "CREATE TABLE public.leak(id int)")
				denied(conn, "CREATE SCHEMA other")
				for _, other := range services {
					if name == other {
						continue
					}
					denied(conn, "SELECT * FROM "+other+".probe")
					denied(conn, "INSERT INTO "+other+".probe(body) VALUES ('x')")
					denied(conn, "CREATE TABLE "+other+".leak(id int)")
					denied(conn, "SET ROLE "+other+"_migrator")
				}
			}
			denied(app, "CREATE TABLE leak(id int)")
			denied(app, "DELETE FROM goose_db_version")
			var versions int
			require.NoError(t, migrator.QueryRow(ctx, "SELECT count(*) FROM goose_db_version WHERE version_id=1 AND is_applied").Scan(&versions))
			require.Equal(t, 1, versions)
			denied(app, "SET ROLE "+name+"_migrator")
			denied(app, "SELECT setval('probe_id_seq', 99)")
			for _, sql := range []string{"INSERT INTO probe(body) VALUES ('a')", "UPDATE probe SET body='b'", "SELECT * FROM probe WHERE body='b'", "DELETE FROM probe"} {
				tag, err := app.Exec(ctx, sql)
				require.NoError(t, err)
				require.EqualValues(t, 1, tag.RowsAffected())
			}
		})
	}
}

func freeAddress(t *testing.T) string {
	t.Helper()
	l, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	address := l.Addr().String()
	require.NoError(t, l.Close())
	return address
}

func testService(t *testing.T, addr string) {
	cfg := config.Config{ServiceName: "catalog", DatabaseSchema: "catalog", DatabaseURL: "postgres://catalog_app:app-test@" + addr + "/isolated?sslmode=disable", HTTPAddr: freeAddress(t), GRPCAddr: freeAddress(t)}
	ctx, cancel := context.WithTimeout(t.Context(), 20*time.Second)
	defer cancel()
	finished := make(chan error, 1)
	go func() {
		finished <- runtime.Run(ctx, cfg, func(app runtime.Service) {
			app.HTTP.Get("/probe", func(w http.ResponseWriter, r *http.Request) {
				if err := app.DB.Ping(r.Context()); err != nil {
					w.WriteHeader(503)
					return
				}
				w.WriteHeader(204)
			})
		})
	}()
	client := http.Client{Timeout: time.Second}
	probe := func() int {
		resp, err := client.Get("http://" + cfg.HTTPAddr + "/probe")
		if err != nil {
			return 0
		}
		if err := resp.Body.Close(); err != nil {
			t.Error(err)
		}
		return resp.StatusCode
	}
	require.Eventually(t, func() bool { return probe() == 204 }, 5*time.Second, 50*time.Millisecond)
	conn, err := grpc.NewClient(cfg.GRPCAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, conn.Close()) })
	watchCtx, end := context.WithTimeout(t.Context(), 10*time.Second)
	defer end()
	stream, err := pb.NewHealthClient(conn).Watch(watchCtx, &pb.HealthCheckRequest{})
	require.NoError(t, err)
	first, err := stream.Recv()
	require.NoError(t, err)
	require.Equal(t, pb.HealthCheckResponse_SERVING, first.Status)
	cancel()
	last, err := stream.Recv()
	require.NoError(t, err)
	require.Equal(t, pb.HealthCheckResponse_NOT_SERVING, last.Status)
	require.Eventually(t, func() bool { return probe() == 0 }, time.Second, 25*time.Millisecond)
	end()
	select {
	case err := <-finished:
		require.NoError(t, err)
	case <-time.After(3 * time.Second):
		t.Fatal("server did not stop")
	}
}
