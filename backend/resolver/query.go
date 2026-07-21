package resolver

import (
	"fmt"
	"strings"
	"time"

	"github.com/miekg/dns"
)

// recordTypeMap, string record type isimlerini miekg/dns sabitlerine çevirir.
var recordTypeMap = map[string]uint16{
	"A":     dns.TypeA,
	"AAAA":  dns.TypeAAAA,
	"CNAME": dns.TypeCNAME,
	"MX":    dns.TypeMX,
	"TXT":   dns.TypeTXT,
	"NS":    dns.TypeNS,
	"SOA":   dns.TypeSOA,
	"CAA":   dns.TypeCAA,
}

// IsSupportedType, verilen record type'ın desteklenip desteklenmediğini döner.
func IsSupportedType(recordType string) bool {
	_, ok := recordTypeMap[strings.ToUpper(recordType)]
	return ok
}

// queryResolver, belirtilen resolver IP'sine tek bir DNS sorgusu atar ve
// dönen kayıtları string listesi olarak döner.
func queryResolver(domain, recordType, resolverIP string, timeout time.Duration) ([]string, error) {
	qtype, ok := recordTypeMap[strings.ToUpper(recordType)]
	if !ok {
		return nil, fmt.Errorf("desteklenmeyen record type: %s", recordType)
	}

	msg := new(dns.Msg)
	msg.SetQuestion(dns.Fqdn(domain), qtype)
	msg.RecursionDesired = true

	client := &dns.Client{Timeout: timeout}
	resp, _, err := client.Exchange(msg, resolverIP+":53")
	if err != nil {
		return nil, err
	}
	if resp.Rcode != dns.RcodeSuccess {
		return nil, fmt.Errorf("dns hata kodu: %s", dns.RcodeToString[resp.Rcode])
	}

	values := make([]string, 0, len(resp.Answer))
	for _, ans := range resp.Answer {
		values = append(values, formatRR(ans))
	}
	return values, nil
}

// formatRR, bir DNS resource record'unu kullanıcıya gösterilecek düz metne çevirir.
func formatRR(rr dns.RR) string {
	switch v := rr.(type) {
	case *dns.A:
		return v.A.String()
	case *dns.AAAA:
		return v.AAAA.String()
	case *dns.CNAME:
		return strings.TrimSuffix(v.Target, ".")
	case *dns.MX:
		return fmt.Sprintf("%d %s", v.Preference, strings.TrimSuffix(v.Mx, "."))
	case *dns.TXT:
		return strings.Join(v.Txt, " ")
	case *dns.NS:
		return strings.TrimSuffix(v.Ns, ".")
	case *dns.SOA:
		return fmt.Sprintf("%s %s %d", strings.TrimSuffix(v.Ns, "."), strings.TrimSuffix(v.Mbox, "."), v.Serial)
	case *dns.CAA:
		return fmt.Sprintf("%d %s %s", v.Flag, v.Tag, v.Value)
	default:
		return rr.String()
	}
}
