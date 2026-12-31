# 1. Build backend
FROM golang:1.26 AS build
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -o /server ./cmd

# 2. Image akhir yang kecil
FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=build /server ./server
COPY frontend/ ./frontend/
USER nobody
EXPOSE 8080
CMD ["./server", "--web", "./frontend"]
