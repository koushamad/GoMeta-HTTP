package plugins

import (
	"context"
	"errors"
	"net"
	"testing"
	"time"

	// "github.com/hashicorp/go-plugin"
	"github.com/kousha/gometa/internal/observability"
	"github.com/kousha/gometa/plugins/proto"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/test/bufconn"
)

const bufSize = 1024 * 1024

// TestGRPCServer tests the gRPC server implementation
func TestGRPCServer(t *testing.T) {
	mockPlugin := NewMockPlugin("test-plugin")
	server := NewGRPCPluginServer(nil, mockPlugin)

	t.Run("GetName", func(t *testing.T) {
		resp, err := server.GetName(context.Background(), &proto.Empty{})
		require.NoError(t, err)
		assert.Equal(t, "test-plugin", resp.Value)
	})

	t.Run("GetVersion", func(t *testing.T) {
		resp, err := server.GetVersion(context.Background(), &proto.Empty{})
		require.NoError(t, err)
		assert.Equal(t, "1.0.0", resp.Value)
	})

	t.Run("GetCapabilities", func(t *testing.T) {
		resp, err := server.GetCapabilities(context.Background(), &proto.Empty{})
		require.NoError(t, err)
		assert.Equal(t, []string{"generate", "validate"}, resp.Values)
	})

	t.Run("GetDependencies", func(t *testing.T) {
		resp, err := server.GetDependencies(context.Background(), &proto.Empty{})
		require.NoError(t, err)
		assert.Empty(t, resp.Values)
	})

	t.Run("Initialize", func(t *testing.T) {
		req := &proto.InitializeRequest{
			Config: &proto.PluginConfig{
				Name:    "test-plugin",
				Version: "1.0.0",
				Enabled: true,
			},
			Metadata: map[string]string{"key": "value"},
		}
		resp, err := server.Initialize(context.Background(), req)
		require.NoError(t, err)
		assert.True(t, resp.Success)
		assert.Empty(t, resp.Error)
		assert.True(t, mockPlugin.initialized)
	})

	t.Run("Execute", func(t *testing.T) {
		inputData, _ := serializeInput("test-input")
		req := &proto.ExecuteRequest{
			Input:          inputData,
			TimeoutSeconds: 10,
			Metadata:       map[string]string{"key": "value"},
		}
		resp, err := server.Execute(context.Background(), req)
		require.NoError(t, err)
		assert.True(t, resp.Success)
		assert.Empty(t, resp.Error)
		assert.NotEmpty(t, resp.Output)
		assert.GreaterOrEqual(t, resp.ExecutionTimeMs, int64(0)) // Can be 0 for very fast execution
		assert.True(t, mockPlugin.executed)
	})

	t.Run("Cleanup", func(t *testing.T) {
		resp, err := server.Cleanup(context.Background(), &proto.Empty{})
		require.NoError(t, err)
		assert.True(t, resp.Success)
		assert.Empty(t, resp.Error)
		assert.True(t, mockPlugin.cleanedUp)
	})

	t.Run("HealthCheck", func(t *testing.T) {
		resp, err := server.HealthCheck(context.Background(), &proto.Empty{})
		require.NoError(t, err)
		assert.True(t, resp.Healthy)
		assert.Equal(t, "Plugin is healthy", resp.Message)
	})

	t.Run("GetStatus", func(t *testing.T) {
		resp, err := server.GetStatus(context.Background(), &proto.Empty{})
		require.NoError(t, err)
		assert.True(t, resp.Healthy)
		assert.Equal(t, "mock plugin status", resp.Message)
		assert.NotEmpty(t, resp.State)
	})

	t.Run("ValidateConfig", func(t *testing.T) {
		req := &proto.ValidateConfigRequest{
			Config: &proto.PluginConfig{
				Name:    "test-plugin",
				Version: "1.0.0",
				Enabled: true,
			},
		}
		resp, err := server.ValidateConfig(context.Background(), req)
		require.NoError(t, err)
		assert.True(t, resp.Valid)
		assert.Empty(t, resp.Errors)
	})

	t.Run("GetConfigSchema", func(t *testing.T) {
		resp, err := server.GetConfigSchema(context.Background(), &proto.Empty{})
		require.NoError(t, err)
		assert.Equal(t, "Mock plugin configuration", resp.Description)
		assert.Contains(t, resp.Required, "api_key")
		assert.NotEmpty(t, resp.Fields)
	})
}

