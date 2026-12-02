# Go DNS Checker — DNS Kayıt Sorgulama ve Yayılım (Propagation) Kontrolü

> Bir domain'in DNS kayıtlarını tek ekranda listeleyen ve aynı kaydın dünyanın farklı yerlerindeki public DNS resolver'larda ne kadar yayıldığını paralel sorgularla karşılaştıran Go + Vue 3 web uygulaması.

---

## Hangi sorunu çözüyor?

Bir domain'in IP adresini, MX kaydını ya da nameserver'ını değiştirdiğinizde değişiklik her yerde aynı anda görünmez; resolver'lar eski cevabı TTL süresi boyunca önbellekte tutar. "Değişiklik yayıldı mı?" sorusunu cevaplamak için farklı ülkelerdeki resolver'lara tek tek `dig` atmak gerekir.

Go DNS Checker bu işi tek tıkla yapar:

```
Domain + kayıt tipi gir → 18 resolver kaydına paralel sorgu → En sık cevap = referans → Eşleşen / eşleşmeyen lokasyonlar
```

## Öne çıkan özellikler

| | Özellik | Ne işe yarar? |
|---|---|---|
| 🌍 | **Propagation kontrolü** | Seçilen kayıt tipi için ABD, Almanya, Türkiye, Japonya, Brezilya gibi farklı lokasyonlar için tanımlı 18 resolver kaydına aynı anda sorgu atar. |
| ⚖️ | **Otomatik referans değer** | Hatasız cevaplar arasında en sık tekrar eden cevap (mod) referans kabul edilir; her resolver bu değerle karşılaştırılıp `match` olarak işaretlenir. |
| 📋 | **Tüm kayıtları listeleme** | Bir domain için `A, AAAA, CNAME, MX, TXT, NS, SOA, CAA` kayıtlarının hepsi tek istekte, paralel olarak çekilir. |
| ⚡ | **Goroutine ile paralel sorgu** | Her resolver/kayıt tipi ayrı goroutine'de sorgulanır (`sync.WaitGroup`); sorgu başına 3–4 sn timeout ile yavaş bir resolver tüm cevabı bekletmez. |
| ⏱️ | **Resolver bazında süre ve hata** | Her satırda cevap süresi (ms) ve varsa hata mesajı (timeout, `NXDOMAIN` vb.) gösterilir. |
| 🧾 | **Okunabilir kayıt formatı** | `miekg/dns` resource record'ları sade metne çevrilir (ör. MX → `10 mail.example.com`, SOA → `ns mbox serial`). |

## Mimari

```mermaid
flowchart LR
    subgraph FE["Frontend (Vue 3 + Vite)"]
        PV["PropagationView<br/>/propagation"]
        RV["RecordsView<br/>/records"]
        API["api/dnsApi.js<br/>(axios)"]
        PV --> API
        RV --> API
    end

    subgraph BE["Backend (Go + chi)"]
        R["main.go<br/>chi router + CORS + Logger"]
        H["handlers/<br/>records · propagation · resolvers"]
        RES["resolver/<br/>GetAllRecords · CheckPropagation · queryResolver"]
        CFG["config/resolvers.go<br/>sabit resolver listesi"]
        M["models/dto.go"]
        R --> H --> RES
        RES --> CFG
        H --> M
    end

    API -- "HTTP /api/*" --> R
    RES -- "UDP :53 (miekg/dns)" --> DNS["Public DNS resolver'lar<br/>8.8.8.8 · 1.1.1.1 · 9.9.9.9 · 77.88.8.8 ..."]
```

- **`/api/records`** tek bir referans resolver'ı (`1.1.1.1`) kullanarak 8 kayıt tipini paralel sorgular.
- **`/api/propagation`** `config.Resolvers` listesindeki her resolver'a ayrı goroutine'de sorgu atar, sonuçları toplayıp referans değeri belirler.

## Teknoloji yığını

