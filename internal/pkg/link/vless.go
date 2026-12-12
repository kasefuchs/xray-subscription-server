package link

import (
	"net/url"

	"github.com/xtls/xray-core/proxy/vless"
	vlessinbound "github.com/xtls/xray-core/proxy/vless/inbound"
)

func vlessURI(settings *vlessinbound.Config, account *vless.Account) *url.URL {
	uri := &url.URL{
		Scheme: "vless",
		User:   url.User(account.Id),
	}

	q := uri.Query()

	setParam(&q, "flow", account.Flow)
	setParam(&q, "encryption", settings.Decryption)

	uri.RawQuery = q.Encode()
	return uri
}
