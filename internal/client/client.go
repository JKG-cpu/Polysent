package client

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
