package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/circleci-functions/toolkit/functionyaml"
	"github.com/circleci-functions/toolkit/sdk"
)

// outputs are the values the install command hands to later steps in the job,
// read with ${{ steps.<id>.outputs.<name> }}.
var outputs = []functionyaml.Output{
	{Name: "version", Type: "string", Description: "Exact Ruby version that was installed or, when none was asked for, found on PATH, such as 3.4.1, rather than the spec asked for."},
	{Name: "path", Type: "string", Description: "Root directory of the Ruby install, whether installed or found on PATH."},
}

// setOutputs sets the outputs for a Ruby of version installed at root.
func setOutputs(ctx context.Context, client *sdk.Client, version, root string) error {
	if err := setOutput(ctx, client, "version", version); err != nil {
		return err
	}
	return setOutput(ctx, client, "path", root)
}

func setOutput(ctx context.Context, client *sdk.Client, name string, value any) error {
	err := client.SetOutput(ctx, name, value)
	if err != nil && !errors.Is(err, sdk.ErrNoServer) && !errors.Is(err, sdk.ErrOutputsUnavailable) {
		return fmt.Errorf("set output %s: %w", name, err)
	}
	return nil
}
