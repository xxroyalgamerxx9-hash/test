FROM bitnami/golang:1.22.1 as builder

ENV GOPROXY=https://proxy.golang.org
ENV GOSUMDB=sum.golang.org

WORKDIR /app

COPY ./go/go.mod ./

RUN go mod download

COPY ./go ./

RUN CGO_ENABLED=0 GOOS=linux go build -o /tmp/docker-gs-ping
 
FROM alpine:latest

COPY --from=builder /tmp/docker-gs-ping /docker-gs-ping 

ENTRYPOINT [ "/docker-gs-ping" ]