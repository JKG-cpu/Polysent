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

	"github.com/JKG-cpu/Polysent/internal/client/models"
	"github.com/JKG-cpu/Polysent/internal/data"
)

type Response struct {
	Status     string
	StatusCode int
	Headers    http.Header
	RateLimit  RateLimit
	Data       []byte
	Error      *APIError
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

func GetResponse(endPointSettings EndPointSettings, requestType ModelType) {
	requestResponse := getRequest(endPointSettings, requestType)

	fmt.Printf("Response status for current request: %v / %v\n\n", requestResponse.Status, requestResponse.StatusCode)

	switch requestType {
	case BRANCH:
		var branch []models.Branch
		if err := json.Unmarshal(requestResponse.Data, &branch); err != nil {
			fmt.Printf("Error decoding json: %v\n", err)
			os.Exit(1)
		}

		for _, b := range branch {
			//var prettyJSON bytes.Buffer
			//raw, _ := json.Marshal(branch[i])
			//_ = json.Indent(&prettyJSON, raw, "", "   ")

			fmt.Println()
			//fmt.Printf("Raw Branch Data: %v\n", prettyJSON.String())
			fmt.Printf("Branch name: %v\nBranch commit: %v\nBranch SHA: %v\nProtected Branch?: %v\n", b.Name, b.Commit, b.Sha, b.Protected)
		}

	case COMMIT:
		var commits []models.Commit
		if err := json.Unmarshal(requestResponse.Data, &commits); err != nil {
			fmt.Printf("Error decoding json: %v\n", err)
			os.Exit(1)
		}

		for _, commit := range commits {
			//var prettyJSON bytes.Buffer
			//raw, _ := json.Marshal(commits[i])
			//_ = json.Indent(&prettyJSON, raw, "", "   ")
			//
			//fmt.Println()
			//fmt.Printf("Raw Branch Data: %v\n", prettyJSON.String())

			commitDetails := commit.Commit
			commitAuthor := commitDetails.Committer

			fmt.Printf("Commit Message: %v\nCommitter: %v\n", commitDetails.Message, commitAuthor.Name)
		}

	case ISSUES:
		var issues []models.Issues
		if err := json.Unmarshal(requestResponse.Data, &issues); err != nil {
			fmt.Printf("Error decoding json: %v\n", err)
			os.Exit(1)
		}

		// Filter out issues
		var onlyIssues []models.Issues
		for _, issue := range issues {
			if issue.PullRequest == nil {
				onlyIssues = append(onlyIssues, issue)
			}
		}

		for _, issue := range onlyIssues {
			fmt.Printf("Issue: %v\n", issue.Title)
		}

	case PRS:
		var pullRequests []models.PRs
		if err := json.Unmarshal(requestResponse.Data, &pullRequests); err != nil {
			fmt.Printf("Error decoding json: %v\n", err)
			os.Exit(1)
		}

		fmt.Println(len(pullRequests))

	case RELEASES:
		var releases []models.Release
		if err := json.Unmarshal(requestResponse.Data, &releases); err != nil {
			fmt.Printf("Error decoding json: %v\n", err)
			os.Exit(1)
		}

		for _, release := range releases {
			fmt.Printf("Release Name: %v\n", release.Name)
		}

	case REPOSITORY:
		var repository models.RepositoryInformation
		if err := json.Unmarshal(requestResponse.Data, &repository); err != nil {
			fmt.Printf("Error decoding json: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("Repo name: %v\nRepo full name: %v\nRepo owner: %v\n", repository.Name, repository.FullName, repository.Owner.Login)

	case TAGS:
		var tags []models.Tag
		if err := json.Unmarshal(requestResponse.Data, &tags); err != nil {
			fmt.Printf("Error decoding json: %v\n", err)
			os.Exit(1)
		}

		for _, tag := range tags {
			fmt.Printf("Tag name: %v\n", tag.Name)
		}

	case USER:
		var user models.PermissionResponse
		if err := json.Unmarshal(requestResponse.Data, &user); err != nil {
			fmt.Printf("Error decoding json: %v\n", err)
			os.Exit(1)
		}

		fmt.Println(user.User.Name)

	default:

	}
}

// getRequest
// Meant to be run with a goroutine, returns a struct with output depending on the requestType
func getRequest(endPointSettings EndPointSettings, requestType ModelType) Response {
	currentURL, params := formatURL(endPointSettings, requestType)

	bodyBytes, responseHeader, responseStatus, responseStatusCode, apiError := newRequest(currentURL, params, endPointSettings.token)

	if apiError != nil {
		return Response{
			Status:     responseStatus,
			StatusCode: responseStatusCode,
			Headers:    responseHeader,
			Error:      apiError,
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
				fmt.Printf("Error parsing URL %v: %v\n", lastURL, err)
				os.Exit(1)
			}

			lastPageString := parsedURL.Query().Get("page")
			lastPage, err := strconv.Atoi(lastPageString)
			if err != nil {
				fmt.Printf("Error parsing page number %v: %v\n", lastPageString, err)
				os.Exit(1)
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

			for i, pageErr := range pageErrors {
				if pageErr != nil {
					fmt.Printf("Error on page %v: %v\n", i+2, pageErr)
					os.Exit(1) // Maybe softer fail, displaying what pages couldn't be fetched
				}
			}

			var mergedArray []json.RawMessage

			err = json.Unmarshal(bodyBytes, &mergedArray)
			if err != nil {
				fmt.Printf("Error unmarshaling json: %v", err)
				os.Exit(1)
			}

			for _, pageBody := range pageBodies {
				var pageItems []json.RawMessage
				err := json.Unmarshal(pageBody, &pageItems)
				if err != nil {
					fmt.Printf("Error unmarshaling json: %v", err)
					os.Exit(1)
				}
				mergedArray = append(mergedArray, pageItems...)
			}

			finalBytes, err := json.Marshal(mergedArray)
			if err != nil {
				fmt.Printf("Error marshaling merged array results: %v\n", err)
				os.Exit(1)
			}

			finalData = finalBytes
		}
	}

	return Response{
		Status:     responseStatus,
		StatusCode: responseStatusCode,
		Headers:    responseHeader,
		Data:       finalData,
	}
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
		builder.WriteString(fmt.Sprintf("/collaborators/%s/permission", endPointSettings.personalUser))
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
	request, err := http.NewRequest("GET", baseURL, nil)

	if err != nil {
		fmt.Printf("Error creating request %v: %v\n", request, err)
		os.Exit(1)
	}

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
		fmt.Printf("Error sending request: %v\n", err)
		os.Exit(1)
	}

	bodyBytes, err := io.ReadAll(response.Body)
	if err != nil {
		fmt.Printf("Error reading body: %v\n", err)
		os.Exit(1)
	}
	_ = response.Body.Close()

	if response.StatusCode < 200 || response.StatusCode >= 300 {
		// Error
		var apiError APIError
		_ = json.Unmarshal(bodyBytes, &apiError)
		return bodyBytes, response.Header, response.Status, response.StatusCode, &apiError
	}

	return bodyBytes, response.Header, response.Status, response.StatusCode, nil
}
