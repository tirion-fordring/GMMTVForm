package common

import (
	nethttp "net/http"
	"net/url"

	chttp "github.com/wangluozhe/chttp"
	chttpcookiejar "github.com/wangluozhe/chttp/cookiejar"
)

// SetCookies writes standard library cookies into a requests CookieJar.
func SetCookies(jar *chttpcookiejar.Jar, u *url.URL, cookies []*nethttp.Cookie) {
	jar.SetCookies(u, ToCHTTPCookies(cookies))
}

func ToStdCookies(cookies []*chttp.Cookie) []*nethttp.Cookie {
	if cookies == nil {
		return nil
	}
	out := make([]*nethttp.Cookie, len(cookies))
	for i, c := range cookies {
		if c == nil {
			continue
		}
		out[i] = &nethttp.Cookie{
			Name:        c.Name,
			Value:       c.Value,
			Quoted:      c.Quoted,
			Path:        c.Path,
			Domain:      c.Domain,
			Expires:     c.Expires,
			RawExpires:  c.RawExpires,
			MaxAge:      c.MaxAge,
			Secure:      c.Secure,
			HttpOnly:    c.HttpOnly,
			SameSite:    nethttp.SameSite(c.SameSite),
			Partitioned: c.Partitioned,
			Raw:         c.Raw,
			Unparsed:    c.Unparsed,
		}
	}
	return out
}

func ToCHTTPCookies(cookies []*nethttp.Cookie) []*chttp.Cookie {
	if cookies == nil {
		return nil
	}
	out := make([]*chttp.Cookie, len(cookies))
	for i, c := range cookies {
		if c == nil {
			continue
		}
		out[i] = &chttp.Cookie{
			Name:        c.Name,
			Value:       c.Value,
			Quoted:      c.Quoted,
			Path:        c.Path,
			Domain:      c.Domain,
			Expires:     c.Expires,
			RawExpires:  c.RawExpires,
			MaxAge:      c.MaxAge,
			Secure:      c.Secure,
			HttpOnly:    c.HttpOnly,
			SameSite:    chttp.SameSite(c.SameSite),
			Partitioned: c.Partitioned,
			Raw:         c.Raw,
			Unparsed:    c.Unparsed,
		}
	}
	return out
}
