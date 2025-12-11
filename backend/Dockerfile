FROM golang:1.25-alpine3.21 AS build

WORKDIR /app

COPY go.mod go.sum .

RUN go mod download

COPY . .

RUN go build -o ./parts-backend ./cmd/main.go

FROM scratch

COPY --from=build app/parts-backend /bin/parts

CMD ["bin/parts"]