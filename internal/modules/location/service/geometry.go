package location

import (
	"context"
	"sync"

	domain "github.com/SoySergo/backend/internal/modules/location/domain"
	"github.com/paulmach/orb/geojson"
	"golang.org/x/sync/errgroup"
)

func (s *LocationServ) BatchReverseWithIDs(
	ctx context.Context,
	objectPoints map[uint64]geojson.Point) (
	map[uint64]domain.ReversLocationRaw, error) {
	return s.Repository.BatchReverseWithIDs(ctx, objectPoints)
}

func (s *LocationServ) ReverseWithIDs(ctx context.Context, objectPoints map[uint64]geojson.Point) (
	map[uint64]domain.ReversLocationIDsRaw, error) {

	result := make(map[uint64]domain.ReversLocationIDsRaw)
	var mu sync.Mutex

	g, ctx := errgroup.WithContext(ctx)

	for objID, point := range objectPoints {
		objID := objID
		point := point

		g.Go(func() error {
			oID, res, err := s.Repository.Reverse(ctx, point, objID)
			if err != nil {
				return err
			}

			mu.Lock()
			result[oID] = res
			mu.Unlock()

			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, err
	}

	return result, nil
}
