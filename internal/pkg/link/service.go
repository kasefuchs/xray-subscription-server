package link

import (
	"context"
	"errors"
	"fmt"
	"net/url"

	"codeberg.org/kasefuchs/go-kit/log"
	"github.com/xtls/xray-core/app/proxyman/command"
	"github.com/xtls/xray-core/core"
)

type Service struct {
	client   command.HandlerServiceClient
	metadata map[string][]Metadata
}

func NewService(client command.HandlerServiceClient, metadata map[string][]Metadata) *Service {
	return &Service{
		client,
		metadata,
	}
}

func (s *Service) Links(ctx context.Context, email string) ([]*url.URL, error) {
	response, err := s.client.ListInbounds(ctx, &command.ListInboundsRequest{})
	if err != nil {
		return nil, fmt.Errorf("list inbounds: %w", err)
	}

	return s.build(response.Inbounds, email)
}

func (s *Service) build(inbounds []*core.InboundHandlerConfig, email string) ([]*url.URL, error) {
	var uris []*url.URL

	for _, inbound := range inbounds {
		tag := inbound.GetTag()
		meta, ok := s.metadata[tag]
		if !ok {
			continue
		}

		built, err := Build(inbound, meta, email)
		if err != nil {
			if !errors.Is(err, ErrUserNotFound) {
				log.Warn().Err(err).Str("tag", tag).Msg("failed to build inbound links, skipping")
			}

			continue
		}

		uris = append(uris, built...)
	}

	return uris, nil
}
