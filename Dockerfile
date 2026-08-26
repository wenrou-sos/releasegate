# 构建阶段
FROM golang:1.27 AS build
ARG TARGETARCH
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=${TARGETARCH} go build -trimpath -o /out/releasegate ./cmd/releasegate

# 运行阶段
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/releasegate /releasegate
EXPOSE 8080
ENTRYPOINT ["/releasegate"]
