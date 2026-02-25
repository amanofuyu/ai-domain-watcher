package model

type RootDomain struct {
	ID         int    `json:"id"`
	DomainName string `json:"domain_name"`
	Registrar  string `json:"registrar"`
}

type Subdomain struct {
	ID         int    `json:"id"`
	Prefix     string `json:"prefix"`
	RecordType string `json:"record_type"`
	Value      string `json:"value"`
	DomainID   int    `json:"domain_id"`
}

type PingResponse struct {
	Status  string `json:"status"`
	Latency string `json:"latency,omitempty"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
