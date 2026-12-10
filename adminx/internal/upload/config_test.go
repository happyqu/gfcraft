package upload

import (
	"os"
	"testing"

	"github.com/gogf/gf/v2/frame/g"
	"github.com/gogf/gf/v2/os/gcfg"
)

func TestMain(m *testing.M) {
	adapter, err := gcfg.NewAdapterContent(`{}`)
	if err != nil {
		panic(err)
	}
	g.Cfg().SetAdapter(adapter)
	os.Exit(m.Run())
}
