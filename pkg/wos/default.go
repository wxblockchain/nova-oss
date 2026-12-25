package wos

import (
	"github.com/china-wanxiang-blockchain/nova-common/logger"
	"sync"
)

var (
	Default   WxObjectStorageService
	once      sync.Once
	ossConfig *WxOssConfig
)

// InitDefault 初始化默认
func InitDefault(logger logger.Logger, config *WxOssConfig) error {
	var err error
	once.Do(func() {
		ossConfig = config
		Default, err = New(config, logger)
	})
	return err
}