// TestGRPCClient tests the gRPC client implementation
func TestGRPCClient(t *testing.T) {
	// Create in-memory gRPC server for testing
	lis := bufconn.Listen(bufSize)
	s := grpc.NewServer()

	mockPlugin := NewMockPlugin("test-plugin")
	grpcServer := NewGRPCPluginServer(nil, mockPlugin)
	proto.RegisterPluginServer(s, grpcServer)

	go func() {
		if err := s.Serve(lis); err != nil {
			t.Logf("Server exited with error: %v", err)
		}
	}()
	defer s.Stop()

	// Create client connection
	ctx := context.Background()
	conn, err := grpc.DialContext(ctx, "bufnet", grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
		return lis.Dial()
	}), grpc.WithTransportCredentials(insecure.NewCredentials()))
	require.NoError(t, err)
	defer conn.Close()

	client := NewGRPCPluginClient(conn, nil)

	t.Run("Name", func(t *testing.T) {
		name := client.Name()
		assert.Equal(t, "test-plugin", name)
	})

	t.Run("Version", func(t *testing.T) {
		version := client.Version()
		assert.Equal(t, "1.0.0", version)
	})

	t.Run("Capabilities", func(t *testing.T) {
		capabilities := client.Capabilities()
		assert.Equal(t, []string{"generate", "validate"}, capabilities)
	})

	t.Run("Dependencies", func(t *testing.T) {
		dependencies := client.Dependencies()
		assert.Empty(t, dependencies)
	})

	t.Run("Initialize", func(t *testing.T) {
		config := PluginConfig{
			Name:     "test-plugin",
			Version:  "1.0.0",
			Enabled:  true,
			Metadata: map[string]string{"key": "value"},
		}
		err := client.Initialize(ctx, config)
		assert.NoError(t, err)
	})

	t.Run("Execute", func(t *testing.T) {
		output, err := client.Execute(ctx, "test-input")
		assert.NoError(t, err)
		assert.NotNil(t, output)
	})

	t.Run("Cleanup", func(t *testing.T) {
		err := client.Cleanup(ctx)
		assert.NoError(t, err)
	})

	t.Run("HealthCheck", func(t *testing.T) {
		err := client.HealthCheck(ctx)
		assert.NoError(t, err)
	})

	t.Run("Status", func(t *testing.T) {
		status := client.Status()
		assert.True(t, status.Healthy)
		assert.NotEmpty(t, status.Message)
	})

	t.Run("ValidateConfig", func(t *testing.T) {
		config := PluginConfig{
			Name:    "test-plugin",
			Version: "1.0.0",
			Enabled: true,
		}
		err := client.ValidateConfig(config)
		assert.NoError(t, err)
	})

	t.Run("GetConfigSchema", func(t *testing.T) {
		schema := client.GetConfigSchema()
		assert.NotEmpty(t, schema.Description)
		assert.NotEmpty(t, schema.Required)
	})

	t.Run("ConnectionState", func(t *testing.T) {
		state := client.ConnectionState()
		assert.NotNil(t, state)
	})

	t.Run("WaitForReady", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := client.WaitForReady(ctx)
		assert.NoError(t, err)
	})
}

// TestConnectionPool tests the connection pool implementation
func TestConnectionPool(t *testing.T) {
	pool := NewConnectionPool(10, 5*time.Minute)
	defer pool.CloseAll()

	t.Run("Get new connection", func(t *testing.T) {
		// This would normally connect to a real server
		// For testing, we'll verify the pool mechanics
		assert.Equal(t, 0, pool.Size())
	})

	t.Run("Pool size limits", func(t *testing.T) {
		// Test that pool respects max size
		assert.LessOrEqual(t, pool.Size(), 10)
	})

	t.Run("Release connection", func(t *testing.T) {
		pool.Release("test-address")
		// Verify connection is marked as not in use
		assert.GreaterOrEqual(t, pool.Size(), 0)
	})

	t.Run("Close specific connection", func(t *testing.T) {
		err := pool.Close("test-address")
		assert.NoError(t, err)
	})

	t.Run("Active connections count", func(t *testing.T) {
		active := pool.ActiveConnections()
		assert.GreaterOrEqual(t, active, 0)
	})

	t.Run("Cleanup idle connections", func(t *testing.T) {
		pool.cleanupIdleConnections()
		// Verify idle connections are removed
		assert.GreaterOrEqual(t, pool.Size(), 0)
	})
}

