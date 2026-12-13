package subscription

import (
	"encoding/base64"
	"net/url"
	"strings"

	"codeberg.org/kasefuchs/xray-subscription-server/internal/pkg/userinfo"
)

func render(uris []*url.URL, info *userinfo.Info) []byte {
	var sb strings.Builder

	if info != nil {
		sb.WriteString(info.Line())
		sb.WriteByte('\n')
	}

	for _, u := range uris {
		sb.WriteString(u.String())
		sb.WriteByte('\n')
	}

	return []byte(base64.StdEncoding.EncodeToString([]byte(sb.String())))
}
