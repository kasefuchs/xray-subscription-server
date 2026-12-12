package link

import (
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"hash/fnv"
	"net/url"
	"strings"

	"github.com/xtls/xray-core/app/proxyman"
	"github.com/xtls/xray-core/common/protocol"
	"github.com/xtls/xray-core/core"
	vless "github.com/xtls/xray-core/proxy/vless/inbound"
	"github.com/xtls/xray-core/transport/internet"
	"github.com/xtls/xray-core/transport/internet/grpc"
	"github.com/xtls/xray-core/transport/internet/httpupgrade"
	"github.com/xtls/xray-core/transport/internet/reality"
	"github.com/xtls/xray-core/transport/internet/splithttp"
	"github.com/xtls/xray-core/transport/internet/tls"
	"github.com/xtls/xray-core/transport/internet/websocket"
	"golang.org/x/crypto/curve25519"
	"google.golang.org/protobuf/proto"
)

var linkTypes = map[string]string{
	"splithttp": "xhttp",
}

func findUser(settings proto.Message, email string) (*protocol.User, error) {
	switch cfg := settings.(type) {
	case *vless.Config:
		for _, user := range cfg.Clients {
			if user.Email == email {
				return user, nil
			}
		}

		return nil, ErrUserNotFound
	default:
		return nil, fmt.Errorf("%w: %T", ErrUnsupportedProtocol, settings)
	}
}

func proxySettings(inbound *core.InboundHandlerConfig) (proto.Message, error) {
	settings, err := inbound.ProxySettings.GetInstance()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidProxySettings, err)
	}

	return settings, nil
}

func receiverSettings(inbound *core.InboundHandlerConfig) (*proxyman.ReceiverConfig, error) {
	msg, err := inbound.ReceiverSettings.GetInstance()
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrInvalidReceiverSettings, err)
	}

	receiver, ok := msg.(*proxyman.ReceiverConfig)
	if !ok {
		return nil, fmt.Errorf("%w: %T", ErrInvalidSettingsType, msg)
	}

	return receiver, nil
}

func setParam(q *url.Values, key, value string) {
	if value != "" {
		q.Set(key, value)
	}
}

func setType(q *url.Values, stream *internet.StreamConfig) {
	t := stream.GetProtocolName()
	if mapped, ok := linkTypes[t]; ok {
		t = mapped
	}

	setParam(q, "type", t)
}

func setHostPath(q *url.Values, host, path string) {
	setParam(q, "host", host)
	setParam(q, "path", path)
}

func shortID(p []byte, ids [][]byte) string {
	h := fnv.New32a()
	h.Write(p)
	return hex.EncodeToString(ids[h.Sum32()%uint32(len(ids))])
}

func applySecurity(q *url.Values, stream *internet.StreamConfig, seed []byte) error {
	secs := stream.GetSecuritySettings()
	if len(secs) == 0 {
		return nil
	}

	msg, err := secs[0].GetInstance()
	if err != nil {
		return err
	}

	switch s := msg.(type) {
	case *tls.Config:
		q.Set("security", "tls")
		setParam(q, "sni", s.ServerName)

		if len(s.NextProtocol) > 0 {
			q.Set("alpn", strings.Join(s.NextProtocol, ","))
		}

	case *reality.Config:
		q.Set("security", "reality")
		q.Set("sni", s.ServerNames[0])

		pbk, err := curve25519.X25519(s.PrivateKey, curve25519.Basepoint)
		if err != nil {
			return err
		}

		q.Set("pbk", base64.RawURLEncoding.EncodeToString(pbk))
		q.Set("sid", shortID(seed, s.ShortIds))
	}

	return nil
}

func applyTransport(q *url.Values, stream *internet.StreamConfig) error {
	trans := stream.GetTransportSettings()
	if len(trans) == 0 {
		return nil
	}

	msg, err := trans[0].GetSettings().GetInstance()
	if err != nil {
		return err
	}

	switch s := msg.(type) {
	case *websocket.Config:
		setHostPath(q, s.Host, s.Path)
	case *httpupgrade.Config:
		setHostPath(q, s.Host, s.Path)
	case *splithttp.Config:
		setHostPath(q, s.Host, s.Path)
		setParam(q, "mode", s.Mode)
	case *grpc.Config:
		setParam(q, "authority", s.Authority)
		setParam(q, "serviceName", s.ServiceName)
	}

	return nil
}
