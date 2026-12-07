package mocks_osc

import (
	"github.com/outscale/osc-sdk-go/services/osc/v3"
)

//go:generate mockgen -destination mock_osc.go -package mocks_osc -source generate.go
type Client interface {
	osc.ClientInterface
}