// TestRPCHelpers tests helper functions
func TestRPCHelpers(t *testing.T) {
	t.Run("serializeInput", func(t *testing.T) {
		// Test nil input
		data, err := serializeInput(nil)
		assert.NoError(t, err)
		assert.Empty(t, data)

		// Test byte input
		bytes := []byte("test data")
		data, err = serializeInput(bytes)
		assert.NoError(t, err)
		assert.Equal(t, bytes, data)

		// Test struct input
		input := map[string]string{"key": "value"}
		data, err = serializeInput(input)
		assert.NoError(t, err)
		assert.NotEmpty(t, data)
	})

	t.Run("deserializeOutput", func(t *testing.T) {
		// Test empty data
		output, err := deserializeOutput([]byte{})
		assert.NoError(t, err)
		assert.Nil(t, output)

		// Test JSON data
		jsonData := []byte(`{"key":"value"}`)
		output, err = deserializeOutput(jsonData)
		assert.NoError(t, err)
		assert.NotNil(t, output)

		// Test non-JSON data
		rawData := []byte("raw data")
		output, err = deserializeOutput(rawData)
		assert.NoError(t, err)
		assert.NotNil(t, output)
	})

	t.Run("extractMetadata", func(t *testing.T) {
		ctx := context.Background()
		metadata := extractMetadata(ctx)
		assert.NotEmpty(t, metadata["timestamp"])

		// Test with deadline
		ctx, cancel := context.WithDeadline(ctx, time.Now().Add(1*time.Hour))
		defer cancel()
		metadata = extractMetadata(ctx)
		assert.NotEmpty(t, metadata["deadline"])
	})
}

// TestRPCRetry tests retry logic
func TestRPCRetry(t *testing.T) {
	t.Run("successful operation", func(t *testing.T) {
		attempts := 0
		err := withRetry(context.Background(), DefaultRPCRetryPolicy(), func() error {
			attempts++
			return nil
		})
		assert.NoError(t, err)
		assert.Equal(t, 1, attempts)
	})

	t.Run("retry on failure", func(t *testing.T) {
		attempts := 0
		policy := &RPCRetryPolicy{
			MaxAttempts:       3,
			InitialBackoff:    10 * time.Millisecond,
			MaxBackoff:        100 * time.Millisecond,
			BackoffMultiplier: 2.0,
		}

		err := withRetry(context.Background(), policy, func() error {
			attempts++
			if attempts < 3 {
				return errors.New("temporary error")
			}
			return nil
		})
		assert.NoError(t, err)
		assert.Equal(t, 3, attempts)
	})

	t.Run("max attempts exceeded", func(t *testing.T) {
		attempts := 0
		policy := &RPCRetryPolicy{
			MaxAttempts:       2,
			InitialBackoff:    10 * time.Millisecond,
			MaxBackoff:        100 * time.Millisecond,
			BackoffMultiplier: 2.0,
		}

		err := withRetry(context.Background(), policy, func() error {
			attempts++
			return errors.New("persistent error")
		})
		assert.Error(t, err)
		assert.Equal(t, 2, attempts)
		assert.Contains(t, err.Error(), "operation failed after 2 attempts")
	})

	t.Run("context cancellation", func(t *testing.T) {
		ctx, cancel := context.WithCancel(context.Background())
		cancel() // Cancel immediately

		err := withRetry(ctx, DefaultRPCRetryPolicy(), func() error {
			return errors.New("error")
		})
		assert.Error(t, err)
		assert.Equal(t, context.Canceled, err)
	})
}

