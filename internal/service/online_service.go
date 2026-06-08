package service

import (
	"context"
	"crypto/md5"
	"fmt"
	"gotest/internal/cache"
	"gotest/internal/repository"
	"gotest/internal/utils/okey"
	"time"

	"github.com/spf13/viper"
)

// OnlineService 在线服务
type OnlineService struct {
	repo *repository.OnlineRepository
}

// NewOnlineService 创建在线服务实例
func NewOnlineService() *OnlineService {
	return &OnlineService{
		repo: repository.NewOnlineRepository(),
	}
}

func (s *OnlineService) Update(ctx context.Context, uid int64) (string, error) {
	if uid <= 0 {
		return "", fmt.Errorf("invalid uid")
	}

	sk := s.generateSessionKey(uid)

	data := map[string]interface{}{
		"uid":        uid,
		"sk":         sk,
		"updateTime": time.Now().Unix(),
	}

	key := okey.Online(uid)

	if err := cache.HMSet(ctx, key, data); err != nil {
		return "", err
	}

	return sk, nil
}

// generateSessionKey 生成 sk，等价于 PHP 的 md5($uid . microtime() . salt)
func (s *OnlineService) generateSessionKey(uid int64) string {
	salt := viper.GetString("encryptSalt") // 从 viper 读取配置

	// microtime() ≈ 当前时间戳 + 微秒
	now := time.Now()
	micro := now.Unix()*1000000 + int64(now.Nanosecond()/1000)

	raw := fmt.Sprintf("%d%d%s", uid, micro, salt)

	hash := md5.Sum([]byte(raw))
	return fmt.Sprintf("%x", hash)
}
