package link

import (
	"fmt"
	"maps"
	"net/url"

	"github.com/xtls/xray-core/app/proxyman"
	"github.com/xtls/xray-core/core"
	"github.com/xtls/xray-core/proxy/vless"
)

func Build(inbound *core.InboundHandlerConfig, metadata []Metadata, email string) ([]*url.URL, error) {
	user, err := findUser(inbound, email)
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
		uri, err := linkURI(account, receiver, meta)
		if err != nil {
			return nil, err
		}

		uris = append(uris, uri)
	}

	return uris, nil
}

func applyMetadata(uri *url.URL, receiver *proxyman.ReceiverConfig, m Metadata, seed []byte) error {
	q := uri.Query()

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

func linkURI(account any, receiver *proxyman.ReceiverConfig, m Metadata) (*url.URL, error) {
	var (
		uri  *url.URL
		seed []byte
	)

	switch acc := account.(type) {
	case *vless.Account:
		uri = vlessURI(acc, receiver)
		seed = []byte(acc.Id)

	default:
		return nil, fmt.Errorf("%w: %T", ErrUnsupportedProtocol, acc)
	}

	applyMetadata(uri, receiver, m, seed)
	return uri, nil
}
