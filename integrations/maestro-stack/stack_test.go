package stack_test

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gorilla/websocket"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/redis/go-redis/v9"
	"go.opentelemetry.io/otel/propagation"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"
	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/credentials/insecure"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/metadata"
	"google.golang.org/grpc/status"
	"google.golang.org/grpc/test/bufconn"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protodesc"
	"google.golang.org/protobuf/reflect/protoreflect"
	"google.golang.org/protobuf/types/descriptorpb"
	"google.golang.org/protobuf/types/dynamicpb"
	"google.golang.org/protobuf/types/known/structpb"
	"google.golang.org/protobuf/types/known/timestamppb"
)

func TestProtobufPresenceAndProtoJSON(t *testing.T) {
	blob, err := os.ReadFile("testdata/stack.pb")
	if err != nil {
		t.Fatal(err)
	}
	set := new(descriptorpb.FileDescriptorSet)
	if err = proto.Unmarshal(blob, set); err != nil {
		t.Fatal(err)
	}
	files, err := protodesc.NewFiles(set)
	if err != nil {
		t.Fatal(err)
	}
	desc, err := files.FindDescriptorByName("stack.v1.GetDeviceRequest")
	if err != nil {
		t.Fatal(err)
	}
	request := dynamicpb.NewMessage(desc.(protoreflect.MessageDescriptor))
	limit := request.Descriptor().Fields().ByName("limit")
	if request.Has(limit) {
		t.Fatal("absent limit must lack presence")
	}
	request.Set(limit, protoreflect.ValueOfInt32(0))
	if !request.Has(limit) {
		t.Fatal("explicit zero must retain presence")
	}
	data, err := protojson.Marshal(request)
	if err != nil {
		t.Fatal(err)
	}
	var fields map[string]any
	if err = json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if fields["limit"] != float64(0) {
		t.Fatal(string(data))
	}
	desc, err = files.FindDescriptorByName("stack.v1.Device")
	if err != nil {
		t.Fatal(err)
	}
	device := dynamicpb.NewMessage(desc.(protoreflect.MessageDescriptor))
	f := device.Descriptor().Fields()
	device.Set(f.ByName("device_id"), protoreflect.ValueOfString("cpe-1"))
	device.Set(f.ByName("revision"), protoreflect.ValueOfInt64(9007199254740993))
	ts := timestamppb.New(time.Unix(0, 0))
	if err = ts.CheckValid(); err != nil {
		t.Fatal(err)
	}
	device.Set(f.ByName("observed_at"), protoreflect.ValueOfMessage(ts.ProtoReflect()))
	extras, err := structpb.NewStruct(map[string]any{"enabled": true})
	if err != nil {
		t.Fatal(err)
	}
	device.Set(f.ByName("extras"), protoreflect.ValueOfMessage(extras.ProtoReflect()))
	data, err = protojson.Marshal(device)
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(data, &fields); err != nil {
		t.Fatal(err)
	}
	if fields["revision"] != "9007199254740993" || fields["observedAt"] != "1970-01-01T00:00:00Z" || fields["deviceId"] != "cpe-1" {
		t.Fatal(string(data))
	}
	if err = protojson.Unmarshal([]byte(`{"typo":1}`), device); err == nil {
		t.Fatal("unknown field silently accepted")
	}
	if err = (protojson.UnmarshalOptions{DiscardUnknown: true}).Unmarshal([]byte(`{"typo":1}`), device); err != nil {
		t.Fatal(err)
	}
}

func TestGRPCRegistrationMetadataAndStatus(t *testing.T) {
	listener := bufconn.Listen(1 << 20)
	// Presence assertion is a transport lesson, NOT authentication of arbitrary metadata.
	interceptor := func(ctx context.Context, req any, info *grpc.UnaryServerInfo, next grpc.UnaryHandler) (any, error) {
		md, _ := metadata.FromIncomingContext(ctx)
		if len(md.Get("x-test-tenant")) != 1 {
			return nil, status.Error(codes.Unauthenticated, "test identity required")
		}
		return next(ctx, req)
	}
	server := grpc.NewServer(grpc.UnaryInterceptor(interceptor))
	hs := health.NewServer()
	hs.SetServingStatus("course", healthpb.HealthCheckResponse_SERVING)
	healthpb.RegisterHealthServer(server, hs)
	serveDone := make(chan error, 1)
	go func() { serveDone <- server.Serve(listener) }()
	t.Cleanup(func() { server.Stop(); _ = listener.Close(); <-serveDone })
	conn, err := grpc.NewClient("passthrough:///bufnet", grpc.WithTransportCredentials(insecure.NewCredentials()), grpc.WithContextDialer(func(context.Context, string) (net.Conn, error) { return listener.Dial() }))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	client := healthpb.NewHealthClient(conn)
	if _, err = client.Check(ctx, &healthpb.HealthCheckRequest{Service: "course"}); status.Code(err) != codes.Unauthenticated {
		t.Fatalf("%v", err)
	}
	verified := metadata.NewOutgoingContext(ctx, metadata.Pairs("x-test-tenant", "tenant-a"))
	response, err := client.Check(verified, &healthpb.HealthCheckRequest{Service: "course"})
	if err != nil || response.GetStatus() != healthpb.HealthCheckResponse_SERVING {
		t.Fatal(response, err)
	}
	if _, err = client.Check(verified, &healthpb.HealthCheckRequest{Service: "unknown"}); status.Code(err) != codes.NotFound {
		t.Fatal(err)
	}
}

