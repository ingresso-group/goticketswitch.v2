package ticketswitch

import (
	"net/http"
	"net/url"
)

// Request represents a request to the API
type Request struct {
	Method   string
	Endpoint string
	Header   http.Header
	Values   url.Values
	Body     interface{}
	Puzzled  bool
	LogRaw   bool
}

// NewRequest creates an API request. For POST requests, a map[string]string
// body is sent as form data. Other non-nil bodies are encoded as JSON.
func NewRequest(method, endpoint string, body interface{}) *Request {
	r := Request{
		Method:   method,
		Endpoint: endpoint,
		Header:   make(http.Header),
		Values:   make(url.Values),
		Body:     body,
	}

	return &r
}

// SetValues set the parameters as url parameters in a set of values.
func (req *Request) SetValues(params map[string]string) {
	for k, v := range params {
		req.Values.Set(k, v)
	}
}

func (req *Request) encodeBody() ([]byte, string, error) {
	if params, ok := req.Body.(map[string]string); req.Method == http.MethodPost && ok {
		form := make(url.Values, len(params))
		for k, v := range params {
			form.Set(k, v)
		}
		return []byte(form.Encode()), "application/x-www-form-urlencoded", nil
	}

	data, err := marshal(req.Body)
	return data, "application/json", err
}
