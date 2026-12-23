package client

type EndPointSettings struct {
	owner      string
	repository string
	token      string
}

func getToken() string {
	return "" // Todo: CHANGE LATER TO LOAD FROM CONFIG
}

func initialize(RepositoryOwner string, RepositoryName string) EndPointSettings {
	return EndPointSettings{
		owner:      RepositoryOwner,
		repository: RepositoryName,
		token:      getToken(),
	}
}
