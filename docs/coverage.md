# Test Coverage Raporu

**Tarih:** 2026-05-14

## Sonuçlar

| Paket | Coverage | Hedef | Durum |
|---|---|---|---|
| `internal/scoring` | 89.3% | %80+ | ✅ |
| `internal/provider` | 87.2% | %80+ | ✅ |
| `internal/cache` | 81.8% | %80+ | ✅ |
| `internal/handler` | 36.6% | — | ℹ️ |
| `internal/repository` | 0.0% | — | ℹ️ |
| `internal/sync` | 0.0% | — | ℹ️ |
| `go vet` | temiz | uyarı yok | ✅ |

## Notlar

- **handler**, **repository** ve **sync** paketleri canlı PostgreSQL ve Redis bağlantısı gerektirdiğinden unit test yerine integration test kapsamındadır. `docker-compose up` ile ayağa kaldırılan ortamda end-to-end olarak test edilebilir.
- **repository** mock interface testleri `internal/repository` paketinde `_test.go` dosyasında yer alır; concrete SQL kodunu coverage'a dahil etmez.

## Çalıştırma

```bash
cd search-service
go test ./... -cover
go vet ./...
```