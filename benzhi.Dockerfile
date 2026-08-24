FROM golang:1.26.2-bookworm
ENV GOPROXY=off GOSUMDB=off GOTOOLCHAIN=local CGO_ENABLED=1
WORKDIR /workspace
COPY go.mod go.sum ./
COPY vendor ./vendor
COPY . .
RUN go build -mod=vendor -o /opt/beamsafe ./cmd/beamsafe
CMD ["/opt/beamsafe", "-addr", "0.0.0.0:21216", "-data", "/tmp/beamsafe", "-web", "/workspace/web"]
