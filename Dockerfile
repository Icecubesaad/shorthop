FROM golang:1.23-alpine AS build
WORKDIR /src
COPY go.mod ./
COPY main.go main_test.go ./
RUN CGO_ENABLED=0 GOOS=linux go test ./... && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/shorthop .

FROM scratch
COPY --from=build /out/shorthop /shorthop
EXPOSE 8091
ENV PORT=8091
ENTRYPOINT ["/shorthop"]
