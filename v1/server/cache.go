package server

import "sync"

type pqHandler uint8

const (
	pqV0Data pqHandler = iota
	pqV1DataGet
	pqV1DataPost
)

// pqKey identifies a prepared eval query in the server's cache.
type pqKey struct {
	handler pqHandler
	strict  bool
	path    string
}

// schemaKey identifies an extracted schema in the compile handler's cache.
type schemaKey struct {
	path string
	doc  string
}

type cache[K comparable] struct {
	data    map[K]any
	keylist []K
	idx     int
	maxSize int
	mtx     sync.RWMutex
}

func newCache[K comparable](maxSize int) *cache[K] {
	return &cache[K]{
		data:    map[K]any{},
		keylist: []K{},
		maxSize: maxSize,
	}
}

func (c *cache[K]) Get(k K) (any, bool) {
	c.mtx.RLock()
	v, ok := c.data[k]
	c.mtx.RUnlock()
	return v, ok
}

func (c *cache[K]) Insert(k K, v any) {

	// Short path if its already in the cache
	_, ok := c.Get(k)
	if ok {
		return
	}

	// Slow path, grab the write lock and insert
	c.mtx.Lock()
	_, ok = c.data[k]
	if !ok {
		c.data[k] = v
		if len(c.keylist) < c.maxSize {
			// Haven't reached max size yet, keep adding keys.
			c.keylist = append(c.keylist, k)
		} else {
			// Start recycling spots in the key list and
			// dropping cache entries for them.
			delete(c.data, c.keylist[c.idx])
			c.keylist[c.idx] = k
			c.idx = (c.idx + 1) % c.maxSize
		}
	}
	c.mtx.Unlock()
}
