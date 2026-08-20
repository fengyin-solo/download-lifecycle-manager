// Package service 实现业务逻辑层。
package service

import (
	"dloader/internal/config"
	"dloader/internal/store"
	"dloader/pkg/logger"
)

// Service 聚合业务能力，持有数据访问与配置。
type Service struct {
	store store.Store
	log   *logger.Logger
	cfg   *config.Config
}

// New 构造服务实例。
func New(st store.Store, log *logger.Logger, cfg *config.Config) *Service {
	return &Service{store: st, log: log, cfg: cfg}
}
