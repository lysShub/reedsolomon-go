package reedsolomon

import (
	"sync"
	"sync/atomic"

	"github.com/lysShub/reedsolomon-go/encodec"
)

var Cache = newCache((1024 * 1024) * 8)

type cache struct {
	limit int           // cache size limit
	count atomic.Uint64 // max count
	mu    sync.RWMutex
	bytes int
	m     map[Para]*cacheval
}

func newCache(cacheSize int) *cache {
	if cacheSize < 1024 {
		panic(cacheSize)
	}
	return &cache{
		limit: cacheSize,
		m:     map[Para]*cacheval{},
	}
}

func (c *cache) Bytes() int {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.bytes
}

func (c *cache) Release() {
	c.mu.Lock()
	defer c.mu.Unlock()
	for _, e := range c.m {
		e.release()
	}
	clear(c.m)
	c.bytes = 0
	c.count.Store(0)
}

func (c *cache) matrix(para Para) []byte {
	c.mu.RLock()
	val := c.m[para]
	c.mu.RUnlock()
	if val != nil {
		cnt := val.count.Add(1)
		c.count.Store(max(cnt, c.count.Load()))
		return val.m
	}

	c.mu.Lock()
	{
		if v, ok := c.m[para]; ok {
			val = v
		} else {
			val = newCacheval(para)
			c.bytes += len(val.m)
			if c.bytes > c.limit+c.limit/8 {
				c.rotate()
			}

			c.m[para] = val
		}
	}
	c.mu.Unlock()
	return val.m
}
func (c *cache) rotate() {
	limit := max(c.count.Load()/8, 1)
	for k, v := range c.m {
		if v.count.Load() < limit {
			c.bytes -= len(v.m)
			v.release()
			delete(c.m, k)
		} else {
			v.count.Store(0)
		}
	}
	c.count.Store(0)
}

type cacheval struct {
	m     []byte
	count atomic.Uint64
}

func newCacheval(para Para) *cacheval {
	buf := encodec.Pooler.Get(int(para.Groupsize) * int(para.Datasize))
	n := encodec.Matrix(buf, para.Groupsize, para.Datasize)
	return &cacheval{m: buf[:n]}
}
func (c *cacheval) release() { encodec.Pooler.Put(c.m) }