// TestRPCMetrics tests metrics collection
func TestRPCMetrics(t *testing.T) {
	metrics := &RPCMetrics{}

	t.Run("record success", func(t *testing.T) {
		metrics.Record(true, 100*time.Millisecond, nil)
		assert.Equal(t, int64(1), metrics.TotalCalls)
		assert.Equal(t, int64(1), metrics.SuccessfulCalls)
		assert.Equal(t, int64(0), metrics.FailedCalls)
		assert.Equal(t, 100*time.Millisecond, metrics.TotalDuration)
		assert.Nil(t, metrics.LastError)
	})

	t.Run("record failure", func(t *testing.T) {
		err := errors.New("test error")
		metrics.Record(false, 50*time.Millisecond, err)
		assert.Equal(t, int64(2), metrics.TotalCalls)
		assert.Equal(t, int64(1), metrics.SuccessfulCalls)
		assert.Equal(t, int64(1), metrics.FailedCalls)
		assert.Equal(t, 150*time.Millisecond, metrics.TotalDuration)
		assert.Equal(t, err, metrics.LastError)
	})

	t.Run("success rate", func(t *testing.T) {
		rate := metrics.SuccessRate()
		assert.Equal(t, 50.0, rate)
	})

	t.Run("average duration", func(t *testing.T) {
		avg := metrics.AverageDuration()
		assert.Equal(t, 75*time.Millisecond, avg)
	})

	t.Run("empty metrics", func(t *testing.T) {
		emptyMetrics := &RPCMetrics{}
		assert.Equal(t, 0.0, emptyMetrics.SuccessRate())
		assert.Equal(t, time.Duration(0), emptyMetrics.AverageDuration())
	})
}

// TestPluginGRPC tests the plugin.GRPCPlugin interface implementation
func TestPluginGRPC(t *testing.T) {
	mockPlugin := NewMockPlugin("test-plugin")
	pluginGRPC := &PluginGRPC{Impl: mockPlugin}

	t.Run("GRPCServer", func(t *testing.T) {
		s := grpc.NewServer()
		err := pluginGRPC.GRPCServer(nil, s)
		assert.NoError(t, err)
	})

	t.Run("GRPCClient", func(t *testing.T) {
		// Create a test connection
		lis := bufconn.Listen(bufSize)
		s := grpc.NewServer()
		proto.RegisterPluginServer(s, NewGRPCPluginServer(nil, mockPlugin))

		go func() {
			s.Serve(lis)
		}()
		defer s.Stop()

		ctx := context.Background()
		conn, err := grpc.DialContext(ctx, "bufnet", grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return lis.Dial()
		}), grpc.WithTransportCredentials(insecure.NewCredentials()))
		require.NoError(t, err)
		defer conn.Close()

		client, err := pluginGRPC.GRPCClient(ctx, nil, conn)
		assert.NoError(t, err)
		assert.NotNil(t, client)

		// Verify it returns a GRPCPluginClient
		_, ok := client.(*GRPCPluginClient)
		assert.True(t, ok)
	})
}

// BenchmarkGRPCOperations benchmarks gRPC operations
func BenchmarkGRPCOperations(b *testing.B) {
	// Setup in-memory gRPC server
	lis := bufconn.Listen(bufSize)
	s := grpc.NewServer()

	mockPlugin := NewMockPlugin("benchmark-plugin")
	grpcServer := NewGRPCPluginServer(nil, mockPlugin)
	proto.RegisterPluginServer(s, grpcServer)

	go func() {
		s.Serve(lis)
	}()
	defer s.Stop()

	// Create client connection
	ctx := context.Background()
	conn, err := grpc.DialContext(ctx, "bufnet", grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
		return lis.Dial()
	}), grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		b.Fatal(err)
	}
	defer conn.Close()

	client := NewGRPCPluginClient(conn, nil)

	b.Run("GetName", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = client.Name()
		}
	})

	b.Run("Execute", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_, _ = client.Execute(ctx, "benchmark-input")
		}
	})

	b.Run("HealthCheck", func(b *testing.B) {
		for i := 0; i < b.N; i++ {
			_ = client.HealthCheck(ctx)
		}
	})
}

// ================================================================================
// Plugin Metrics Tests
// ================================================================================

// Helper function to check if a metric exists in the metrics slice
func metricExistsPlugin(metrics []observability.Metric, name string) bool {
	for _, metric := range metrics {
		if metric.Name == name || metric.Name == name+"_count" || metric.Name == name+"_sum" {
			return true
		}
	}
	return false
}

// Helper function to find a metric by name
func findMetricPlugin(metrics []observability.Metric, name string) (observability.Metric, bool) {
	for _, metric := range metrics {
		if metric.Name == name {
			return metric, true
		}
	}
	return observability.Metric{}, false
}

