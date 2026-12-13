package common

import (
	nethttp "net/http"
	"net/url"

	fhttp "github.com/Noooste/fhttp"
)

// FHTTPCookieJar adapts a standard library net/http CookieJar for azuretls,
// whose CookieJar interface uses github.com/Noooste/fhttp cookie types.
type FHTTPCookieJar struct {
	Jar nethttp.CookieJar
}

func NewFHTTPCookieJar(jar nethttp.CookieJar) *FHTTPCookieJar {
	return &FHTTPCookieJar{Jar: jar}
}

func (j *FHTTPCookieJar) SetCookies(u *url.URL, cookies []*fhttp.Cookie) {
	j.Jar.SetCookies(u, ToStdCookies(cookies))
}

func (j *FHTTPCookieJar) Cookies(u *url.URL) []*fhttp.Cookie {
	return ToFHTTPCookies(j.Jar.Cookies(u))
}

// Sync persists the underlying jar when it supports persistence.
func (j *FHTTPCookieJar) Sync() error {
	if syncer, ok := j.Jar.(interface{ Sync() error }); ok {
		return syncer.Sync()
	}
	return nil
}

// SetCookies writes standard library cookies into an azuretls CookieJar.
func SetCookies(jar fhttp.CookieJar, u *url.URL, cookies []*nethttp.Cookie) {
	jar.SetCookies(u, ToFHTTPCookies(cookies))
}

func ToStdCookies(cookies []*fhttp.Cookie) []*nethttp.Cookie {
	if cookies == nil {
		return nil
	}
	out := make([]*nethttp.Cookie, len(cookies))
	for i, c := range cookies {
		if c == nil {
			continue
		}
		out[i] = &nethttp.Cookie{
			Name:       c.Name,
			Value:      c.Value,
			Path:       c.Path,
			Domain:     c.Domain,
			Expires:    c.Expires,
			RawExpires: c.RawExpires,
			MaxAge:     c.MaxAge,
			Secure:     c.Secure,
			HttpOnly:   c.HttpOnly,
			SameSite:   nethttp.SameSite(c.SameSite),
			Raw:        c.Raw,
			Unparsed:   c.Unparsed,
		}
	}
	return out
}

func ToFHTTPCookies(cookies []*nethttp.Cookie) []*fhttp.Cookie {
	if cookies == nil {
		return nil
	}
	out := make([]*fhttp.Cookie, len(cookies))
	for i, c := range cookies {
		if c == nil {
			continue
		}
		out[i] = &fhttp.Cookie{
			Name:       c.Name,
			Value:      c.Value,
			Path:       c.Path,
			Domain:     c.Domain,
			Expires:    c.Expires,
			RawExpires: c.RawExpires,
			MaxAge:     c.MaxAge,
			Secure:     c.Secure,
			HttpOnly:   c.HttpOnly,
			SameSite:   fhttp.SameSite(c.SameSite),
			Raw:        c.Raw,
			Unparsed:   c.Unparsed,
		}
	}
	return out
}
