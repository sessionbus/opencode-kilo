// SPDX-License-Identifier: MIT

package opencode

import (
	"context"

	"github.com/antst/sessionbus/bus/sdk/go"
	"github.com/sessionbus/opencode-kilo/wrappers/opencodefamily"
)

func (l *Lane) Models(ctx context.Context) ([]string, error) {
	host, ok := l.host.(*serviceHost)
	if !ok {
		return nil, sessionkit.ErrModelDiscoveryUnsupported
	}
	return opencodefamily.ListNativeModels(ctx, host.executable)
}
