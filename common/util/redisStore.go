// redis存取验证码
package util

import (
	"admin-go-api/common/constant"
	"admin-go-api/pkg/redis"
	"context"
	"log"
	"time"
)

var ctx = context.Background()

type RedisStore1 struct{}

// 存验证码
func (r RedisStore1) Set(id string, value string) {
	key := constant.LOGIN_CODE + id
	err := redis.RedisDb.Set(ctx, key, value, time.Minute*5).Err()
	if err != nil {
		log.Println(err.Error())
	}
}

// 获取验证码
func (r RedisStore1) Get(id string, clear bool) string {
	key := constant.LOGIN_CODE + id
	val, err := redis.RedisDb.Get(ctx, key).Result()
	if err != nil {
		log.Println(err.Error())
	}
	return val
}

// 检验验证码
func (r RedisStore1) Verify(id, answer string, clear bool) bool {
	// clear为true立即从redis中删除验证码
	v := RedisStore1{}.Get(id, clear)
	return v == answer
}
