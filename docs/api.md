# API Referansı

Base URL: `http://localhost:8080`

---

## GET /api/v1/search

İçerik arama endpoint'i. Cache → DB → Sync akışını uygular.

### Query Parametreleri

| Parametre | Tip | Zorunlu | Varsayılan | Açıklama |
|---|---|---|---|---|
| `q` | string | evet | — | Arama sorgusu |
| `type` | string | hayır | (tümü) | `video` veya `article` |
| `sort` | string | hayır | `score` | `score` veya `relevance` |
| `page` | int | hayır | `1` | Sayfa numarası |
| `limit` | int | hayır | `20` | Sayfa başına sonuç (max: 100) |

### Başarılı Yanıt `200 OK`

```json
{
  "items": [
    {
      "id": 1,
      "provider_id": "provider1",
      "external_id": "v1",
      "title": "Go Programming Tutorial",
      "type": "video",
      "score": 46.3,
      "views": 15000,
      "likes": 1200,
      "duration": "15:30",
      "reading_time": 0,
      "reactions": 0,
      "tags": ["programming", "tutorial"],
      "published_at": "2024-03-15T10:00:00Z",
      "created_at": "2026-05-14T10:00:00Z",
      "updated_at": "2026-05-14T10:00:00Z"
    }
  ],
  "total_count": 8,
  "page": 1,
  "limit": 20
}
```

### Hata Yanıtları

| Kod | Durum | Açıklama |
|---|---|---|
| `400` | Bad Request | `q` eksik, geçersiz `type`/`sort`, `limit` > 100 |
| `500` | Internal Server Error | DB veya provider hatası |

**400 örneği:**
```json
{"error": "q parameter is required"}
```

---

## POST /api/v1/sync

Tüm aktif provider'lardan veri çeker, puanlar ve DB'ye kaydeder. Arama önbelleğini (`search:*`) temizler.

### İstek

Body gerekmez.

### Başarılı Yanıt `200 OK`

```json
{
  "results": [
    {
      "provider": "provider1",
      "count": 4
    },
    {
      "provider": "provider2",
      "count": 4
    }
  ]
}
```

Provider hata verirse `error` alanı eklenir:
```json
{
  "results": [
    {"provider": "provider1", "count": 4},
    {"provider": "provider2", "count": 0, "error": "connection refused"}
  ]
}
```

---

## GET /health

Servisin DB ve Redis bağlantılarını kontrol eder.

### Başarılı Yanıt `200 OK`

```json
{
  "status": "ok",
  "checks": {
    "db": "ok",
    "redis": "ok"
  }
}
```

### Kısmi Hata `503 Service Unavailable`

```json
{
  "status": "degraded",
  "checks": {
    "db": "ok",
    "redis": "error: connection refused"
  }
}
```

---

## Cache Davranışı

| Key Formatı | TTL | Ne Zaman Silinir |
|---|---|---|
| `search:{q}:{type}:{sort}:{page}:{limit}` | 5 dk | `POST /api/v1/sync` sonrası |
| `providers:active` | 5 dk | Otomatik (TTL sona erince) |

---

## Örnekler

```bash
# Video ara, skora göre sırala
curl "http://localhost:8080/api/v1/search?q=docker&type=video&sort=score"

# Article ara, 2. sayfa
curl "http://localhost:8080/api/v1/search?q=go&type=article&page=2&limit=10"

# Manuel sync tetikle
curl -X POST "http://localhost:8080/api/v1/sync"

# Sağlık kontrolü
curl "http://localhost:8080/health"
```