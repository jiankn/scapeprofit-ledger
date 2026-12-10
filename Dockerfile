FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod ledger.go ./
COPY cmd ./cmd
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/scapeprofit-ledger ./cmd/scapeprofit-ledger

FROM scratch
LABEL org.opencontainers.image.title="ScapeProfit Ledger" \
      org.opencontainers.image.description="Summarize completed Grand Exchange trade CSV exports" \
      org.opencontainers.image.source="https://github.com/jiankn/scapeprofit-ledger" \
      org.opencontainers.image.licenses="MIT"
COPY --from=build /out/scapeprofit-ledger /scapeprofit-ledger
COPY LICENSE /LICENSE
USER 65532:65532
ENTRYPOINT ["/scapeprofit-ledger"]
