package biz

import (
	"testing"
	"time"

	"github.com/BitofferHub/ztimer/internal/conf"
	"google.golang.org/protobuf/types/known/durationpb"
)

func TestCallbackClient(t *testing.T) {
	defaults := NewCallbackClient(&conf.Data{})
	if defaults.timeoutDuration != 5*time.Second || defaults.readLimitBytes != 4<<20 {
		t.Errorf("unexpected defaults for older configs: %+v", defaults)
	}

	custom := NewCallbackClient(&conf.Data{Callback: &conf.Data_Callback{
		Timeout:        durationpb.New(250 * time.Millisecond),
		ReadLimitBytes: 2048,
	}})
	if custom.timeoutDuration != 250*time.Millisecond || custom.readLimitBytes != 2048 {
		t.Errorf("unexpected callback options: %+v", custom)
	}
}
