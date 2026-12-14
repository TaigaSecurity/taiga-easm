package main

import (
	"context"
	"flag"
	"fmt"
	"log"

	"github.com/TaigaSecurity/taiga-easm/internal/config"
	"github.com/TaigaSecurity/taiga-easm/internal/pipeline"
	"github.com/TaigaSecurity/taiga-easm/internal/stages/resolve"
	"github.com/TaigaSecurity/taiga-easm/internal/stages/subdomains"
)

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

	sub, err := subdomains.New(cfg.Stages.Subdomains, cfg.Targets)
	if err != nil {
		log.Fatal(err)
	}

	res, err := resolve.New(cfg.Stages.Resolve)
	if err != nil {
		log.Fatal(err)
	}

	stages := []pipeline.Stage{sub, res}

	assets, err := pipeline.Run(context.Background(), stages, seeds)
	if err != nil {
		log.Fatal(err)
	}
	for _, a := range assets {
		fmt.Printf("%-10s %-35s %s\n", a.Kind, a.Key, a.Parent)
		if a.Kind == pipeline.KindIP {
			fmt.Printf("           hosts: %v\n", a.Data["hosts"])
		}
	}

}