| Katman | Teknoloji |
|---|---|
| Backend | Go, [chi v5](https://github.com/go-chi/chi) router, `go-chi/cors` |
| DNS istemcisi | [`miekg/dns`](https://github.com/miekg/dns) |
| Yapılandırma | `joho/godotenv` (`.env`) |
| Frontend | Vue 3 (`<script setup>`), Vue Router 4, Vite |
| HTTP istemcisi | axios |

## Kurulum ve çalıştırma

Gereksinimler: Go (go.mod: `go 1.26`) · Node.js · npm

### Backend

```bash
cd backend
cp .env.example .env      # PORT=8080, ALLOWED_ORIGIN=http://localhost:5173
go mod download
go run .
```

Sunucu varsayılan olarak `http://localhost:8080` adresinde açılır. Sağlık kontrolü:

```bash
curl http://localhost:8080/api/health
# {"status":"ok"}
```

### Frontend

```bash
cd frontend
npm install
npm run dev               # http://localhost:5173
```

Frontend, backend adresini `frontend/.env` içindeki `VITE_API_BASE_URL` değişkeninden okur (varsayılan `http://localhost:8080/api`). Backend farklı bir porttan çalışıyorsa hem bu değeri hem de backend'deki `ALLOWED_ORIGIN` değerini güncelleyin.

| Değişken | Yer | Varsayılan | Açıklama |
|---|---|---|---|
| `PORT` | `backend/.env` | `8080` | Backend portu |
| `ALLOWED_ORIGIN` | `backend/.env` | `http://localhost:5173` | CORS için izin verilen frontend adresi |
| `VITE_API_BASE_URL` | `frontend/.env` | `http://localhost:8080/api` | Frontend'in istek attığı API kökü |

## API uç noktaları

| Metot | Yol | Parametreler | Açıklama |
|---|---|---|---|
| `GET` | `/api/health` | — | `{"status":"ok"}` döner |
| `GET` | `/api/records` | `domain` (zorunlu) | 8 kayıt tipinin tamamını döner |
| `GET` | `/api/propagation` | `domain` (zorunlu), `type` (varsayılan `A`) | Resolver bazında yayılım sonucu |
| `GET` | `/api/resolvers` | — | Sorgulanan sabit resolver listesi |

Desteklenen `type` değerleri: `A`, `AAAA`, `CNAME`, `MX`, `TXT`, `NS`, `SOA`, `CAA`. Geçersiz tip veya eksik `domain` için `400` ve standart hata gövdesi döner:

```json
{ "error": "domain parametresi zorunludur", "code": 400 }
```

Örnek `/api/propagation?domain=example.com&type=A` cevabının yapısı:

```json
{
  "domain": "example.com",
  "type": "A",
  "referenceValue": ["..."],
  "results": [
    {
      "countryCode": "TR",
      "countryName": "Turkey",
      "city": "Istanbul",
      "resolverName": "TTNET",
      "values": ["..."],
      "match": true,
      "durationMs": 0
    }
  ]
}
```

## Proje yapısı

```
Go_Dns_Checker/
├── backend/
│   ├── main.go                  # chi router, CORS, /api rotaları
│   ├── config/resolvers.go      # sorgulanan public resolver listesi (ülke, şehir, IP)
│   ├── handlers/                # HTTP katmanı: parametre doğrulama + JSON cevap
│   │   ├── records_handler.go
│   │   ├── propagation_handler.go
│   │   ├── resolvers_handler.go
│   │   └── common.go            # standart hata cevabı
│   ├── resolver/                # DNS motoru
│   │   ├── query.go             # tek resolver'a sorgu + RR formatlama
│   │   ├── records.go           # tüm kayıt tiplerini paralel çekme
│   │   └── propagation.go       # paralel sorgu + referans değer karşılaştırma
│   └── models/dto.go            # API cevap struct'ları
├── frontend/
│   └── src/
│       ├── views/               # PropagationView, RecordsView
│       ├── components/          # DomainInput, RecordTypeSelect, ResultTable, StatusBadge
│       ├── api/dnsApi.js        # axios istemcisi
│       └── router/index.js
└── docs/                        # tasarım ve planlama dokümanları
```

## Tasarım kararları

- **Katmanlı ama sade backend:** `handlers` yalnızca HTTP ile ilgilenir, DNS mantığı `resolver` paketinde, resolver listesi `config` paketinde durur. Yeni bir kayıt tipi eklemek `recordTypeMap` ve `formatRR` içine birer satır eklemek demektir.
- **Sistem resolver'ı yerine doğrudan sorgu:** Go'nun `net.Lookup*` fonksiyonları işletim sisteminin resolver'ını kullanır; propagation kontrolü için belirli bir IP'ye sorgu atmak gerektiğinden `miekg/dns` ile ham DNS mesajı gönderiliyor.
- **Referans değer = çoğunluk cevabı:** "Doğru" kaydı bilmeden yayılımı ölçmek için hatasız cevaplar arasında en sık görülen cevap referans seçiliyor.
- **Anycast uyarısı:** Google, Cloudflare ve Quad9 gibi anycast IP'ler sorgunun yapıldığı makineye en yakın PoP'a yönlenir; listedeki ülke/şehir bilgisi bu resolver'lar için temsilidir, coğrafi garanti vermez (bu not `config/resolvers.go` içinde de yer alıyor).

## Yol haritası

[`docs/`](docs/) klasöründe backend mimarisi, DNS motoru, API ve frontend tasarımına ait planlama dokümanları bulunur. WHOIS, Reverse DNS (PTR) ve IP Lookup araçları [`docs/05-whois-reverse-iplookup.md`](docs/05-whois-reverse-iplookup.md) içinde planlanmış, henüz kodlanmamıştır.

---

Bu proje, Arjeta'daki Go stajı (Temmuz 2026) kapsamında geliştirilmiştir.
