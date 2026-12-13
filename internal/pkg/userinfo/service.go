package userinfo

import (
	"context"
	"fmt"
	"strings"

	"codeberg.org/kasefuchs/go-kit/log"
	statscommand "github.com/xtls/xray-core/app/stats/command"
)

type Service struct {
	stats statscommand.StatsServiceClient
}

func NewService(stats statscommand.StatsServiceClient) *Service {
	return &Service{stats}
}

func (s *Service) Info(ctx context.Context, email string) Info {
	response, err := s.stats.QueryStats(ctx, &statscommand.QueryStatsRequest{
		Pattern: fmt.Sprintf("user>>>%s>>>traffic>>>", email),
	})
	if err != nil {
		log.Warn().Err(err).Str("email", email).Msg("failed to query user traffic")
		return Info{}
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

	return info
}