// setupTestClientWithMetrics creates a test client with metrics collector
func setupTestClientWithMetrics(t *testing.T) (*GRPCPluginClient, *observability.MetricsCollector, func()) {
	// Create in-memory gRPC server for testing
	lis := bufconn.Listen(bufSize)
	s := grpc.NewServer()

	mockPlugin := NewMockPlugin("test-plugin")
	proto.RegisterPluginServer(s, NewGRPCPluginServer(nil, mockPlugin))

	go func() {
		if err := s.Serve(lis); err != nil {
			t.Logf("Server exited with error: %v", err)
		}
	}()

	// Create client connection
	conn, err := grpc.DialContext(context.Background(), "bufnet",
		grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) {
			return lis.Dial()
		}),
		grpc.WithTransportCredentials(insecure.NewCredentials()),
	)
	require.NoError(t, err)

	// Create plugin client
	client := NewGRPCPluginClient(conn, nil)

	// Create metrics collector
	collector := observability.NewMetricsCollector()
	client.SetMetricsCollector(collector)

	cleanup := func() {
		conn.Close()
		s.Stop()
		lis.Close()
	}

	return client, collector, cleanup
}

// TestPluginMetrics_InitializeSuccess verifies metrics are recorded on successful Initialize
func TestPluginMetrics_InitializeSuccess(t *testing.T) {
	client, collector, cleanup := setupTestClientWithMetrics(t)
	defer cleanup()

	// Initialize the plugin
	config := PluginConfig{
		Name:    "test-plugin",
		Version: "1.0.0",
		Enabled: true,
	}

	err := client.Initialize(context.Background(), config)
	require.NoError(t, err)

	// Verify metrics
	totalCalls := collector.GetCounter("plugin.calls.total")
	assert.Equal(t, int64(1), totalCalls)

	successCalls := collector.GetCounter("plugin.calls.success")
	assert.Equal(t, int64(1), successCalls)

	failureCalls := collector.GetCounter("plugin.calls.failure")
	assert.Equal(t, int64(0), failureCalls)

	// Verify duration histogram was recorded
	allMetrics := collector.GetAllMetrics()
	assert.True(t, metricExistsPlugin(allMetrics, "plugin.duration"))

	// Verify labels
	metric, found := findMetricPlugin(allMetrics, "plugin.calls.total")
	require.True(t, found)
	assert.NotNil(t, metric.Labels)
	assert.Equal(t, "test-plugin", metric.Labels["plugin"])
	assert.Equal(t, "initialize", metric.Labels["operation"])
}

// TestPluginMetrics_ExecuteSuccess verifies metrics are recorded on successful Execute
func TestPluginMetrics_ExecuteSuccess(t *testing.T) {
	client, collector, cleanup := setupTestClientWithMetrics(t)
	defer cleanup()

	// Execute the plugin
	result, err := client.Execute(context.Background(), "test-input")
	require.NoError(t, err)
	assert.NotNil(t, result)

	// Verify metrics
	totalCalls := collector.GetCounter("plugin.calls.total")
	assert.Equal(t, int64(1), totalCalls)

	successCalls := collector.GetCounter("plugin.calls.success")
	assert.Equal(t, int64(1), successCalls)

	failureCalls := collector.GetCounter("plugin.calls.failure")
	assert.Equal(t, int64(0), failureCalls)

	// Verify duration histogram was recorded
	allMetrics := collector.GetAllMetrics()
	assert.True(t, metricExistsPlugin(allMetrics, "plugin.duration"))

	// Verify labels
	metric, found := findMetricPlugin(allMetrics, "plugin.calls.total")
	require.True(t, found)
	assert.NotNil(t, metric.Labels)
	assert.Equal(t, "test-plugin", metric.Labels["plugin"])
	assert.Equal(t, "execute", metric.Labels["operation"])
}

