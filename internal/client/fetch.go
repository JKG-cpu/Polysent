package client

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"

	"github.com/JKG-cpu/Polysent/internal/data"
)

type Response struct {
	Status     string
	StatusCode int
	Headers    http.Header
	RateLimit  RateLimit
	Data       []byte
}

// RateLimit holds the data for checking the rate limit left
type RateLimit struct {
	Limit     int
	Remaining int
	Reset     int64
}

// APIError is the basic struct for an API Errors that occur when fetching pages
type APIError struct {
	Message          string `json:"message"`
	DocumentationURL string `json:"documentation_url"`
}

// QueryParams holds the params that will be sent with every request (almost all params will be used)
type QueryParams struct {
	PerPage   int
	State     string
	Multipage bool
	Page      int
}

// GetResponse is used for any GET method that does return an array (i.e. multiple objects are returned)
// POSSIBLE ERRORS: NoParameterError, HTTPStatusError URLParseError STRCONVError HTTPMultiStatusError JSONDecodeError
func GetResponse[T any](endPointSettings EndPointSettings, requestType ModelType) ([]T, error) {
	requestResponse, err := getRequest(endPointSettings, requestType)

	if err != nil {
		return nil, err
	}

	var result []T
	if err := json.Unmarshal(requestResponse.Data, &result); err != nil {
		return nil, &JSONDecodeError{
			Err:  err,
			Data: requestResponse.Data,
		}
	}

	return result, nil
}

// GetSingleResponse is used for any GET method that does NOT return an array (i.e. a single object is returned)
// POSSIBLE ERRORS: NoParameterError, HTTPStatusError URLParseError STRCONVError HTTPMultiStatusError JSONDecodeError
func GetSingleResponse[T any](endPointSettings EndPointSettings, requestType ModelType) (T, error) {
	var zero T
	requestResponse, err := getRequest(endPointSettings, requestType)

	if err != nil {
		return zero, err
	}

	var result T
	if err := json.Unmarshal(requestResponse.Data, &result); err != nil {
		return zero, err
	}

	return result, nil
}

// getRequest
// is meant to be run with a goroutine, returns a struct with output depending on the requestType
// POSSIBLE ERRORS: NoParameterError, HTTPStatusError URLParseError STRCONVError HTTPMultiStatusError JSONDecodeError
func getRequest(endPointSettings EndPointSettings, requestType ModelType) (Response, error) {
	if endPointSettings.repository == nil || endPointSettings.owner == nil || (requestType == USER && endPointSettings.user == nil) {
		var exceptionModel NoParameterError

		if endPointSettings.repository == nil {
			exceptionModel.RequiredParameters = append(exceptionModel.RequiredParameters, Repository)
		}

		if endPointSettings.owner == nil {
			exceptionModel.RequiredParameters = append(exceptionModel.RequiredParameters, RepositoryOwner)
		}

		if requestType == USER && endPointSettings.user == nil {
			exceptionModel.RequiredParameters = append(exceptionModel.RequiredParameters, User)
		}

		return Response{}, &exceptionModel
	}

	currentURL, params := formatURL(endPointSettings, requestType)

	bodyBytes, responseHeader, responseStatus, responseStatusCode, apiError := newRequest(currentURL, params, endPointSettings.token)

	if apiError != nil {
		return Response{
			Status:     responseStatus,
			StatusCode: responseStatusCode,
			Headers:    responseHeader,
		}, &HTTPStatusError{
			StatusCode: responseStatusCode,
			APIError:   apiError,
		}
	}

	// Check for multipage possibility
	finalData := bodyBytes

	if params.Multipage {
		links := parseLinkHeader(responseHeader.Get("Link"))
		lastURL, ok := links["last"]
		if ok {
			parsedURL, err := url.Parse(lastURL)

			if err != nil {
				return Response{
					Status:     responseStatus,
					StatusCode: responseStatusCode,
					Headers:    responseHeader,
				}, &URLParseError{
					Err: err,
					URL: lastURL,
				}
			}

			lastPageString := parsedURL.Query().Get("page")
			lastPage, err := strconv.Atoi(lastPageString)
			if err != nil {
				return Response{
					Status:     responseStatus,
					StatusCode: responseStatusCode,
					Headers:    responseHeader,
				}, &STRCONVError{
					Err:    err,
					Number: lastPageString,
				}
			}

			pageBodies := make([][]byte, lastPage-1)
			pageErrors := make([]*APIError, lastPage-1)
			var waitGroup sync.WaitGroup

			for page := 2; page <= lastPage; page++ {
				waitGroup.Add(1)
				go func(page int) {
					defer waitGroup.Done()
					pageParams := params
					pageParams.Page = page
					body, _, _, _, pageErr := newRequest(currentURL, pageParams, endPointSettings.token)
					pageBodies[page-2] = body
					pageErrors[page-2] = pageErr
				}(page)
			}

			waitGroup.Wait()

			var nonNilErrors []*APIError
			for _, pageErr := range pageErrors {
				if pageErr != nil {
					nonNilErrors = append(nonNilErrors, pageErr)
				}
			}

			if len(nonNilErrors) != 0 {
				return Response{
					Status:     responseStatus,
					StatusCode: responseStatusCode,
					Headers:    responseHeader,
				}, &HTTPMultiStatusError{
					StatusCode:  responseStatusCode,
					APIErrors:   nonNilErrors,
					RequestType: requestType,
				}
			}

			var mergedArray []json.RawMessage

			err = json.Unmarshal(bodyBytes, &mergedArray)
			if err != nil {
				return Response{
					Status:     responseStatus,
					StatusCode: responseStatusCode,
					Headers:    responseHeader,
				}, &JSONDecodeError{
					Err:  err,
					Data: bodyBytes,
				}
			}

			for _, pageBody := range pageBodies {
				var pageItems []json.RawMessage
				err := json.Unmarshal(pageBody, &pageItems)
				if err != nil {
					return Response{
						Status:     responseStatus,
						StatusCode: responseStatusCode,
						Headers:    responseHeader,
					}, &JSONDecodeError{
						Err:  err,
						Data: pageBody,
					}
				}
				mergedArray = append(mergedArray, pageItems...)
			}

			finalBytes, err := json.Marshal(mergedArray)
			if err != nil {
				return Response{
					Status:     responseStatus,
					StatusCode: responseStatusCode,
					Headers:    responseHeader,
				}, &JSONDecodeError{
					Err:  err,
					Data: finalBytes,
				}
			}

			finalData = finalBytes
		}
	}

	return Response{
		Status:     responseStatus,
		StatusCode: responseStatusCode,
		Headers:    responseHeader,
		Data:       finalData,
	}, nil
}

