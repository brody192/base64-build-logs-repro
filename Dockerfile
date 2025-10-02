FROM golang:1.25.0-alpine AS builder

WORKDIR /app

COPY . ./

RUN go build -o main main.go

RUN ./main 100

RUN ./main 2100

RUN ./main 2200

RUN ./main 2300

RUN ./main 2400

ENTRYPOINT ["./main"]

CMD ["100"]