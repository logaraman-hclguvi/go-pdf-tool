FROM golang:1.25-bookworm
# Install PDF rendering + OCR tools
RUN apt-get update && \
    apt-get install -y --no-install-recommends \
        tesseract-ocr \
        tesseract-ocr-eng \
        poppler-utils \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Copy Go dependency files first
COPY go.mod go.sum ./

RUN go mod download

# Copy project
COPY . .

CMD ["go", "run", "main.go"]