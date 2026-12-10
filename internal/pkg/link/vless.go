package link

import (
	"net/url"

	"github.com/xtls/xray-core/app/proxyman"
	"github.com/xtls/xray-core/proxy/vless"
)

func vlessURI(account *vless.Account, receiver *proxyman.ReceiverConfig) *url.URL {
	uri := &url.URL{
		Scheme: "vless",
		User:   url.User(account.Id),
	}

	q := uri.Query()

	setType(&q, receiver.StreamSettings)
	setParam(&q, "flow", account.Flow)

	uri.RawQuery = q.Encode()
	return uri
}
