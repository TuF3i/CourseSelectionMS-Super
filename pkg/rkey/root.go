package rkey

import (
	"strings"
	"sync"
)

type RedisKeyGen struct {
	BuilderPool sync.Pool
}

func GetBuilderPool() *RedisKeyGen {
	return &RedisKeyGen{BuilderPool: sync.Pool{New: func() interface{} { return &strings.Builder{} }}}
}
