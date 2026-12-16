FROM golang:1.27.5-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod tidy
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 GOAMD64=v3 go build -pgo=auto -ldflags="-s -w" -o bin/main main.go

FROM scratch
COPY --from=build /app/bin/main ./main
COPY --from=build /app/.env ./.env
EXPOSE 4000
CMD ["./main"]
