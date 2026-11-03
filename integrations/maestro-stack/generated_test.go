package stack_test

import (
	"example.com/go-maestro/integrations/stack/pb"
	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"strings"
	"testing"
)

func TestGeneratedOptionalPresenceAndEnum(t *testing.T) {
	req := &pb.GetDeviceRequest{}
	if req.Limit != nil {
		t.Fatal("absent")
	}
	req.Limit = proto.Int32(0)
	field := req.ProtoReflect().Descriptor().Fields().ByNumber(2)
	if !req.ProtoReflect().Has(field) || req.GetLimit() != 0 {
		t.Fatal("explicit zero lost")
	}
	encoded, err := protojson.Marshal(req)
	if err != nil || !strings.Contains(string(encoded), `"limit":0`) {
		t.Fatal(string(encoded), err)
	}
	operation := &pb.Operation{OperationId: "op-1", State: pb.ActionState_ACTION_STATE_QUEUED}
	encoded, err = protojson.Marshal(operation)
	if err != nil || !strings.Contains(string(encoded), `"ACTION_STATE_QUEUED"`) {
		t.Fatal(string(encoded), err)
	}
}
