package location

import (
	"fmt"
	"math"
	"strconv"

	locationDomainUtils "github.com/SoySergo/backend/internal/modules/location/domain/utils"
)

// ZXYToTileBounds конвертирует координаты тайла (z, x, y) в географические границы
func ZXYToTileBounds(z, x, y int) locationDomainUtils.TileBounds {
	n := math.Pow(2.0, float64(z)) // 2^z

	// Вычисляем долготу (простая линейная конвертация)
	minLon := float64(x)/n*360.0 - 180.0
	maxLon := float64(x+1)/n*360.0 - 180.0

	// Вычисляем широту (используем формулу Web Mercator)
	maxLat := tile2Lat(float64(y), z)
	minLat := tile2Lat(float64(y+1), z)

	return locationDomainUtils.TileBounds{
		MinX: minLon,
		MinY: minLat,
		MaxX: maxLon,
		MaxY: maxLat,
	}
}

// tile2Lat конвертирует Y координату тайла в широту
func tile2Lat(y float64, z int) float64 {
	nI := 1 << z
	n := float64(nI)
	latRad := math.Atan(math.Sinh(math.Pi * (1 - 2*y/n)))
	return latRad * 180.0 / math.Pi
}

// TileBoundsFromZXY - удобная функция для создания TileBounds из строковых параметров
func TileBoundsFromZXY(zStr, xStr, yStr string) (locationDomainUtils.TileBounds, error) {
	z, err := strconv.Atoi(zStr)
	if err != nil {
		return locationDomainUtils.TileBounds{}, fmt.Errorf("invalid z parameter: %w", err)
	}

	x, err := strconv.Atoi(xStr)
	if err != nil {
		return locationDomainUtils.TileBounds{}, fmt.Errorf("invalid x parameter: %w", err)
	}

	y, err := strconv.Atoi(yStr)
	if err != nil {
		return locationDomainUtils.TileBounds{}, fmt.Errorf("invalid y parameter: %w", err)
	}

	return ZXYToTileBounds(z, x, y), nil
}
