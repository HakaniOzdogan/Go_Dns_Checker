# Proje Yapısı ve Yol Haritası

## Nihai Klasör Yapısı
```
Go_Dns_Checker_proje5/
├── docs/                          # bu planlama dosyaları
│   ├── 00-genel-bakis.md
│   ├── 01-backend-mimarisi.md
│   ├── 02-dns-resolver-motoru.md
│   ├── 03-api-endpointleri.md
│   ├── 04-frontend-vue.md
│   ├── 05-whois-reverse-iplookup.md
│   └── 06-proje-yapisi-yol-haritasi.md
├── backend/
│   ├── main.go
│   ├── go.mod
│   ├── go.sum
│   ├── .env.example
│   ├── config/
│   ├── handlers/
│   ├── resolver/
│   ├── whois/
│   ├── geoip/
│   └── models/
└── frontend/
    ├── src/
    ├── index.html
    ├── vite.config.js
    ├── package.json
    └── .env.example
```

## Aşamalı Geliştirme Planı

### Aşama 1 — Backend Temeli
- [ ] `backend/` klasörü, `go mod init`
- [ ] chi router + CORS middleware ile boş bir `/api/health` endpoint çalışır hale getirilir
- [ ] `config/resolvers.go` — başlangıç resolver listesi (15-20 tane)

### Aşama 2 — DNS Records Lookup (en basit özellik, önce bu)
- [ ] `resolver/records.go` — tek domain için tüm kayıt tiplerini toplama
- [ ] `handlers/records_handler.go` + `/api/records` endpoint
- [ ] Bu özellik en basit olduğu için ilk test edilecek uçtan uca akış olacak

### Aşama 3 — Propagation Checker (ana özellik)
- [ ] `resolver/query.go` — tek resolver'a sorgu
- [ ] `resolver/propagation.go` — paralel sorgu + referans değer karşılaştırma
- [ ] `handlers/propagation_handler.go` + `/api/propagation` endpoint
- [ ] Farklı record type'larla (A, MX, TXT) manuel test

### Aşama 4 — WHOIS / Reverse DNS / IP Lookup
- [ ] `whois/client.go` + `/api/whois`
- [ ] Reverse DNS handler + `/api/reverse`
- [ ] `geoip/client.go` (ip-api.com ile başla) + `/api/iplookup`

### Aşama 5 — Frontend İskeleti
- [ ] Vite + Vue 3 projesi oluştur
- [ ] Vue Router ile 5 view (Propagation, Records, Whois, Reverse, IpLookup)
- [ ] `dnsApi.js` ile backend'e bağlantı, CORS testi

### Aşama 6 — Propagation UI (öncelikli görsel özellik)
- [ ] `DomainInput`, `RecordTypeSelect`, `ResultTable`, `StatusBadge` bileşenleri
- [ ] Bayrak gösterimi (`flag-icons` veya emoji)
- [ ] Özet progress bar ("X/Y lokasyonda eşleşiyor")

### Aşama 7 — Diğer Görünümler
- [ ] Records, Whois, Reverse, IpLookup için basit tablo/kart görünümleri

### Aşama 8 — Cilalama
- [ ] Hata durumları (toast/alert)
- [ ] Loading state'ler
- [ ] Responsive tasarım
- [ ] (Opsiyonel) WHOIS için basit cache

## Öncelik Sırası Gerekçesi
1. **Records Lookup önce** — en basit uçtan uca akış, mimarinin (backend katmanları + frontend bağlantısı) doğru kurulduğunu erken doğrular
2. **Propagation ikinci** — asıl karmaşık/değerli özellik, temel akış oturduktan sonra üzerine inşa edilir
3. **WHOIS/Reverse/IPLookup üçüncü** — birbirinden bağımsız, paralel geliştirilebilir küçük özellikler
4. **Frontend, backend'in en az bir endpoint'i çalışır olduktan sonra** başlamalı ki gerçek veriyle entegrasyon test edilebilsin

## Notlar
- Her aşama tamamlandığında bu dosyadaki ilgili checkbox'lar işaretlenerek ilerleme takip edilecek
- Mimariyle ilgili yeni kararlar alındıkça ilgili doküman (01-05) güncellenecek, bu dosya sadece yol haritasını tutar
