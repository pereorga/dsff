# --- Build Stage ---
FROM golang:1.27-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS builder

WORKDIR /app

COPY go/go.mod go/go.sum ./

RUN go mod download

COPY go/ .

ENV CGO_ENABLED=0
RUN go build -tags=nethttpomithttp2 -trimpath -ldflags="-s -w" -o dsff

# --- Final Image ---
FROM scratch

WORKDIR /app

# include built binary
COPY --from=builder /app/dsff .

# include JSON data file
COPY data.json.gz .

# The CMS checkout also contains PHP, legacy scripts and the search index.
COPY public/css/main.min.css public/css/main.min.css.gz public/css/main.min.css.br public/css/
COPY public/js/search.min.js public/js/search.min.js.gz public/js/search.min.js.br public/js/
COPY public/img/by-nc-sa.svg public/img/uab.svg public/img/
COPY public/favicon.ico public/opensearch.xml public/robots.txt public/

EXPOSE 80

CMD ["./dsff"]
