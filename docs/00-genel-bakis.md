# Genel Bakış — DNS Checker Paneli

## Amaç
[dnschecker.org](https://dnschecker.org) tarzında, DNS ile ilgili birden fazla aracı tek panelde toplayan bir sistem geliştirmek.

## Kapsam
Tek bir özellik değil, **genel bir DNS araç paneli**:
1. DNS Propagation Checker (ana özellik)
2. DNS Records Lookup (tüm kayıt tipleri tek seferde)
3. WHOIS Lookup
4. Reverse DNS (PTR) Lookup
5. IP Location Lookup

## Teknoloji Kararları
| Katman | Seçim | Gerekçe |
|---|---|---|
| Backend | Go | Proje adı zaten Go_Dns_Checker; goroutine'ler paralel resolver sorgusu için ideal |
| Frontend | Vue 3 + Vite | Kullanıcı tercihi |
| DNS sorgu kütüphanesi | `miekg/dns` | Go'nun standart `net` paketi sistem resolver'ını kullanır, belirli bir DNS sunucusuna sorgu atmaya izin vermez. `miekg/dns` ile istediğimiz resolver'a doğrudan sorgu gönderebiliriz |
| Resolver kaynağı | Bilinen public DNS resolver'lar (sabit liste) | Ücretsiz, dış bağımlılık yok. Google/Cloudflare/Quad9/OpenDNS + çeşitli ülkelerin bilinen public resolver'ları |
| İletişim | REST API (JSON) | Backend ve frontend ayrı çalışacağı için (Vite dev server + Go API) |

## Mimari Diyagram (üst seviye)
```
[Vue Frontend (Vite, :5173)]
        │  fetch/axios (CORS)
        ▼
[Go Backend API (:8080)]
        │
        ├── resolver engine (miekg/dns) ──► paralel sorgu ──► [Resolver 1] [Resolver 2] ... [Resolver N]
        ├── whois client
        ├── reverse dns (PTR)
        └── ip geolocation
```

## Alt Dokümanlar
- [01-backend-mimarisi.md](01-backend-mimarisi.md) — Go backend genel yapısı
- [02-dns-resolver-motoru.md](02-dns-resolver-motoru.md) — Paralel multi-resolver sorgu mantığı, propagation checker
- [03-api-endpointleri.md](03-api-endpointleri.md) — REST API tasarımı, request/response şemaları
- [04-frontend-vue.md](04-frontend-vue.md) — Vue arayüz yapısı, bileşenler, sayfa akışı
- [05-whois-reverse-iplookup.md](05-whois-reverse-iplookup.md) — Diğer araçlar (WHOIS, PTR, GeoIP)
- [06-proje-yapisi-yol-haritasi.md](06-proje-yapisi-yol-haritasi.md) — Klasör yapısı ve aşamalı geliştirme planı

## Durum
Proje henüz sıfırdan başlıyor — hiçbir kod yazılmadı. Bu dosyalar planlama aşamasının çıktısıdır, implementasyon henüz başlamadı.
