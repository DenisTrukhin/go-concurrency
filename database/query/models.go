package query

const (
	Get = "GET"
	Set = "SET"
	Del = "DEL"
)

type Request struct {
	Command string
	Key     string
	Value   *string
}
