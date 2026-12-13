package link

import (
	"net/url"

	"github.com/google/uuid"
	"github.com/xtls/xray-core/proxy/vless"
	vlessinbound "github.com/xtls/xray-core/proxy/vless/inbound"
)

func vlessURI(settings *vlessinbound.Config, account *vless.Account, meta VLESSMetadata) *url.URL {
	uri := &url.URL{
		Scheme: "vless",
		User:   vlessUser(account, meta.Route),
	}

	q := uri.Query()

	setParam(&q, "flow", account.Flow)
	setParam(&q, "encryption", settings.Decryption)

	uri.RawQuery = q.Encode()
	return uri
}

func vlessUser(account *vless.Account, route uint16) *url.Userinfo {
	id, err := uuid.Parse(account.Id)
	if err != nil {
		return url.User(account.Id)
	}

	id[6] = byte(route >> 8)
	id[7] = byte(route)

	return url.User(id.String())
}
