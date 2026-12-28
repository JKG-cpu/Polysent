package client

import (
	"bytes"
	"encoding/json"
	"fmt"
)

type EndPointParameterType string

var (
	Repository      EndPointParameterType = "repository"
	RepositoryOwner EndPointParameterType = "owner"
	User            EndPointParameterType = "user"
)

type NoParameterError struct {
	RequiredParameters []EndPointParameterType
}

func (n *NoParameterError) Error() string {
	return fmt.Sprintf("Parameters missing. Amount %v\n", len(n.RequiredParameters))
}

type HTTPStatusError struct {
	StatusCode int
	APIError   *APIError
}

func (h *HTTPStatusError) Error() string {
	return fmt.Sprintf("GitHub API returned status %v: %v\n", h.StatusCode, h.APIError)
}

type HTTPMultiStatusError struct {
	StatusCode  int
	APIErrors   []*APIError
	RequestType ModelType
}

func (h *HTTPMultiStatusError) Error() string {
	return fmt.Sprintf("Multiple API Errors occurred when fetching current information for %v\nStatus Code: %v\nError Amount: %v\n", h.RequestType, h.StatusCode, len(h.APIErrors))
}

type JSONDecodeError struct {
	Err  error
	Data []byte
}

func (j *JSONDecodeError) Error() string {
	var prettyJSON bytes.Buffer
	_ = json.Indent(&prettyJSON, j.Data, "", "   ")

	return fmt.Sprintf("APIError while decoding json data: %v\njson data: %v\n", j.Err, prettyJSON.String())
}

type URLParseError struct {
	Err error
	URL string
}

func (u *URLParseError) Error() string {
	return fmt.Sprintf("APIError while trying to parse the current URL %v: %v", u.Err, u.URL)
}

type STRCONVError struct {
	Err    error
	Number string
}

func (s *STRCONVError) Error() string {
	return fmt.Sprintf("APIError converting number %v: %v", s.Number, s.Err)
}
