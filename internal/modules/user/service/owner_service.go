package userService

import (
	"context"
	"fmt"
	"maps"

	userDomain "github.com/SoySergo/backend/internal/modules/user/domain"
	user "github.com/SoySergo/backend/internal/modules/user/repository"

	"go.uber.org/zap"
)

type OService struct {
	ownerRepo user.OwnerRepository
	logger    *zap.Logger
}

func NewOwnerService(ownerRepo user.OwnerRepository, logger *zap.Logger) userDomain.OwnerService {
	return &OService{ownerRepo: ownerRepo, logger: logger}
}

// GetOrCreateOwners получает или создает владельцев, возвращает маппинг EstateID -> OwnerID
func (s *OService) GetOrCreateOwners(ctx context.Context, owners []userDomain.OwnerEstateCreate) (map[uint64]int, error) {
	s.logger.Debug("start GetOrCreateOwners",
		zap.Int("ownersCount", len(owners)))
	// Результирующая карта соответствия EstateID -> OwnerID
	result := make(map[uint64]int)

	// Если нет владельцев, возвращаем пустую мапу
	if len(owners) == 0 {
		s.logger.Info("no owners provided to process")
		return result, nil
	}

	// Извлекаем информацию о владельцах для поиска
	ownerData := make([]userDomain.Owner, len(owners))
	estateIdByOwnerKey := make(map[string][]uint64)

	for i, owner := range owners {
		ownerData[i] = owner.Owner

		// Создаем ключ для сопоставления
		key := getOwnerKey(owner.Owner)
		estateIdByOwnerKey[key] = append(estateIdByOwnerKey[key], owner.EstateID)
	}

	s.logger.Debug("start GetOrCreateOwners",
		zap.Any("Owner DataLength: ", len(ownerData)))

	// Ищем существующих владельцев с телефонами
	existingOwners, err := s.ownerRepo.FindByNameAndPhone(ctx, ownerData)
	if err != nil {
		return nil, fmt.Errorf("error finding existing owners: %w", err)
	}
	s.logger.Debug("end FindByNameAndPhone",
		zap.Int("existingOwnersCount", len(existingOwners)))

	// Определяем, какие владельцы уже существуют
	ownersToCreate := make([]userDomain.Owner, 0)

	for _, owner := range ownerData {
		key := getOwnerKey(owner)

		if _, exists := existingOwners[key]; !exists {
			ownersToCreate = append(ownersToCreate, owner)
		}
	}
	s.logger.Debug("detected owners to create",
		zap.Int("ownersToCreateCount", len(ownersToCreate)),
		zap.Any("Owners to create: ", ownersToCreate),
	)

	// Создаем новых владельцев
	var newOwners map[string]int
	if len(ownersToCreate) > 0 {
		newOwners, err = s.ownerRepo.CreateOwners(ctx, ownersToCreate)
		if err != nil {
			return nil, fmt.Errorf("error creating new owners: %w", err)
		}

	} else {
		newOwners = make(map[string]int)
	}

	// Объединяем результаты и формируем итоговую карту
	// allOwners := make(map[string]uint64)
	// for k, v := range existingOwners {
	// 	allOwners[k] = v
	// }
	// for k, v := range newOwners {
	// 	allOwners[k] = v
	// }
	allOwners := make(map[string]int)
	maps.Copy(allOwners, existingOwners)
	maps.Copy(allOwners, newOwners)

	// Заполняем результат, сопоставляя EstateID и OwnerID
	for ownerKey, estateIDs := range estateIdByOwnerKey {
		if ownerID, exists := allOwners[ownerKey]; exists {
			for _, v := range estateIDs {
				result[v] = ownerID
			}

		} else {
			s.logger.Warn("owner not found in results", zap.String("ownerKey", ownerKey))
		}
	}

	return result, nil
}

// getOwnerKey генерирует уникальный ключ для владельца
func getOwnerKey(owner userDomain.Owner) string {
	if owner.Phone != "" {
		return fmt.Sprintf("%s:%s", owner.Name, owner.Phone)
	}
	return fmt.Sprintf("%s:", owner.Name) // Без телефона
}

func (s *OService) GetPhone(ctx context.Context, id int) (string, error) {
	return s.ownerRepo.GetPhone(ctx, id)
}

func (s *OService) GetOwner(ctx context.Context, id int) (*userDomain.OwnerShortInfo, error) {
	return s.ownerRepo.GetOwner(ctx, id)
}
