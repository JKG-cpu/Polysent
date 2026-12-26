package client

import (
	"bufio"
	"errors"
	"fmt"
	"os"

	"github.com/JKG-cpu/Polysent/internal/data"
)

type ModelType int

const (
	BRANCH ModelType = iota
	COMMIT
	ISSUES
	PRS
	RELEASES
	REPOSITORY
	TAGS
	USER
)

func RunTest() {
	tokenStore, err := data.NewTokenStore()

	if err != nil {
		fmt.Printf("Error when getting token store: %v\n", err)
		return
	}

	token, err := tokenStore.Get()
	if errors.Is(err, data.ErrNoToken) {
		fmt.Printf("Enter your github token: ")
		scanner := bufio.NewScanner(os.Stdin)
		if scanner.Scan() {
			token = scanner.Text()
		}
	}

	err = tokenStore.Set(token)
	if err != nil {
		fmt.Printf("Error setting token: %v\n", err)
	}

	myToken, _ := tokenStore.Get()

	GetResponse(
		EndPointSettings{
			owner:        "JKG-cpu",   // Autofill later
			repository:   "OctoTrack", // Autofill later
			token:        myToken,
			personalUser: "JKG-cpu",
		},
		USER,
	)
}
