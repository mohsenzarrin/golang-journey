package main

const (
	moduleTypeRestful = iota
	moduleTypeSoap
)

type partyModule struct {
	moduleTitle string
	mtype       partyModuleType
}
type partyInfo struct {
	partyModule ///Composit & Embedding
	partyId     int
	partyName   string
}

type partyModuleType int

func main() {
	party1 := partyInfo{partyId: 1, partyName: "Apple@co"}
	party1.moduleTitle = "iTunesServices"
	party1.mtype = moduleTypeRestful
}
