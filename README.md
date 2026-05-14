# İçerik Arama Servisi

Çok sağlayıcılı içerik arama ve puanlama API'si. Farklı formatlardaki (JSON, XML) dış sağlayıcılardan içerik çeker, normalize eder, puanlar ve PostgreSQL'de saklar. Sonuçlar Redis önbelleğiyle sunulur. Arama ve yönetim için PHP dashboard içerir.

---

## Teknoloji Seçimleri

| Katman | Teknoloji | Gerekçe |
|---|---|---|
| Backend API | Go 1.22+ (Chi router) | Düşük kaynak tüketimi, paralel provider fetch için güçlü goroutine desteği |
| Veritabanı | PostgreSQL 15 | Full-text arama (tsvector/GIN), etiketler için dizi tipi, UPSERT desteği |
| Önbellek | Redis 7 | Düşük gecikmeli sonuç önbellekleme, TTL ve SCAN tabanlı toplu silme |
| Dashboard | PHP 8.2 (vanilla) | Basit arama arayüzü için framework gereksiz, sade ve hızlı |
| Container | Docker + docker-compose | Tekrarlanabilir geliştirme ortamı |

---

## Mimari

```
┌─────────────────────────────────────────────────┐
│                 PHP Dashboard                    │
│  localhost:8081  →  http://api:8080 (dahili)    │
└────────────────────────┬────────────────────────┘
                         │ REST API
┌────────────────────────▼────────────────────────┐
│                  Go API (Chi)                    │
│                                                  │
│  SearchHandler → Cache → DB → SyncService       │
│  SyncHandler   → provider'lar (paralel fetch)   │
│  HealthHandler → DB ping + Redis ping            │
└───────┬──────────────────────────────┬──────────┘
        │                              │
┌───────▼───────┐            ┌────────▼────────┐
│  PostgreSQL   │            │     Redis        │
│  - providers  │◄───seed────│  providers:active│
│  - contents   │            │  search:* keys   │
└───────────────┘            └─────────────────┘
```

**Provider akışı:**
1. `providers:active` Redis'te var mı? → HIT: önbellekten döner
2. MISS → PostgreSQL `providers` tablosundan aktif provider'ları çek
3. Sonucu Redis'e yaz (TTL: 5 dk)
4. Her provider için ayrı goroutine açılır, içerikler paralel çekilir

**Adapter Pattern** — Her provider bir `ContentProvider` interface implementasyonu. Yeni provider eklemek için yalnızca yeni bir adapter yazılır; başka hiçbir kod değişmez.

**Arama Akışı:**
1. Redis'te önbelleğe bak (`search:{q}:{type}:{sort}:{page}:{limit}`)
2. Önbellek HIT → direkt döner
3. MISS → PostgreSQL'de ara
4. DB boşsa → sync tetikle (provider'lardan veri çek) → tekrar ara
5. Sonucu önbelleğe yaz, döndür

**Provider URL'leri env'da değil, DB'de saklanır** — Yeniden dağıtım gerektirmeden güncellenebilir.

---

## Hızlı Başlangıç

```bash
# 1. Repoyu klonla ve env dosyasını oluştur
cp .env.example .env

# 2. Tüm servisleri başlat
docker-compose up --build

# API:       http://localhost:8080
# Dashboard: http://localhost:8081
```

İlk başlatmada migration'lar otomatik çalışır ve provider seed verisi eklenir.

---

## API Referansı

### Arama

```
GET /api/v1/search?q=go&type=video&sort=score&page=1&limit=20
```

| Parametre | Zorunlu | Değerler | Varsayılan |
|---|---|---|---|
| `q` | evet | herhangi bir metin | — |
| `type` | hayır | `video`, `article` | tümü |
| `sort` | hayır | `score`, `relevance` | `score` |
| `page` | hayır | pozitif tam sayı | `1` |
| `limit` | hayır | 1–100 | `20` |

**Yanıt:**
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
      "tags": ["programming", "tutorial"],
      "published_at": "2024-03-15T10:00:00Z"
    }
  ],
  "total_count": 1,
  "page": 1,
  "limit": 20
}
```

### Sync

```
POST /api/v1/sync
```

Tüm aktif provider'lardan manuel olarak veri çeker, puanlar ve kaydeder.

```json
{
  "results": [
    {"provider": "provider1", "count": 4},
    {"provider": "provider2", "count": 4}
  ]
}
```

### Sağlık Kontrolü

```
GET /health
```

```json
{
  "status": "ok",
  "checks": {"db": "ok", "redis": "ok"}
}
```

---

## Puanlama Formülü

```
Final Skor = (Temel Puan × İçerik Türü Katsayısı) + Güncellik Puanı + Etkileşim Puanı

Temel Puan:
  Video:   views/1000 + likes/100
  Article: reading_time + reactions/50

İçerik Türü Katsayısı:
  Video:   1.5
  Article: 1.0

Güncellik Puanı:
  < 1 hafta : +5
  < 1 ay    : +3
  < 3 ay    : +1
  Daha eski : +0

Etkileşim Puanı:
  Video:   (likes/views) × 10   [views=0 ise 0]
  Article: (reactions/reading_time) × 5   [reading_time=0 ise 0]
```

**Örnek — Video** (views=15000, likes=1200, 3 gün önce yayınlandı):
- Temel: 15 + 12 = 27 × 1.5 = 40.5
- Güncellik: +5, Etkileşim: +0.8
- **Final: 46.3**

---

## Testler

```bash
make test
# veya
cd search-service && go test ./...
```

Kapsam hedefi: scoring ve provider katmanlarında %80+.

```bash
cd search-service && go test ./... -cover
cd search-service && go vet ./...
```

---

## Proje Yapısı

```
.
├── search-service/
│   ├── cmd/server/main.go          # Giriş noktası, bağımlılık kurulumu, graceful shutdown
│   ├── internal/
│   │   ├── domain/                 # Content, Provider, SearchParams entity'leri
│   │   ├── provider/               # JSON + XML adapter'ları, factory
│   │   ├── scoring/                # Puanlama hesaplayıcı
│   │   ├── repository/             # PostgreSQL CRUD
│   │   ├── cache/                  # Redis wrapper
│   │   ├── handler/                # HTTP handler'ları + Chi router
│   │   └── sync/                   # Fetch → puan → kaydet orkestrasyon
│   ├── migrations/                 # SQL migration dosyaları (golang-migrate)
│   └── pkg/migrate/                # Migration çalıştırıcı
├── dashboard/
│   ├── index.php                   # Arama arayüzü
│   ├── api.php                     # Go API wrapper fonksiyonları
│   └── style.css
├── docker-compose.yml
├── Makefile
└── .env.example
```

---

## Mimari Kararlar

- **ORM yok** — `pgx/v5` doğrudan kullanılır; SQL ve performans üzerinde tam kontrol
- **Interface odaklı** — `ContentRepository`, `ProviderRepository`, `Cache`, `ContentProvider` interface'dir; implementasyonlar değiştirilebilir
- **Pagination döngüsü yok** — Mock provider'lar statik dosya döndürür; tek GET yeterlidir
- **Provider URL'leri DB'de** — Migration ile seed edilir, yeniden dağıtım gerektirmeden güncellenebilir
- **Önbellek geçersizleştirme** — Sync sırasında yalnızca `search:*` key'leri silinir; `providers:active` kendi 5 dakikalık TTL'sine sahiptir