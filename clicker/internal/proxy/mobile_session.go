package proxy

import (
	"sync"
	"github.com/vibium/clicker/internal/appium"
)

// MobileSession represents a mobile session connected to a client.
type MobileSession struct {
	AppiumClient *appium.Client
	Client       *ClientConn
	mu           sync.Mutex
	closed       bool
}

// NewMobileSession creates a new mobile session.
func NewMobileSession(client *ClientConn) *MobileSession {
	return &MobileSession{
		Client: client,
	}
}
