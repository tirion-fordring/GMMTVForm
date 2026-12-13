package common

import "time"

const (
	AuthRequestTimeout = 15 * time.Second
	CapSolverAPIKey    = "CAP-19A262AE81E16F4BD9F5909961BD6C20"
	CapSolverHost      = "https://api.capsolver.com"
	CfTargetURL        = "https://register.gmm-tv.com/event"
	CfProxy            = "8hgz23541-region-TH-sid-8MtGDvkm-t-1:atava8ct@hk.novproxy.io:1000"
	//ProxyHttp          = "http://8hgz23541-region-TH-sid-gnz8pWWN-t-1:atava8ct@hk.novproxy.io:1000"
	SiteKey       = "0x4AAAAAAFSGOd9TrJvhIiyb"
	FormPageURL   = "https://register.gmm-tv.com/event/jasper-temptation-concert/form?consent=1&round=9"
	SendFormURL   = "https://register.gmm-tv.com/api/events/form-submit"
	TLSConfigPath = "config/tls_config.json"
	IsProxy       = true
)

var ProxyHttps = []string{
	"http://pszjtdob2939-region-TH-sid-MGgp2c3E-t-1:4xjayj7c@hk-premium.1024proxy.io:3000",
	"http://pszjtdob2939-region-TH-sid-UbvafQy5-t-1:4xjayj7c@hk-premium.1024proxy.io:3000",
}

// 浏览器指纹
const (
	//UserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/158.0.0.0 Safari/537.36"
	UserAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/156.0.0.0 Safari/537.36"
	//SECCHUA   = `"Chromium";v="158", "Not.A/Brand";v="24", "Google Chrome";v="158"`
	SECCHUA = `"Not:A-Brand";v="8", "Chromium";v="156"`
)
