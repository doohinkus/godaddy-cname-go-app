package main

type DNSRecord struct {
	Data     string `json:"data"`
	Name     string `json:"name"`
	TTL      int    `json:"ttl,omitempty"`
	Type     string `json:"type"`
	Port     int    `json:"port,omitempty"`
	Priority int    `json:"priority,omitempty"`
	Protocol string `json:"protocol,omitempty"`
	Service  string `json:"service,omitempty"`
	Weight   int    `json:"weight,omitempty"`
}

type APIError struct {
	Code    string          `json:"code"`
	Message string          `json:"message"`
	Fields  []APIErrorField `json:"fields"`
}

type APIErrorField struct {
	Name    string `json:"name"`
	Path    string `json:"path"`
	Type    string `json:"type"`
	Value   string `json:"value"`
	Message string `json:"message"`
}

type Domain struct {
	Domain    string `json:"domain"`
	Status    string `json:"status"`
	Expires   string `json:"expires"`
	CreatedAt string `json:"createdAt"`
}
