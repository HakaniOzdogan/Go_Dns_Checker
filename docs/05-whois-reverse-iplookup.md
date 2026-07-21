# Ek Araçlar — WHOIS, Reverse DNS, IP Lookup

## 1. WHOIS Lookup

### Ne İşe Yarar
Bir domain'in kayıt sahibi, kayıt tarihi, bitiş tarihi, nameserver'ları ve durum bilgilerini gösterir.

### Teknik Yaklaşım
- `github.com/likexian/whois` — ham WHOIS sorgusu (TCP port 43 üzerinden ilgili WHOIS sunucusuna bağlanır)
- `github.com/likexian/whois-parser` — ham metni yapılandırılmış struct'a çevirir
- Akış: `whois.Whois(domain)` → ham string → `whoisparser.Parse(raw)` → `WhoisInfo` struct

### Bilinen Zorluklar
- Her TLD'nin (`.com`, `.net`, `.io`, `.tr` vb.) kendi WHOIS sunucusu ve format farklılıkları var; `likexian/whois` bunu büyük ölçüde otomatik yönetiyor ama bazı ülke TLD'leri (özellikle `.tr`) için parse hataları olabilir
- `.tr` domainleri için resmi WHOIS sunucusu farklı davranabilir; bu durumda ham veri (`raw`) her zaman kullanıcıya gösterilecek şekilde tasarlanmalı (parse başarısız olsa bile fallback)
- Rate limiting: Bazı WHOIS sunucuları sık sorguya karşı IP banlıyor — backend'de basit bir in-memory cache (örn. 10 dakika TTL) eklemek mantıklı

### Response Alanları (öncelikli)
`registrar`, `creationDate`, `expirationDate`, `updatedDate`, `nameServers[]`, `status[]`, `raw`

---

## 2. Reverse DNS (PTR) Lookup

### Ne İşe Yarar
Bir IP adresinin hangi hostname'e karşılık geldiğini gösterir (A/AAAA kaydının tersi).

### Teknik Yaklaşım
- Go standart kütüphanesi bu iş için yeterli: `net.LookupAddr(ip)` — sistem resolver'ı üzerinden PTR sorgusu yapar
- Alternatif olarak `miekg/dns` ile `in-addr.arpa.` (IPv4) veya `ip6.arpa.` (IPv6) formatında manuel PTR sorgusu da atılabilir — böylece belirli bir resolver'dan sorgulama imkanı da olur (opsiyonel gelişmiş özellik)

### Örnek
`8.8.8.8` → `dns.google.`

### Hata Durumları
- PTR kaydı yoksa boş liste döner, hata değildir (`hostnames: []`)
- Geçersiz IP formatı → `400 Bad Request`

---

## 3. IP Location Lookup (GeoIP)

### Ne İşe Yarar
Bir IP adresinin ülke, şehir, bölge ve yaklaşık koordinatlarını gösterir. Ayrıca propagation checker'daki resolver'ların haritada gösterilmesi için de kullanılabilir.

### Teknik Seçenekler
| Seçenek | Artı | Eksi |
|---|---|---|
| MaxMind GeoLite2 (yerel DB dosyası, `.mmdb`) | Ücretsiz, hızlı, dış API'ye bağımlı değil, offline çalışır | DB dosyasının periyodik güncellenmesi gerekir (aylık), MaxMind hesabı + lisans anahtarı gerekir |
| `ip-api.com` (ücretsiz public API) | Kurulum yok, hemen kullanılabilir | Rate limit var (45 istek/dk), prod için güvenilir değil |
| `ipinfo.io` | İyi veri kalitesi | Ücretsiz kotası sınırlı |

**Öneri:** Geliştirme aşamasında `ip-api.com` ile hızlı başla, prod'a geçerken MaxMind GeoLite2'ye taşı (`github.com/oschwald/geoip2-golang` kütüphanesi ile).

### Go Kütüphanesi (MaxMind için)
```go
import "github.com/oschwald/geoip2-golang"

db, _ := geoip2.Open("GeoLite2-City.mmdb")
record, _ := db.City(net.ParseIP(ip))
```

---

## Ortak Notlar
- Bu üç araç da propagation checker'dan bağımsız çalışabilir, ayrı geliştirilip test edilebilir
- Hepsi `backend/handlers/` altında ayrı handler, `backend/whois` ve `backend/geoip` altında ayrı client olarak yapılandırılacak (bkz. [01-backend-mimarisi.md](01-backend-mimarisi.md))

## Yapılacaklar
- [ ] `whois/client.go` — likexian whois + parser entegrasyonu, `.tr` için fallback
- [ ] Basit in-memory cache (örn. `sync.Map` + TTL) whois sonuçları için
- [ ] `geoip/client.go` — başlangıçta ip-api.com, sonra MaxMind'e geçiş için interface tasarımı
- [ ] Reverse DNS için `net.LookupAddr` tabanlı handler
