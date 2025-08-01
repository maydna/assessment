FROM golang:1.22-alpine AS stage1

WORKDIR /app

COPY go.mod .

COPY *.go ./

RUN CGO_ENABLED=0 GOOS=linux go build -o server .

# Final stage
FROM alpine

COPY --from=stage1 /app/server /server

#default port
ENV LISTEN_PORT=8080

ENTRYPOINT ["/server"]