# build stage
FROM golang:1.25-alpine AS Build
WORKDIR /app
COPY . ./
RUN go mod download
RUN go build -o main .

# run stage
FROM alpine:3.19 AS Production
WORKDIR /app
COPY --from=Build /app/main /app/.env .
EXPOSE 5000
CMD ["./main"]