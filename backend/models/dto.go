package models

// PropagationResult, tek bir resolver'dan dönen propagation sonucunu temsil eder.
type PropagationResult struct {
	CountryCode  string   `json:"countryCode"`
	CountryName  string   `json:"countryName"`
	City         string   `json:"city"`
	ResolverName string   `json:"resolverName"`
	Values       []string `json:"values"`
	Match        bool     `json:"match"`
	Error        string   `json:"error,omitempty"`
	DurationMs   int64    `json:"durationMs"`
}

// PropagationResponse, /api/propagation endpoint'inin tam cevabıdır.
type PropagationResponse struct {
	Domain         string              `json:"domain"`
	Type           string              `json:"type"`
	ReferenceValue []string            `json:"referenceValue"`
	Results        []PropagationResult `json:"results"`
}

// RecordsResponse, /api/records endpoint'inin cevabıdır.
type RecordsResponse struct {
	Domain  string              `json:"domain"`
	Records map[string][]string `json:"records"`
}

// ErrorResponse, tüm hata cevapları için standart format.
type ErrorResponse struct {
	Error string `json:"error"`
	Code  int    `json:"code"`
}
