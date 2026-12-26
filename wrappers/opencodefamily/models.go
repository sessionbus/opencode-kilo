// SPDX-License-Identifier: MIT

package opencodefamily

import (
	"context"
	"errors"
	"strings"

	"github.com/sessionbus/peer-common/modelcatalog"
)

func (p *Wrapper) Models(ctx context.Context) ([]string, error) {
	return ListNativeModels(ctx, p.executable)
}

// ListNativeModels reads the native picker IDs in provider/model form.
func ListNativeModels(ctx context.Context, executable string) ([]string, error) {
	output, err := modelcatalog.Output(modelcatalog.Command(ctx, executable, "models"))
	if err != nil {
		return nil, err
	}
	models := []string{}
	for line := range strings.SplitSeq(string(output), "\n") {
		if line == "" {
			continue
		}
		provider, id, ok := strings.Cut(line, "/")
		if !ok || provider == "" || id == "" || strings.ContainsAny(line, "\t\r ") {
			return nil, errors.New("invalid native OpenCode/Kilo model catalog")
		}
		models = append(models, line)
	}
	return models, nil
}
