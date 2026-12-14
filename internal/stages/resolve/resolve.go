package resolve

import (
	"context"
	"fmt"
	"sync"

	"github.com/TaigaSecurity/taiga-easm/internal/config"
	"github.com/TaigaSecurity/taiga-easm/internal/pipeline"
	"github.com/projectdiscovery/dnsx/libs/dnsx"
)

type Stage struct {
	client  *dnsx.DNSX
	threads int
}

func New(cfg config.ResolveConfig) (*Stage, error) {
	var resolvers []string
	for _, r := range cfg.Resolvers {
		resolvers = append(resolvers, fmt.Sprintf("udp:%s:53", r))
	}

	opts := dnsx.DefaultOptions
	opts.BaseResolvers = resolvers
	opts.MaxRetries = cfg.Retries

	client, err := dnsx.New(opts)
	if err != nil {
		return nil, fmt.Errorf("create dnsx client: %w", err)
	}

	return &Stage{client: client, threads: cfg.Threads}, nil
}

func (s *Stage) Name() string { return "resolve" }

func (s *Stage) Run(ctx context.Context, assets []pipeline.Asset) ([]pipeline.Asset, error) {
	var hosts []pipeline.Asset
	for _, asset := range assets {
		if asset.Kind == pipeline.KindDomain || asset.Kind == pipeline.KindSubdomain {
			hosts = append(hosts, asset)
		}
	}

	ipHosts := make(map[string][]string)
	ipParent := make(map[string]string)

	jobs := make(chan pipeline.Asset)
	var mu sync.Mutex
	var wg sync.WaitGroup

	for i := 0; i < s.threads; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for h := range jobs {
				ips, err := s.client.Lookup(h.Value)
				if err != nil {
					continue
				}

				mu.Lock()
				for _, ip := range ips {
					ipHosts[ip] = append(ipHosts[ip], h.Value)
					if ipParent[ip] == "" {
						ipParent[ip] = h.Key
					}
				}
				mu.Unlock()
			}
		}()
	}

	for _, hostname := range hosts {
		if ctx.Err() != nil {
			break
		}
		jobs <- hostname
	}
	close(jobs)
	wg.Wait()

	var out []pipeline.Asset
	for ip, hs := range ipHosts {
		asset := pipeline.NewAsset(pipeline.KindIP, ip, ipParent[ip])
		asset.Data["hosts"] = hs
		out = append(out, asset)
	}
	return out, nil
}
