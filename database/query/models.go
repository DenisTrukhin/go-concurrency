package query

const (
	Get = "GET"
	Set = "SET"
	Del = "DEL"
)

const (
	GetDelQueryLen = 2
	SetQueryLen    = 3
)

type Request struct {
	Command string
	Key     string
	Value   string
}
