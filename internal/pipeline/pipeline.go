package pipeline

import (
	"context"
	"fmt"
	"log"
	"time"
)

func Run(ctx context.Context, stages []Stage, seeds []Asset) ([]Asset, error) {
	all := seeds

	for _, s := range stages {
		start := time.Now()

		found, err := s.Run(ctx, all)
		if err != nil {
			return nil, fmt.Errorf("stage %s: %w", s.Name(), err)
		}

		all = append(all, found...)
		log.Printf("%s: found %d in %s", s.Name(), len(found), time.Since(start))
	}

	return all, nil
}
