package httpx

type ResponseCode string

const (
	SUCCESS        ResponseCode = "S-000"
	INTERNAL_ERROR ResponseCode = "E-500"
)
