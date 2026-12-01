package main

import (
	"errors"
	"os"

	"github.com/piyush-gambhir/jenkins-cli/cli-go/cmd"
	"github.com/piyush-gambhir/jenkins-cli/cli-go/internal/client"
	"github.com/piyush-gambhir/jenkins-cli/cli-go/internal/output"
)

func main() {
	if err := cmd.RootCmd().Execute(); err != nil {
		statusCode := 0
		if apiErr, ok := errors.AsType[*client.APIError](err); ok {
			statusCode = apiErr.StatusCode
		}
		outFmt, _ := output.ParseFormat(cmd.OutputFormat)
		output.WriteError(os.Stderr, outFmt, err, statusCode)
		os.Exit(1)
	}
}
