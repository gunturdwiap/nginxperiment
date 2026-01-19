FROM golang:1.24 AS builder
WORKDIR /src

COPY main.go .
COPY index.html .
COPY images/ ./images/

# This makes the resulting binary self-contained and runnable on scratch.
RUN CGO_ENABLED=0 go build -o /bin/server ./main.go

FROM scratch

COPY --from=builder /bin/server /bin/server

COPY --from=builder /src/index.html /index.html
COPY --from=builder /src/images/ /images/

CMD ["/bin/server"]