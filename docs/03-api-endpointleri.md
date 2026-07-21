# API Endpoint Tasarımı

## Genel Kurallar
- Base URL: `http://localhost:8080/api`
- Tüm cevaplar `application/json`
- Hata formatı standarttır:
```json
{
  "error": "invalid domain format",
  "code": 400
}
```

---

## 1. `GET /api/propagation`
DNS propagation checker — bir domain'in dünya genelinde farklı resolver'lardaki durumunu döner.

**Query params:**
- `domain` (zorunlu) — örn. `example.com`
- `type` (zorunlu) — `A | AAAA | CNAME | MX | TXT | NS | SOA | CAA`

**Örnek istek:**
```
GET /api/propagation?domain=example.com&type=A
```

**Örnek cevap:**
```json
{
  "domain": "example.com",
  "type": "A",
  "referenceValue": ["93.184.216.34"],
  "results": [
    {
      "countryCode": "US",
      "countryName": "United States",
      "city": "Mountain View",
      "resolverName": "Google Public DNS",
      "values": ["93.184.216.34"],
      "match": true,
      "durationMs": 42
    },
    {
      "countryCode": "TR",
      "countryName": "Turkey",
      "city": "Istanbul",
      "resolverName": "TTNET",
      "values": [],
      "match": false,
      "error": "timeout",
      "durationMs": 3000
    }
  ]
}
```

---

## 2. `GET /api/records`
Tek domain için tüm yaygın DNS kayıt tiplerini tek seferde döner (tek resolver üzerinden).

**Query params:**
- `domain` (zorunlu)

**Örnek cevap:**
```json
{
  "domain": "example.com",
  "records": {
    "A": ["93.184.216.34"],
    "AAAA": ["2606:2800:220:1:248:1893:25c8:1946"],
    "MX": ["10 mail.example.com"],
    "TXT": ["v=spf1 -all"],
    "NS": ["a.iana-servers.net", "b.iana-servers.net"],
    "CNAME": [],
    "SOA": ["sns.dns.icann.org. noc.dns.icann.org. ..."],
    "CAA": []
  }
}
```

---

## 3. `GET /api/whois`
**Query params:**
- `domain` (zorunlu)

**Örnek cevap:**
```json
{
  "domain": "example.com",
  "registrar": "RESERVED-Internet Assigned Numbers Authority",
  "creationDate": "1995-08-14T04:00:00Z",
  "expirationDate": "2026-08-13T04:00:00Z",
  "nameServers": ["a.iana-servers.net", "b.iana-servers.net"],
  "status": ["clientDeleteProhibited"],
  "raw": "..." // ham whois çıktısı, debug/gelişmiş görünüm için
}
```

---

## 4. `GET /api/reverse`
**Query params:**
- `ip` (zorunlu) — örn. `8.8.8.8`

**Örnek cevap:**
```json
{
  "ip": "8.8.8.8",
  "hostnames": ["dns.google."]
}
```

---

## 5. `GET /api/iplookup`
**Query params:**
- `ip` (zorunlu)

**Örnek cevap:**
```json
{
  "ip": "8.8.8.8",
  "countryCode": "US",
  "countryName": "United States",
  "city": "Mountain View",
  "region": "California",
  "org": "Google LLC",
  "lat": 37.4056,
  "lon": -122.0775
}
```

---

## 6. `GET /api/resolvers` (yardımcı endpoint)
Frontend'in dropdown/harita göstermek için resolver listesini çekebileceği statik endpoint.
```json
{
  "resolvers": [
    { "countryCode": "US", "countryName": "United States", "city": "Mountain View", "name": "Google Public DNS" },
    { "countryCode": "TR", "countryName": "Turkey", "city": "Istanbul", "name": "TTNET" }
  ]
}
```

---

## Hata Kodları Özeti
| Kod | Anlamı |
|---|---|
| 400 | Geçersiz domain/IP formatı veya desteklenmeyen record type |
| 404 | Domain bulunamadı (NXDOMAIN) — propagation'da bu aslında bir sonuçtur, records/whois'te 404 olabilir |
| 502 | Dış servise (whois sunucusu, geoip) erişilemedi |
| 504 | Tüm resolver'lar zaman aşımına uğradı |

## Yapılacaklar
- [ ] Her endpoint için chi route tanımı
- [ ] Query param validasyonu (domain regex, IP parse)
- [ ] Swagger/OpenAPI dökümantasyonu (opsiyonel, ileride)
