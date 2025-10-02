FROM golang:1.25.0-alpine AS builder

WORKDIR /app

COPY . ./

RUN go build -o main main.go

RUN ./main 2000

RUN ./main 2100

RUN ./main 2200

RUN ./main 2300

RUN ./main 2400

RUN ./main 2500

RUN ./main 3000

RUN ./main 3500

RUN ./main 4000

RUN ./main 4500

RUN ./main 5000

ENTRYPOINT ["./main"]

CMD ["100"]