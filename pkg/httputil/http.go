package httputil

import (
	"net/http"
	"net/http/cookiejar"
	"sync"
	"time"
)

var (
	onceTransport     sync.Once
	onceClient        sync.Once // 使用独立的 Once
	sharedTransport   *http.Transport
	defaultHTTPClient *http.Client
)

const TimeOut = time.Second * 120

func getHTTPTransport() *http.Transport {
	onceTransport.Do(func() {
		sharedTransport = http.DefaultTransport.(*http.Transport).Clone()
		sharedTransport.MaxIdleConns = 100
		sharedTransport.MaxConnsPerHost = 100
		sharedTransport.MaxIdleConnsPerHost = 100
	})
	return sharedTransport
}

func DefaultHTTPClient() *http.Client {
	onceClient.Do(func() {
		defaultHTTPClient = HTTPClient(TimeOut)
	})
	return defaultHTTPClient
}

func HTTPClient(timeout time.Duration) *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{
		Transport: getHTTPTransport(), // 复用连接池，提高性能
		Timeout:   timeout,
		Jar:       jar,
	}
}
