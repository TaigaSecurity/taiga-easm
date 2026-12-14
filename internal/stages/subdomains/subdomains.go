package subdomains

import (
	"context"
	"fmt"
	"io"
	"log"
	"strings"

	"github.com/TaigaSecurity/taiga-easm/internal/config"
	"github.com/TaigaSecurity/taiga-easm/internal/pipeline"
	"github.com/projectdiscovery/subfinder/v2/pkg/runner"
)

type Stage struct {
	runner  *runner.Runner
	exclude map[string]bool
}

func New(cfg config.SubdomainsConfig, targets []config.Targets) (*Stage, error) {
	exclude := make(map[string]bool)
	for _, t := range targets {
		for _, e := range t.Exclude {
			exclude[strings.ToLower(e)] = true
		}
	}

	r, err := runner.NewRunner(&runner.Options{
		Threads:            cfg.Threads,
		Timeout:            int(cfg.SourceTimeout.Seconds()),
		MaxEnumerationTime: int(cfg.Timeout.Minutes()),
		Silent:             true,
	})
	if err != nil {
		return nil, fmt.Errorf("create subfinder runner: %w", err)
	}

	return &Stage{runner: r, exclude: exclude}, nil
}

func (s *Stage) Name() string { return "subdomains" }
func (s *Stage) Run(ctx context.Context, assets []pipeline.Asset) ([]pipeline.Asset, error) {
	var out []pipeline.Asset

	for _, asset := range assets {
		if asset.Kind != pipeline.KindDomain {
			continue
		}

		found, err := s.runner.EnumerateSingleDomainWithCtx(ctx, asset.Value, []io.Writer{io.Discard})
		if err != nil {
			log.Printf("subdomains: %s: %v", asset.Value, err)
			continue
		}

		for sub := range found {
			sub = strings.ToLower(sub)
			if sub == asset.Value || s.exclude[sub] {
				continue
			}

			out = append(out, pipeline.NewAsset(pipeline.KindSubdomain, sub, asset.Key))
		}
	}

	return out, nil
}