func formatURL(endPointSettings EndPointSettings, requestType ModelType) (string, QueryParams) {
	var builder strings.Builder
	var params QueryParams

	params.PerPage = 100

	builder.WriteString(fmt.Sprintf("https://api.github.com/repos/%s/%s", endPointSettings.owner, endPointSettings.repository))

	switch requestType {
	case BRANCH:
		builder.WriteString("/branches")
	case COMMIT:
		builder.WriteString("/commits")
	case ISSUES:
		builder.WriteString("/issues")
		params.State = "all" // TODO: Allow the user to specify state
		params.Multipage = true
	case PRS:
		builder.WriteString("/pulls")
		params.State = "all" // TODO: Allow the user to specify state
		params.Multipage = true
	case RELEASES:
		builder.WriteString("/releases")
	case TAGS:
		builder.WriteString("/tags")
	case USER:
		// endPointSettings.personalUser != ""
		builder.WriteString(fmt.Sprintf("/collaborators/%s/permission", endPointSettings.user))
	case REPOSITORY:
		// No need to add to builder, repo info just at repos/NAME/REPO

	default:
		fmt.Printf("No current default case set for URL formatting\n")
	}

	return builder.String(), params
}

func parseLinkHeader(header string) map[string]string {
	result := map[string]string{}
	if header == "" {
		return result
	}

	segments := strings.SplitSeq(header, ",")

	for segment := range segments {
		segment = strings.TrimSpace(segment)

		// Segment should look like <https://...>;rel="..."
		parts := strings.Split(segment, ";")
		if len(parts) < 2 {
			continue // Messed up data => Skip
		}

		urlPart := strings.Trim(parts[0], "<>")
		relPart := strings.TrimSpace(parts[1])
		relPart = strings.TrimPrefix(relPart, `rel="`)
		relPart = strings.TrimSuffix(relPart, `"`)

		result[relPart] = urlPart
	}

	return result
}

func newRequest(baseURL string, params QueryParams, token string) ([]byte, http.Header, string, int, *APIError) {
	request, _ := http.NewRequest("GET", baseURL, nil)

	request.Header.Set("Accept", "application/vnd.github+json")
	request.Header.Set("X-GitHub-Api-Version", "2022-11-28")
	request.Header.Set("User-Agent", data.APPNAME)
	request.Header.Set("Authorization", fmt.Sprintf("Bearer %s", token))

	query := request.URL.Query()
	query.Add("per_page", strconv.Itoa(params.PerPage))
	query.Add("state", params.State)

	if params.Page > 0 {
		query.Add("page", strconv.Itoa(params.Page))
	}

	request.URL.RawQuery = query.Encode()

	client := &http.Client{}
	response, err := client.Do(request)
	if err != nil {
		fmt.Printf("APIError sending request: %v\n", err)
		os.Exit(1)
	}

	bodyBytes, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Printf("APIError reading body: %v\n", err)
		os.Exit(1)
	}
	_ = response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		// APIError
		var apiError APIError
		_ = json.Unmarshal(bodyBytes, &apiError)
		return bodyBytes, response.Header, response.Status, response.StatusCode, &apiError
	}

	return bodyBytes, response.Header, response.Status, response.StatusCode, nil
}
