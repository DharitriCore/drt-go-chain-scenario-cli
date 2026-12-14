package scencli

import (
	scenclibase "github.com/DharitriCore/drt-go-chain-scenario/clibase"
)

func ScenariosCLI(version string) {
	scenclibase.ScenariosCLI(version, &runConfig{})
}
