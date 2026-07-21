package resolver

import (
	"context"
	"sync"
	"time"
)

// defaultResolverIP, records lookup için kullanılan tek referans resolver.
const defaultResolverIP = "1.1.1.1"

// recordTypesToFetch, /api/records endpoint'inin sorgulayacağı kayıt tipleri.
var recordTypesToFetch = []string{"A", "AAAA", "CNAME", "MX", "TXT", "NS", "SOA", "CAA"}

// GetAllRecords, verilen domain için tüm yaygın record tiplerini paralel olarak sorgular.
func GetAllRecords(ctx context.Context, domain string) map[string][]string {
	results := make(map[string][]string, len(recordTypesToFetch))
	var mu sync.Mutex
	var wg sync.WaitGroup

	for _, rt := range recordTypesToFetch {
		wg.Add(1)
		go func(recordType string) {
			defer wg.Done()
			values, err := queryResolver(domain, recordType, defaultResolverIP, 4*time.Second)
			mu.Lock()
			defer mu.Unlock()
			if err != nil {
				results[recordType] = []string{}
				return
			}
			results[recordType] = values
		}(rt)
	}

	wg.Wait()
	return results
}
