package resolver

import (
	"strings"
	"sync"
	"time"

	"dnschecker/config"
	"dnschecker/models"
)

// CheckPropagation, verilen domain+recordType için tüm bilinen resolver'lara
// paralel sorgu atar ve sonuçları bir referans değerle karşılaştırır.
func CheckPropagation(domain, recordType string) models.PropagationResponse {
	resolvers := config.Resolvers
	results := make([]models.PropagationResult, len(resolvers))
	var wg sync.WaitGroup

	for i, r := range resolvers {
		wg.Add(1)
		go func(idx int, res config.Resolver) {
			defer wg.Done()
			start := time.Now()
			values, err := queryResolver(domain, recordType, res.IP, 3*time.Second)
			duration := time.Since(start).Milliseconds()

			result := models.PropagationResult{
				CountryCode:  res.CountryCode,
				CountryName:  res.CountryName,
				City:         res.City,
				ResolverName: res.Name,
				DurationMs:   duration,
			}
			if err != nil {
				result.Error = err.Error()
				result.Values = []string{}
			} else {
				result.Values = values
			}
			results[idx] = result
		}(i, r)
	}

	wg.Wait()

	reference := determineReference(results)
	for i := range results {
		results[i].Match = results[i].Error == "" && valuesEqual(results[i].Values, reference)
	}

	return models.PropagationResponse{
		Domain:         domain,
		Type:           strings.ToUpper(recordType),
		ReferenceValue: reference,
		Results:        results,
	}
}

// determineReference, en sık tekrar eden (mod) cevabı referans değer olarak seçer.
func determineReference(results []models.PropagationResult) []string {
	counts := make(map[string]int)
	values := make(map[string][]string)

	for _, r := range results {
		if r.Error != "" || len(r.Values) == 0 {
			continue
		}
		key := strings.Join(r.Values, ",")
		counts[key]++
		values[key] = r.Values
	}

	var bestKey string
	bestCount := 0
	for key, count := range counts {
		if count > bestCount {
			bestCount = count
			bestKey = key
		}
	}
	return values[bestKey]
}

func valuesEqual(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}
