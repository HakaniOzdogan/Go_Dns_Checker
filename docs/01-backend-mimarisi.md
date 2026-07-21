# Backend Mimarisi (Go)

## Genel Bakış
Backend, Vue frontend'in tükettiği bir REST API sunar. Sorumlulukları:
- Gelen istekleri doğrulamak (domain formatı, record type geçerliliği, IP formatı)
- DNS resolver motorunu çağırıp sonuçları toplamak
- WHOIS / Reverse DNS / IP Lookup için ilgili istemcileri çağırmak
- Sonuçları JSON olarak dönmek
- CORS ayarlarını yönetmek (Vite dev server farklı porttan istek atacağı için)

## Kullanılacak Kütüphaneler
| İhtiyaç | Kütüphane | Not |
|---|---|---|
| HTTP router | `github.com/go-chi/chi/v5` | Hafif, standart `net/http` uyumlu, middleware desteği iyi |
| DNS sorgu | `github.com/miekg/dns` | Belirli resolver'a doğrudan sorgu atmak için şart |
| WHOIS | `github.com/likexian/whois` + `github.com/likexian/whois-parser` | Ham WHOIS + parse edilmiş çıktı |
| CORS | `github.com/go-chi/cors` | chi ile uyumlu resmi middleware |
| Config | `.env` + `github.com/joho/godotenv` veya basit JSON config | Resolver listesi, port, vb. |

## Katmanlı Yapı
```
backend/
├── main.go                  # entrypoint, router kurulumu, server başlatma
├── go.mod / go.sum
├── config/
│   └── resolvers.go          # sabit public resolver listesi (ülke, isim, IP)
├── handlers/                 # HTTP handler'lar (controller katmanı)
│   ├── propagation_handler.go
│   ├── records_handler.go
│   ├── whois_handler.go
│   ├── reverse_handler.go
│   └── iplookup_handler.go
├── resolver/                  # iş mantığı (service katmanı)
│   ├── query.go               # tek bir resolver'a sorgu atma
│   ├── propagation.go         # paralel çoklu resolver sorgusu + karşılaştırma
│   └── records.go             # tüm record tiplerini tek domain için toplama
├── whois/
│   └── client.go
├── geoip/
│   └── client.go               # IP -> konum
└── models/
    └── dto.go                  # request/response struct'ları
```

## Handler → Service Akışı
1. `handlers/` katmanı sadece HTTP request/response işini yapar: query param/body parse eder, `resolver/` servisini çağırır, hata varsa uygun HTTP status ile döner.
2. `resolver/` katmanı iş mantığını içerir, HTTP'den bağımsızdır — böylece ileride CLI ya da test yazmak kolaylaşır.
3. Hiçbir handler doğrudan `miekg/dns` çağırmaz; hep `resolver` paketinin fonksiyonlarını kullanır.

## Eşzamanlılık Yaklaşımı
- Çoklu resolver sorgusu için `errgroup.WithContext` kullanılacak (Google'ın `golang.org/x/sync/errgroup` paketi)
- Her sorguya **context timeout** (örn. 3-5 saniye) verilecek — bir resolver yanıt vermezse tüm istek kilitlenmemeli
- Bir resolver hata verirse/timeout olursa, o satır sonuçta "cevap yok / kırmızı" olarak işaretlenir, diğer resolver'ların sonucunu etkilemez

## Hata Yönetimi
- Geçersiz domain formatı → `400 Bad Request`
- Desteklenmeyen record type → `400 Bad Request`
- Tüm resolver'lar timeout olursa → `200 OK` ama tüm satırlar "no answer" (kısmi başarısızlık bir hata değil, sonuçtur)
- WHOIS servisi erişilemezse → `502 Bad Gateway`

## Konfigürasyon
- Sunucu portu, izin verilen origin (CORS), resolver timeout süresi gibi değerler `.env` dosyasından okunacak
- Resolver listesi kod içinde sabit bir slice olarak tutulacak (bkz. [02-dns-resolver-motoru.md](02-dns-resolver-motoru.md))

## Yapılacaklar (bu doküman kapsamında)
- [ ] `go mod init` ile modül oluştur
- [ ] chi router + CORS middleware kurulumu
- [ ] Katman iskeletlerini (boş fonksiyonlarla) oluştur
- [ ] `.env.example` dosyası ekle
