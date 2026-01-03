package pool

import (
	"bytes"
	"net/url"
	"strings"
	"sync"
)

var bufferPool = NewSyncPool(func() *bytes.Buffer {
	return new(bytes.Buffer)
})

func NewBuffer() *bytes.Buffer {
	return bufferPool.Get()
}

func ReleaseBuffer(pool *bytes.Buffer) {
	bufferPool.Release(pool)
}

var stringsBuilderPool = NewSyncPool(func() *strings.Builder {
	return new(strings.Builder)
})

func NewStringsBuilder() *strings.Builder {
	return stringsBuilderPool.Get()
}

func ReleaseStringsBuilder(builder *strings.Builder) {
	stringsBuilderPool.Release(builder)
}

var urlValuesPool = sync.Pool{
	New: func() any {
		return make(url.Values)
	},
}

func NewURLValues() url.Values {
	vals := urlValuesPool.Get().(url.Values)
	return vals
}

func ReleaseURLValues(vals url.Values) {
	if len(vals) > 100 {
		vals = make(url.Values)
	} else {
		clear(vals)
	}
	urlValuesPool.Put(vals)
}

type Poolable interface {
	Reset()
}

type SyncPool[T Poolable] struct {
	pool *sync.Pool
}

func NewSyncPool[T Poolable](fn func() T) *SyncPool[T] {
	ret := new(SyncPool[T])
	ret.pool = &sync.Pool{
		New: func() any {
			return fn()
		},
	}
	return ret
}

func (p *SyncPool[T]) Get() T {
	return p.pool.Get().(T)
}

func (p *SyncPool[T]) Release(v T) {
	v.Reset()
	p.pool.Put(v)
}
