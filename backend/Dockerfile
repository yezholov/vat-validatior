# Stage 1: Build
FROM golang:1.25.4-alpine AS builder

# Install git
RUN apk add --no-cache git

WORKDIR /app
# Copy all code
COPY . .
# Tidy up dependencies
RUN go mod tidy

# Compile binary (CGO disabled for maximum portability)
RUN CGO_ENABLED=0 GOOS=linux go build -o main ./cmd/api/main.go

# Stage 2: Final minimal image
FROM alpine:latest
WORKDIR /root/
# Add certificates so Go can make HTTPS requests to VIES
RUN apk --no-cache add ca-certificates
# Copy compiled file
COPY --from=builder /app/main .

COPY --from=builder /app/migrations ./migrations

EXPOSE 8080
CMD ["./main"]