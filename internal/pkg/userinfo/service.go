package userinfo

import (
	"context"
	"fmt"
	"strings"

	statscommand "github.com/xtls/xray-core/app/stats/command"
)

type Service struct {
	stats statscommand.StatsServiceClient
}

func NewService(stats statscommand.StatsServiceClient) *Service {
	return &Service{stats}
}

func (s *Service) Info(ctx context.Context, email string) (*Info, error) {
	response, err := s.stats.QueryStats(ctx, &statscommand.QueryStatsRequest{
		Pattern: fmt.Sprintf("user>>>%s>>>traffic>>>", email),
	})
	if err != nil {
		return nil, fmt.Errorf("%w: %w", ErrQueryStats, err)
	}

	var info Info
	for _, stat := range response.GetStat() {
		switch {
		case strings.HasSuffix(stat.GetName(), "uplink"):
			info.Upload = uint64(stat.GetValue())
		case strings.HasSuffix(stat.GetName(), "downlink"):
			info.Download = uint64(stat.GetValue())
		}
	}

	return &info, nil
}
