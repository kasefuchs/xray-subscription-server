package subscription

import (
	"context"

	"codeberg.org/kasefuchs/go-kit/log"
	"codeberg.org/kasefuchs/xray-subscription-server/internal/pkg/link"
	"codeberg.org/kasefuchs/xray-subscription-server/internal/pkg/userinfo"
)

type Service struct {
	links    *link.Service
	userinfo *userinfo.Service
}

func NewService(links *link.Service, userinfo *userinfo.Service) *Service {
	return &Service{
		links,
		userinfo,
	}
}

func (s *Service) Subscription(ctx context.Context, email string) ([]byte, error) {
	uris, err := s.links.Links(ctx, email)
	if err != nil {
		return nil, err
	}

	info, err := s.userinfo.Info(ctx, email)
	if err != nil {
		log.Warn().Err(err).Str("email", email).Msg("failed to get user info")
	}

	return render(uris, info), nil
}
