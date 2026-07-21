package config

// Resolver, propagation checker'ın sorgu atacağı bilinen bir public DNS resolver'ı tanımlar.
type Resolver struct {
	CountryCode string
	CountryName string
	City        string
	Name        string
	IP          string
}

// Resolvers, başlangıç seviyesi sabit resolver listesi.
// Not: Anycast IP'ler (Google, Cloudflare, Quad9 vb.) gerçek bir ülke garantisi vermez,
// en yakın PoP'a yönlenir. Bu liste zamanla genişletilebilir.
var Resolvers = []Resolver{
	{CountryCode: "US", CountryName: "United States", City: "Mountain View", Name: "Google Public DNS", IP: "8.8.8.8"},
	{CountryCode: "US", CountryName: "United States", City: "San Francisco", Name: "Cloudflare", IP: "1.1.1.1"},
	{CountryCode: "US", CountryName: "United States", City: "Berkeley", Name: "Quad9", IP: "9.9.9.9"},
	{CountryCode: "US", CountryName: "United States", City: "San Jose", Name: "OpenDNS", IP: "208.67.222.222"},
	{CountryCode: "DE", CountryName: "Germany", City: "Berlin", Name: "DNS.WATCH", IP: "84.200.69.80"},
	{CountryCode: "NL", CountryName: "Netherlands", City: "Amsterdam", Name: "Cloudflare (EU)", IP: "1.0.0.1"},
	{CountryCode: "TR", CountryName: "Turkey", City: "Istanbul", Name: "TTNET", IP: "195.175.39.39"},
	{CountryCode: "JP", CountryName: "Japan", City: "Tokyo", Name: "IIJ", IP: "103.2.57.5"},
	{CountryCode: "AU", CountryName: "Australia", City: "Sydney", Name: "Cloudflare (APAC)", IP: "1.0.0.2"},
	{CountryCode: "SG", CountryName: "Singapore", City: "Singapore", Name: "Google (APAC)", IP: "8.8.4.4"},
	{CountryCode: "GB", CountryName: "United Kingdom", City: "London", Name: "Quad9 (EU)", IP: "9.9.9.10"},
	{CountryCode: "BR", CountryName: "Brazil", City: "Sao Paulo", Name: "Level3", IP: "209.244.0.3"},
	{CountryCode: "IN", CountryName: "India", City: "Mumbai", Name: "Google (Asia)", IP: "8.8.8.8"},
	{CountryCode: "RU", CountryName: "Russia", City: "Moscow", Name: "Yandex DNS", IP: "77.88.8.8"},
	{CountryCode: "CA", CountryName: "Canada", City: "Toronto", Name: "OpenDNS (CA)", IP: "208.67.220.220"},
	{CountryCode: "FR", CountryName: "France", City: "Paris", Name: "FDN", IP: "80.67.169.12"},
	{CountryCode: "ZA", CountryName: "South Africa", City: "Johannesburg", Name: "Google (Africa)", IP: "8.8.4.4"},
	{CountryCode: "KR", CountryName: "South Korea", City: "Seoul", Name: "Quad9 (Asia)", IP: "9.9.9.9"},
}
