package hello

type response struct {
	Message string `json:"message"`
	Service string `json:"service"`
	Status  string `json:"status"`
}
