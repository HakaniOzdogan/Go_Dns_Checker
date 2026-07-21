# Frontend Mimarisi (Vue 3 + Vite)

## Genel Bakış
Vue 3 (Composition API) + Vite ile ayrı bir SPA. Go backend'e sadece REST API üzerinden istek atar (CORS ile).

## Kullanılacak Kütüphaneler
| İhtiyaç | Kütüphane | Not |
|---|---|---|
| Framework | Vue 3 (`<script setup>`) | Composition API tercih edilir |
| Build tool | Vite | Hızlı dev server, HMR |
| Routing | Vue Router | Sekmeler arası (Propagation / Records / WHOIS / Reverse / IP Lookup) URL bazlı gezinme için |
| State | Pinia (opsiyonel) | Basit tutulacaksa gerekmeyebilir, ama sonuçları sekmeler arası paylaşmak istersek işe yarar |
| HTTP client | `axios` veya native `fetch` | axios interceptor ile hata yönetimi kolaylaşır |
| Bayrak ikonları | `flag-icons` (CSS) veya emoji bayrak | Ülke bayraklarını göstermek için |
| Stil | Tailwind CSS veya sade CSS | Hızlı prototipleme için Tailwind önerilir |

## Sayfa/Sekme Yapısı
```
frontend/
├── src/
│   ├── main.js
│   ├── App.vue
│   ├── router/
│   │   └── index.js
│   ├── views/
│   │   ├── PropagationView.vue
│   │   ├── RecordsView.vue
│   │   ├── WhoisView.vue
│   │   ├── ReverseView.vue
│   │   └── IpLookupView.vue
│   ├── components/
│   │   ├── DomainInput.vue        # domain girişi + validasyon
│   │   ├── RecordTypeSelect.vue   # A/AAAA/MX/... dropdown
│   │   ├── ResultTable.vue        # propagation sonuç tablosu (bayrak+durum)
│   │   ├── StatusBadge.vue        # yeşil ✓ / kırmızı ✗ rozeti
│   │   └── LoadingSpinner.vue
│   ├── api/
│   │   └── dnsApi.js               # axios instance + endpoint fonksiyonları
│   └── assets/
├── index.html
├── vite.config.js
└── package.json
```

## Ana Kullanıcı Akışı (Propagation Checker)
1. Kullanıcı `PropagationView`'a girer
2. `DomainInput` bileşenine domain yazar (client-side regex ile temel format kontrolü)
3. `RecordTypeSelect`'ten kayıt tipi seçer (varsayılan: A)
4. "Sorgula" butonuna basar → `dnsApi.getPropagation(domain, type)` çağrılır
5. İstek sırasında `LoadingSpinner` gösterilir
6. Cevap gelince `ResultTable` her satırda: bayrak + ülke + şehir + resolver adı + dönen değer + `StatusBadge` (yeşil/kırmızı) gösterir
7. Üstte özet: "X/Y lokasyonda yayıldı" gibi bir progress bar/özet

## `dnsApi.js` Taslağı
```js
import axios from 'axios'

const api = axios.create({ baseURL: import.meta.env.VITE_API_BASE_URL })

export function getPropagation(domain, type) {
  return api.get('/propagation', { params: { domain, type } })
}
export function getRecords(domain) {
  return api.get('/records', { params: { domain } })
}
export function getWhois(domain) {
  return api.get('/whois', { params: { domain } })
}
export function getReverse(ip) {
  return api.get('/reverse', { params: { ip } })
}
export function getIpLookup(ip) {
  return api.get('/iplookup', { params: { ip } })
}
```

## Ortam Değişkenleri
- `.env` içinde `VITE_API_BASE_URL=http://localhost:8080/api`
- Prod ortamda bu değer gerçek backend URL'ine göre değişir

## UI/UX Notları
- Sekmeler arası geçiş Vue Router ile URL'e yansır (`/propagation`, `/records`, `/whois`, `/reverse`, `/iplookup`) — paylaşılabilir link olur
- Sonuç tablosunda uzun listelerde (20+ resolver) sayfalama yerine tek scroll edilebilir tablo yeterli
- Hata durumları (400/502) kullanıcıya toast/alert ile gösterilir, sayfa çökmemeli

## Yapılacaklar
- [ ] `npm create vite@latest frontend -- --template vue`
- [ ] Vue Router kurulumu ve 5 view için route tanımı
- [ ] `dnsApi.js` ve axios kurulumu
- [ ] `DomainInput`, `ResultTable`, `StatusBadge` bileşenleri
- [ ] Tailwind (veya seçilen stil çözümü) kurulumu
