package export

import "testing"

func TestStreamExportConcurrencyLimit(t *testing.T) {
	release, err := tryAcquireStreamSlot(1)
	if err != nil {
		t.Fatal(err)
	}
	defer release()
	if extra, err := tryAcquireStreamSlot(1); err == nil {
		extra()
		t.Fatal("second export exceeded concurrency limit")
	}
	release()
	release() // 清理函数必须可以重复调用。
	next, err := tryAcquireStreamSlot(1)
	if err != nil {
		t.Fatal(err)
	}
	defer next()
	if extra, err := tryAcquireStreamSlot(1); err == nil {
		extra()
		t.Fatal("duplicate release incorrectly increased capacity")
	}
}
