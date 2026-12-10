package engine

import (
	"os"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
)

// Unit tests must not discover developer database credentials via GoFrame's search paths.
func TestMain(m *testing.M) {
	adapter, err := gcfg.NewAdapterContent(`{}`)
	if err != nil {
		panic(err)
	}
	g.Cfg().SetAdapter(adapter)
	os.Exit(m.Run())
}
