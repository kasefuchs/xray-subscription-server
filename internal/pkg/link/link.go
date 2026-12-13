package link

import (
	"fmt"
	"maps"
	"net/url"

	"github.com/xtls/xray-core/app/proxyman"
	"github.com/xtls/xray-core/core"
	"github.com/xtls/xray-core/proxy/vless"
	vlessinbound "github.com/xtls/xray-core/proxy/vless/inbound"
	"google.golang.org/protobuf/proto"
)

func Build(inbound *core.InboundHandlerConfig, metadata []Metadata, email string) ([]*url.URL, error) {
	settings, err := proxySettings(inbound)
	if err != nil {
		return nil, err
	}

	user, err := findUser(settings, email)
	if err != nil {
		return nil, err
	}

	receiver, err := receiverSettings(inbound)
	if err != nil {
		return nil, err
	}

	account, err := user.Account.GetInstance()
	if err != nil {
		return nil, err
	}

	uris := make([]*url.URL, 0, len(metadata))
	for _, meta := range metadata {
		uri, err := linkURI(settings, account, receiver, meta)
		if err != nil {
			return nil, err
		}

		uris = append(uris, uri)
	}

	return uris, nil
}

func applyMetadata(uri *url.URL, receiver *proxyman.ReceiverConfig, m Metadata, seed []byte) error {
	q := uri.Query()

	setType(&q, receiver.StreamSettings)

	if err := applySecurity(&q, receiver.StreamSettings, seed); err != nil {
		return fmt.Errorf("%w: %w", ErrSecuritySettings, err)
	}

	if err := applyTransport(&q, receiver.StreamSettings); err != nil {
		return fmt.Errorf("%w: %w", ErrTransportSettings, err)
	}

	maps.Copy(q, m.Query)

	uri.Host = m.Host(receiver)
	uri.Fragment = m.Remark
	uri.RawQuery = q.Encode()
	return nil
}

func linkURI(settings proto.Message, account proto.Message, receiver *proxyman.ReceiverConfig, m Metadata) (*url.URL, error) {
	var (
		uri  *url.URL
		seed []byte
	)

	switch cfg := settings.(type) {
	case *vlessinbound.Config:
		acc, ok := account.(*vless.Account)
		if !ok {
			return nil, fmt.Errorf("%w: %T", ErrUnsupportedProtocol, account)
		}

		uri = vlessURI(cfg, acc, m.VLESS)
		seed = []byte(acc.Id)

	default:
		return nil, fmt.Errorf("%w: %T", ErrUnsupportedProtocol, cfg)
	}

	if err := applyMetadata(uri, receiver, m, seed); err != nil {
		return nil, err
	}

	return uri, nil
}
