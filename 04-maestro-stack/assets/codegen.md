# Codegen recipe — real protoc, separate output

Use pinned protoc and plugins. `GOOGLEAPIS_DIR` contains public google/api/annotations.proto and http.proto; `PROTOBUF_INCLUDE` contains public well known .proto files. Both are explicit dependencies, not magically supplied by the course. In this workspace the read-only repository third_party tree can provide both includes.

```sh
protoc --version
protoc -I. -I"$GOOGLEAPIS_DIR" -I"$PROTOBUF_INCLUDE" --include_imports --include_source_info --descriptor_set_out=stack.pb stack.proto
protoc -I. -I"$GOOGLEAPIS_DIR" -I"$PROTOBUF_INCLUDE" --go_out=paths=source_relative:./generated --go-grpc_out=paths=source_relative:./generated stack.proto
```

Create `generated` first, install pinned protoc-gen-go/protoc-gen-go-grpc in an isolated tool directory and add it to PATH. Default module doesn't import generated files. Optional module checks in a descriptor generated from stack.proto and uses dynamicpb; gRPC health integration uses official generated health client/server code. Descriptor compilation is validated; Envoy execution is not.
