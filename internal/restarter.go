package internal

import (
	"context"

	tvbox "github.com/xxl6097/TVBoxWeb"
	"github.com/xxl6097/go-service/pkg/gs/igs"
)

// Restarter 把 go-service 的重启能力包装成 TVBoxWeb 的重启回调。
// 设置页「系统更新 → 重启服务」触发时由库调用。
func Restarter(gs igs.Service) tvbox.RestarterFunc {
	return func(_ context.Context) error {
		if gs != nil {
			return gs.Restart()
		}
		return nil
	}
}