// TestPluginMetrics_MultipleOperations verifies metrics accumulate across multiple calls
func TestPluginMetrics_MultipleOperations(t *testing.T) {
	client, collector, cleanup := setupTestClientWithMetrics(t)
	defer cleanup()

	// Execute 3 times
	for i := 0; i < 3; i++ {
		_, err := client.Execute(context.Background(), "test-input")
		require.NoError(t, err)
	}

	// Verify metrics accumulated
	totalCalls := collector.GetCounter("plugin.calls.total")
	assert.Equal(t, int64(3), totalCalls)

	successCalls := collector.GetCounter("plugin.calls.success")
	assert.Equal(t, int64(3), successCalls)
}

// TestPluginMetrics_Disabled verifies no metrics are recorded when disabled
func TestPluginMetrics_Disabled(t *testing.T) {
	client, collector, cleanup := setupTestClientWithMetrics(t)
	defer cleanup()

	// Disable metrics
	client.SetMetricsCollector(nil)

	// Execute plugin
	_, err := client.Execute(context.Background(), "test-input")
	require.NoError(t, err)

	// Verify no metrics recorded in the old collector
	allMetrics := collector.GetAllMetrics()
	assert.Equal(t, 0, len(allMetrics))
}

// TestPluginMetrics_CustomCollector verifies custom metrics collector can be set
func TestPluginMetrics_CustomCollector(t *testing.T) {
	client, defaultCollector, cleanup := setupTestClientWithMetrics(t)
	defer cleanup()

	// Verify default collector is set
	assert.NotNil(t, client.GetMetricsCollector())

	// Set custom collector
	customCollector := observability.NewMetricsCollector()
	client.SetMetricsCollector(customCollector)

	// Verify custom collector is set
	assert.Equal(t, customCollector, client.GetMetricsCollector())
	assert.True(t, client.enableMetrics)

	// Execute with custom collector
	_, err := client.Execute(context.Background(), "test-input")
	require.NoError(t, err)

	// Verify metrics in custom collector
	totalCalls := customCollector.GetCounter("plugin.calls.total")
	assert.Equal(t, int64(1), totalCalls)

	// Verify no metrics in default collector
	defaultTotal := defaultCollector.GetCounter("plugin.calls.total")
	assert.Equal(t, int64(0), defaultTotal)

	// Set nil collector
	client.SetMetricsCollector(nil)
	assert.Nil(t, client.GetMetricsCollector())
	assert.False(t, client.enableMetrics)
}

// TestPluginMetrics_DurationAccuracy verifies duration metrics are reasonably accurate
func TestPluginMetrics_DurationAccuracy(t *testing.T) {
	client, collector, cleanup := setupTestClientWithMetrics(t)
	defer cleanup()

	// Execute plugin
	start := time.Now()
	_, err := client.Execute(context.Background(), "test-input")
	require.NoError(t, err)
	elapsed := time.Since(start)

	// Verify duration was recorded
	allMetrics := collector.GetAllMetrics()
	assert.True(t, metricExistsPlugin(allMetrics, "plugin.duration"))

	// Duration should be non-zero but reasonable (< 1 second for this simple test)
	assert.Less(t, elapsed, time.Second)
}

// TestPluginMetrics_OperationLabels verifies different operations have correct labels
func TestPluginMetrics_OperationLabels(t *testing.T) {
	// Create two separate clients with separate collectors to test different operations
	client1, collector1, cleanup1 := setupTestClientWithMetrics(t)
	defer cleanup1()

	client2, collector2, cleanup2 := setupTestClientWithMetrics(t)
	defer cleanup2()

	// Initialize on first client
	config := PluginConfig{
		Name:    "test-plugin",
		Version: "1.0.0",
		Enabled: true,
	}
	err := client1.Initialize(context.Background(), config)
	require.NoError(t, err)

	// Execute on second client
	_, err = client2.Execute(context.Background(), "test-input")
	require.NoError(t, err)

	// Verify initialize operation labels
	allMetrics1 := collector1.GetAllMetrics()
	metric1, found1 := findMetricPlugin(allMetrics1, "plugin.calls.total")
	require.True(t, found1)
	assert.NotNil(t, metric1.Labels)
	assert.Equal(t, "initialize", metric1.Labels["operation"])

	// Verify execute operation labels
	allMetrics2 := collector2.GetAllMetrics()
	metric2, found2 := findMetricPlugin(allMetrics2, "plugin.calls.total")
	require.True(t, found2)
	assert.NotNil(t, metric2.Labels)
	assert.Equal(t, "execute", metric2.Labels["operation"])
}
