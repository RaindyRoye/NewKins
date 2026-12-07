package server

import (
	"testing"

	"github.com/gokins/gokins/comm"
)

func TestRunHbtp_EmptyHost(t *testing.T) {
	// runHbtp should return immediately when HbtpHost is empty
	origCfg := comm.Cfg
	defer func() { comm.Cfg = origCfg }()

	comm.Cfg.Server.HbtpHost = ""

	// This should not panic or hang
	runHbtp()
}
