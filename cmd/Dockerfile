FROM golang:1.27.4-bookworm AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /app/cmd/exe /app/cmd/

FROM alpine:3.23 AS runner
WORKDIR /app
COPY --from=builder /app/cmd/exe /app
COPY SKILL.md /app/SKILL.md 
ENV PROJECT_ROOT=/app
CMD ["/app/exe"]
