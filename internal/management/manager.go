// Package management
// This will be managing all of the technical communications that have to happened
// between each package.
// It is meant to be called via Run().
package management

import (
	"fmt"
	"os"

	"github.com/JKG-cpu/Polysent/internal/client"
	"github.com/JKG-cpu/Polysent/internal/data"
)

var (
	tokenStore       *data.TokenStore
	settings         *data.Settings
	endPointSettings client.EndPointSettings
)

// init loads data needed before program starts
func init() {
	var err error

	tokenStore, err = data.NewTokenStore()
	if err != nil {
		fmt.Printf("APIError occurred while settings up TokenStore: %v\n", err)
		os.Exit(1)
	}

	settings, err = data.LoadSettings()
	if err != nil {
		fmt.Printf("APIError occurred while fetching settings: %v\n", err)
		os.Exit(1)
	}

	endPointSettings = client.Initialize(settings.RepositoryOwner, settings.Repository, tokenStore, settings.User)

	fmt.Printf("Current Settings:\n    - Repository Owner: %v\n    - Repository: %v\n    - Personal Account: %v\n", settings.RepositoryOwner, settings.Repository, settings.User)
}

func Run() {
	// init ui
}