func TestGorillaUpgradeOriginAndRoundtrip(t *testing.T) {
	upgrader := websocket.Upgrader{CheckOrigin: func(r *http.Request) bool { return r.Header.Get("Origin") == "https://ui.course.test" }}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}
		defer conn.Close()
		conn.SetReadLimit(1024)
		if err = conn.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
			return
		}
		kind, msg, err := conn.ReadMessage()
		if err != nil {
			return
		}
		if err = conn.SetWriteDeadline(time.Now().Add(3 * time.Second)); err != nil {
			return
		}
		_ = conn.WriteMessage(kind, msg)
	}))
	defer server.Close()
	url := "ws" + strings.TrimPrefix(server.URL, "http")
	if conn, response, err := websocket.DefaultDialer.Dial(url, http.Header{"Origin": []string{"https://evil.test"}}); err == nil {
		conn.Close()
		t.Fatal("bad origin accepted")
	} else if response == nil || response.StatusCode != http.StatusForbidden {
		t.Fatal(response, err)
	} else {
		response.Body.Close()
	}
	conn, response, err := websocket.DefaultDialer.Dial(url, http.Header{"Origin": []string{"https://ui.course.test"}})
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if response != nil {
		defer response.Body.Close()
	}
	if err = conn.SetWriteDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if err = conn.WriteMessage(websocket.TextMessage, []byte("hello")); err != nil {
		t.Fatal(err)
	}
	if err = conn.SetReadDeadline(time.Now().Add(3 * time.Second)); err != nil {
		t.Fatal(err)
	}
	_, msg, err := conn.ReadMessage()
	if err != nil || string(msg) != "hello" {
		t.Fatal(string(msg), err)
	}
	// No auth guarantee here: production must verify session before Upgrade.
}

func TestRedisAtomicConsumeAndTTL(t *testing.T) {
	mini := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mini.Addr()})
	defer client.Close()
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	if err := client.Set(ctx, "pending:state", "verifier-record", time.Minute).Err(); err != nil {
		t.Fatal(err)
	}
	result, err := client.GetDel(ctx, "pending:state").Result()
	if err != nil || result != "verifier-record" {
		t.Fatal(result, err)
	}
	if err = client.GetDel(ctx, "pending:state").Err(); !errors.Is(err, redis.Nil) {
		t.Fatal("replay", err)
	}
	if err = client.Set(ctx, "pending:expired", "record", time.Minute).Err(); err != nil {
		t.Fatal(err)
	}
	mini.FastForward(time.Minute)
	if err = client.GetDel(ctx, "pending:expired").Err(); !errors.Is(err, redis.Nil) {
		t.Fatal("expiry", err)
	}
}

func TestOTelPropagationAndPrometheusRegistry(t *testing.T) {
	exporter := tracetest.NewInMemoryExporter()
	provider := sdktrace.NewTracerProvider(sdktrace.WithSyncer(exporter))
	defer provider.Shutdown(context.Background())
	tracer := provider.Tracer("course")
	parentCtx, parent := tracer.Start(context.Background(), "incoming")
	carrier := propagation.MapCarrier{}
	propagation.TraceContext{}.Inject(parentCtx, carrier)
	extracted := propagation.TraceContext{}.Extract(context.Background(), carrier)
	childCtx, child := tracer.Start(extracted, "upstream")
	child.End()
	parent.End()
	if trace.SpanContextFromContext(childCtx).TraceID() != parent.SpanContext().TraceID() {
		t.Fatal("lost trace")
	}
	spans := exporter.GetSpans()
	if len(spans) != 2 || spans[0].Parent.SpanID() != parent.SpanContext().SpanID() {
		t.Fatal(spans)
	}
	registry := prometheus.NewRegistry()
	counter := prometheus.NewCounterVec(prometheus.CounterOpts{Name: "course_requests_total", Help: "Bounded requests"}, []string{"method", "outcome"})
	registry.MustRegister(counter)
	for i := 0; i < 1000; i++ {
		counter.WithLabelValues("GetDevice", "ok").Inc()
	}
	metrics, err := registry.Gather()
	if err != nil || len(metrics) != 1 || len(metrics[0].Metric) != 1 || metrics[0].Metric[0].Counter.GetValue() != 1000 {
		t.Fatal(metrics, err)
	}
}
