# DNS Resolver Motoru — Propagation Checker Mantığı

## Amaç
Bir domain + record type verildiğinde, **birden fazla DNS resolver'a paralel sorgu atıp**, her birinin cevabını ve durumunu (eşleşiyor/eşleşmiyor) döndürmek. Bu, dnschecker.org'un ana özelliğinin karşılığıdır.

## Neden `net.LookupHost` Yetmiyor?
Go'nun standart `net` paketi, işletim sisteminin yapılandırdığı **tek bir sistem resolver'ını** kullanır. Belirli bir DNS sunucusuna (örn. Japonya'daki bir resolver'a) özel olarak sorgu atmamıza izin vermez. Bu yüzden `github.com/miekg/dns` kullanılacak — bu kütüphane ile hedef DNS sunucusunun IP'sini belirtip doğrudan UDP/TCP port 53 üzerinden sorgu gönderebiliyoruz.

## Resolver Listesi (config/resolvers.go)
Sabit bir liste, her biri şu alanları içerir:
```go
type Resolver struct {
    CountryCode string // "US", "DE", "JP", "TR" ...
    CountryName string
    City        string
    Name        string // "Google Public DNS", "Cloudflare" ...
    IP          string // "8.8.8.8"
}
```

Başlangıç listesi (genişletilebilir):
| Ülke | İsim | IP |
|---|---|---|
| ABD | Google Public DNS | 8.8.8.8 |
| ABD | Cloudflare | 1.1.1.1 |
| ABD | Quad9 | 9.9.9.9 |
| ABD | OpenDNS | 208.67.222.222 |
| Almanya | DNS.WATCH | 84.200.69.80 |
| Türkiye | TTNET (bilinen public) | 195.175.39.39 |
| Japonya | IIJ | 103.2.57.5 |
| Avustralya | Cloudflare (Sidney PoP üzerinden anycast) | 1.0.0.1 |
| ... | ... | ... |

> Not: Cloudflare/Google gibi anycast IP'ler aslında "en yakın PoP"a yönlenir, gerçek ülke garantisi vermez. Bu sınırlama kullanıcıya arayüzde bir bilgi notu ("~") ile belirtilecek. Gerçek ülkeye özgü doğruluk için ileride yerel ISP resolver listesi genişletilebilir.

## Sorgu Akışı
1. Kullanıcıdan `domain` ve `recordType` (A, AAAA, CNAME, MX, TXT, NS, SOA, CAA) alınır
2. `resolver.CheckPropagation(ctx, domain, recordType)` çağrılır
3. Fonksiyon, resolver listesindeki her IP için bir goroutine başlatır (`errgroup` ile)
4. Her goroutine:
   - `miekg/dns` ile bir DNS mesajı oluşturur (`dns.Msg{}`, `SetQuestion`)
   - `dns.Client{Timeout: 3 * time.Second}` ile hedef resolver'a `Exchange` çağrısı yapar
   - Cevabı parse edip `PropagationResult` struct'ına doldurur
5. Tüm goroutine'ler bitince (veya timeout olunca) sonuçlar toplanır
6. **Referans değer belirleme**: En çok tekrar eden cevap (mod) referans kabul edilir; her satır bu referansla karşılaştırılıp `Match: true/false` işaretlenir
7. Sonuç listesi frontend'e JSON olarak döner

## Sonuç Veri Modeli
```go
type PropagationResult struct {
    CountryCode string   `json:"countryCode"`
    CountryName string   `json:"countryName"`
    City        string   `json:"city"`
    ResolverName string  `json:"resolverName"`
    Values      []string `json:"values"`      // birden fazla değer dönebilir (örn. MX)
    Match       bool     `json:"match"`
    Error       string   `json:"error,omitempty"` // timeout, NXDOMAIN vb.
    DurationMs  int64    `json:"durationMs"`
}
```

## Eşzamanlılık Detayları
- `context.WithTimeout(parent, 5*time.Second)` — tüm istek için üst limit
- Her resolver sorgusu ayrıca kendi 3 saniyelik timeout'una sahip (`dns.Client.Timeout`)
- `errgroup.Group` kullanılır ama **tek bir resolver'ın hatası diğerlerini iptal etmemeli** — bu yüzden klasik `errgroup.Go` yerine, her goroutine kendi hatasını `PropagationResult.Error` alanına yazar, üst seviyeye error olarak fırlatmaz. `errgroup` sadece "hepsi bitti mi" senkronizasyonu için kullanılır.

## DNS Records Lookup (tüm tipler tek domain için)
Propagation'dan farklı olarak burada **tek bir resolver** (örn. sistem varsayılanı ya da Cloudflare 1.1.1.1) kullanılır, ama **tüm record tipleri paralel sorgulanır**:
```go
recordTypes := []string{"A", "AAAA", "CNAME", "MX", "TXT", "NS", "SOA", "CAA"}
```
Her tip için ayrı goroutine, sonuçlar tek bir `map[string][]string` içinde birleştirilir.

## Yapılacaklar
- [ ] `config/resolvers.go` — en az 15-20 resolver ile başlangıç listesi
- [ ] `resolver/query.go` — tek resolver'a tek sorgu fonksiyonu
- [ ] `resolver/propagation.go` — paralel sorgu + karşılaştırma mantığı
- [ ] `resolver/records.go` — tüm tipleri tek domain için toplama
- [ ] Birim testler: sahte/mock resolver ile timeout ve NXDOMAIN senaryoları
