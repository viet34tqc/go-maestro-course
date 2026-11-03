# Recipe only: image not built during course verification.
ARG GO_IMAGE=golang:1.25.7
FROM ${GO_IMAGE} AS build
WORKDIR /src
COPY assets/server.go.txt ./main.go
RUN CGO_ENABLED=0 go build -trimpath -o /out/course-server ./main.go
FROM scratch
COPY --from=build /out/course-server /course-server
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/course-server"]
