package client

import (
	"fmt"

	"github.com/JKG-cpu/Polysent/internal/data"
)

type EndPointSettings struct {
	owner      *string
	repository *string
	token      string
	user       *string
}

func getToken(t *data.TokenStore) string {
	token, err := t.Get()
	if err != nil {
		fmt.Printf("APIError getting token: %v\n", err) // TODO: Change Error Returned / Statement
		return ""
	}
	return token
}

func Initialize(RepositoryOwner *string, RepositoryName *string, t *data.TokenStore, personalProfile *string) EndPointSettings {
	return EndPointSettings{
		owner:      RepositoryOwner,
		repository: RepositoryName,
		token:      getToken(t),
		user:       personalProfile,
	}
}
