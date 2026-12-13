package subscription

import (
	"context"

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

	return render(uris, s.userinfo.Info(ctx, email)), nil
}
