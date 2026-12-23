package client

import "fmt"

const APPNAME string = "Polysent"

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
	GetResponse(initialize("JKG-cpu", "Polysent"), BRANCH)
	fmt.Println()
	fmt.Println()
	fmt.Println()

	GetResponse(initialize("JKG-cpu", "Polysent"), COMMIT)
	fmt.Println()
	fmt.Println()
	fmt.Println()

	GetResponse(initialize("JKG-cpu", "Polysent"), RELEASES)
	fmt.Println()
	fmt.Println()
	fmt.Println()

	GetResponse(initialize("JKG-cpu", "Polysent"), TAGS)
	fmt.Println()
	fmt.Println()
	fmt.Println()

	GetResponse(initialize("JKG-cpu", "Polysent"), USER)
	fmt.Println()
	fmt.Println()
	fmt.Println()
}
