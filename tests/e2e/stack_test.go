//go:build e2e

package e2e

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"testing"
	"time"

	cart "github.com/desper1do/go-crutch/gen/go/cart/v1"
	catalog "github.com/desper1do/go-crutch/gen/go/catalog/v1"
	loyalty "github.com/desper1do/go-crutch/gen/go/loyalty/v1"
	"github.com/stretchr/testify/require"
	"github.com/twmb/franz-go/pkg/kgo"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	pb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/status"
)

func address(key string) string { return "127.0.0.1:" + os.Getenv(key) }

func TestHealth(t *testing.T) {
	for _, name := range []string{"CATALOG", "CART", "ORDERS", "LOYALTY"} {
		t.Run(name, func(t *testing.T) {
			client := http.Client{Timeout: 5 * time.Second}
			for _, path := range []string{"live", "ready"} {
				resp, err := client.Get("http://" + address(name+"_HTTP_PORT") + "/health/" + path)
				require.NoError(t, err)
				require.NoError(t, resp.Body.Close())
				require.Equal(t, 200, resp.StatusCode)
			}
			if name == "ORDERS" {
				return
			}
			conn, err := grpc.NewClient(address(name+"_GRPC_PORT"), grpc.WithTransportCredentials(insecure.NewCredentials()))
			require.NoError(t, err)
			t.Cleanup(func() { require.NoError(t, conn.Close()) })
			ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
			defer cancel()
			service := map[string]string{"CATALOG": catalog.CatalogService_ServiceDesc.ServiceName, "CART": cart.CartService_ServiceDesc.ServiceName, "LOYALTY": loyalty.LoyaltyService_ServiceDesc.ServiceName}[name]
			for _, s := range []string{"", service} {
				result, err := pb.NewHealthClient(conn).Check(ctx, &pb.HealthCheckRequest{Service: s})
				require.NoError(t, err)
				require.Equal(t, pb.HealthCheckResponse_SERVING, result.Status)
			}
		})
	}
}

func TestUnimplemented(t *testing.T) {
	conn, err := grpc.NewClient(address("CATALOG_GRPC_PORT"), grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, conn.Close()) })
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	_, err = catalog.NewCatalogServiceClient(conn).GetProducts(ctx, &catalog.GetProductsRequest{})
	require.Equal(t, codes.Unimplemented, status.Code(err))
}

func TestKafkaRoundTrip(t *testing.T) {
	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()
	broker := kgo.SeedBrokers(address("KAFKA_EXTERNAL_PORT"))
	producer, err := kgo.NewClient(broker)
	require.NoError(t, err)
	defer producer.Close()
	key := []byte(fmt.Sprint(time.Now().UnixNano()))
	rec := &kgo.Record{Topic: "infra.probe.v1", Key: key, Value: []byte("go-crutch")}
	require.NoError(t, producer.ProduceSync(ctx, rec).FirstErr())
	for range 2 {
		client, err := kgo.NewClient(broker, kgo.ConsumePartitions(map[string]map[int32]kgo.Offset{
			rec.Topic: {rec.Partition: kgo.NewOffset().At(rec.Offset)},
		}))
		require.NoError(t, err)
		batch := client.PollRecords(ctx, 1)
		client.Close()
		require.NoError(t, ctx.Err())
		require.Empty(t, batch.Errors())
		require.Len(t, batch.Records(), 1)
		got := batch.Records()[0]
		require.Equal(t, rec.Offset, got.Offset)
		require.Equal(t, key, got.Key)
		require.Equal(t, rec.Value, got.Value)
	}
}
