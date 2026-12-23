package client

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/JKG-cpu/Polysent/internal/data"
)

type Response struct {
	Status     string
	StatusCode int
	Headers    http.Header
	RateLimit  RateLimit
	Data       io.ReadCloser
	Error      *APIError
}

type RateLimit struct {
	Limit     int
	Remaining int
	Reset     int64
}

type APIError struct {
	Message          string `json:"message"`
	DocumentationURL string `json:"documentation_url"`
}

func GetResponse(endPointSettings EndPointSettings, requestType ModelType) {
	requestResponse := getRequest(endPointSettings, requestType)

	fmt.Printf("Response status for current request: %s", requestResponse.Status)
}

// getRequest
// Meant to be run with a goroutine, returns a struct with output depending on the requestType
func getRequest(endPointSettings EndPointSettings, requestType ModelType) Response {
	url := formatURL(endPointSettings, requestType)

	request, err := http.NewRequest("GET", url, nil)
	if err != nil {
		fmt.Printf("Error creating request: %v\n", err)
		os.Exit(1)
	}

	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	request.Header.Set("User-Agent", data.APPNAME)
	request.Header.Set("Authorization", fmt.Sprintf("Bearer %s", endPointSettings.token))

	client := &http.Client{}
	response, err := client.Do(request)
	if err != nil {
		fmt.Printf("Error sending request: %v\n", err)
		os.Exit(1)
	}

	defer func(Body io.ReadCloser) {
		err := Body.Close()
		if err != nil {
			fmt.Printf("Error closing body: %v\n", err)
		}
	}(response.Body)

	return Response{
		Status:     response.Status,
		StatusCode: response.StatusCode,
		Headers:    response.Header,
		Data:       response.Body,
	}
}

func formatURL(endPointSettings EndPointSettings, requestType ModelType) string {
	var builder strings.Builder

	builder.WriteString(fmt.Sprintf("https://api.github.com/repos/%s/%s", endPointSettings.owner, endPointSettings.repository))

	switch requestType {
	case BRANCH:
		builder.WriteString("/branches")
	case COMMIT:
		builder.WriteString("/commits")
	// Todo Setup Issues + PRs
	//case ISSUES:
	//	builder.WriteString("/branches")
	//case PRS:
	//	builder.WriteString("/branches")
	case RELEASES:
		builder.WriteString("/releases")
	case TAGS:
		builder.WriteString("/tags")
	case USER:
		builder.WriteString(fmt.Sprintf("/collaborators/%s/permissions", "USERNAME")) // Todo: Get username
	default:
		fmt.Printf("No current default case set for URL formatting")
	}

	return builder.String()
}
