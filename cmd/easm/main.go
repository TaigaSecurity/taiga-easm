package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/TaigaSecurity/taiga-easm/internal/config"
	"github.com/TaigaSecurity/taiga-easm/internal/pipeline"
)

type fakeStage struct{}

func (fakeStage) Name() string { return "fake" }
func (fakeStage) Run(ctx context.Context, assets []pipeline.Asset) ([]pipeline.Asset, error) {
	var out []pipeline.Asset
	for _, a := range assets {
		if a.Kind == pipeline.KindDomain {
			out = append(out, pipeline.NewAsset(pipeline.KindSubdomain, "www"+a.Value, a.Key))
		}
	}
	return out, nil
}

func main() {
	cfgPath := flag.String("config", "config.yaml", "path to config file")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("%+v\n", cfg)

	var seeds []pipeline.Asset
	for _, t := range cfg.Targets {
		seeds = append(seeds, pipeline.NewAsset(pipeline.KindDomain, t.Domain, ""))
	}
	stages := []pipeline.Stage{
		fakeStage{},
	}

	assets, err := pipeline.Run(context.Background(), stages, seeds)
	if err != nil {
		log.Fatal(err)
	}
	for _, a := range assets {
		fmt.Printf("%-10s %-35s %s\n", a.Kind, a.Key, a.Parent)
	}

}
