package httpclient

import (
	"fmt"

	"github.com/corpix/uarand"
	hqratelimiter "github.com/hueristiq/hqgoutils/ratelimiter"
	"github.com/valyala/fasthttp"
	"github.com/valyala/fasthttp/fasthttpproxy"
)

// rateLimiter matches the interface hqratelimiter.New's return value
// satisfies (see its Wait-based usage in sources/wayback), without pinning
// down its concrete type here.
type rateLimiter interface {
	Wait()
}

var (
	client  = &fasthttp.Client{}
	limiter rateLimiter
)

// SetProxy routes all subsequent requests through the given proxy URL
// (e.g. "http://127.0.0.1:8080"). It must be called before any source
// starts making requests; it is not safe to call concurrently with them.
func SetProxy(proxyURL string) {
	if proxyURL == "" {
		return
	}

	client = &fasthttp.Client{
		Dial: fasthttpproxy.FasthttpHTTPDialer(proxyURL),
	}
}

// SetRateLimit caps outgoing requests to requestsPerMinute across every
// source. It must be called before any source starts making requests; it
// is not safe to call concurrently with them.
func SetRateLimit(requestsPerMinute int) {
	if requestsPerMinute <= 0 {
		limiter = nil

		return
	}

	limiter = hqratelimiter.New(&hqratelimiter.Options{
		RequestsPerMinute: requestsPerMinute,
	})
}

func httpRequestWrapper(req *fasthttp.Request) (res *fasthttp.Response, err error) {
	if limiter != nil {
		limiter.Wait()
	}

	res = fasthttp.AcquireResponse()

	if err = client.Do(req, res); err != nil {
		return
	}

	if res.StatusCode() != fasthttp.StatusOK {
		err = fmt.Errorf("unexpected status code")
	}

	return
}

func Request(method, URL, cookies string, headers map[string]string, body []byte) (*fasthttp.Response, error) {
	req := fasthttp.AcquireRequest()
	defer fasthttp.ReleaseRequest(req)

	req.SetRequestURI(URL)
	req.SetBody(body)
	req.Header.SetMethod(method)

	req.Header.Set("User-Agent", uarand.GetRandom())
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "en")
	req.Header.Set("Connection", "close")

	if cookies != "" {
		req.Header.Set("Cookie", cookies)
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	return httpRequestWrapper(req)
}

func SimpleGet(URL string) (*fasthttp.Response, error) {
	return Request(fasthttp.MethodGet, URL, "", map[string]string{}, nil)
}

func Get(URL, cookies string, headers map[string]string) (*fasthttp.Response, error) {
	return Request(fasthttp.MethodGet, URL, cookies, headers, nil)
}

func SimplePost(URL, contentType string, body []byte) (*fasthttp.Response, error) {
	return Request(fasthttp.MethodPost, URL, "", map[string]string{"Content-Type": contentType}, body)
}

func Post(URL, cookies string, headers map[string]string, body []byte) (*fasthttp.Response, error) {
	return Request(fasthttp.MethodPost, URL, cookies, headers, body)
}
