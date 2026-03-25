FROM golang:1.24 AS builder
WORKDIR /app
COPY go.mod .
COPY main.go .
RUN go build -o dicom-gen main.go

FROM golang:1.24-bookworm
RUN apt-get update && apt-get install -y --no-install-recommends dcmtk && rm -rf /var/lib/apt/lists/*
COPY --from=builder /app/dicom-gen /usr/local/bin/dicom-gen
WORKDIR /data
ENTRYPOINT ["dicom-gen"]
