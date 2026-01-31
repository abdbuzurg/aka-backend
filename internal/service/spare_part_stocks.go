package service

import (
	"aka-backend/internal/apperr"
	"aka-backend/internal/db/sqlc"
	"aka-backend/internal/dto"
	"context"
	"fmt"
)

func (s *Service) UpsertSparePartStock(ctx context.Context, req *dto.UpsertSparePartStockRequest) (*dto.SparePartStockResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	upsertArgs := sqlc.UpsertSparePartStockParams{
		ServiceCenterID: req.ServiceCenterID,
		SparePartID:     req.SparePartID,
		Quantity:        req.Quantity,
	}

	sparePartStock, err := s.store.UpsertSparePartStock(ctx, upsertArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("UpsertSparePartStock(service) -> UpsertSparePartStock(repo) params %v: %w", upsertArgs, err))
	}

	return &dto.SparePartStockResponse{
		ID:              sparePartStock.ID,
		ServiceCenterID: sparePartStock.ServiceCenterID,
		SparePartID:     sparePartStock.SparePartID,
		Quantity:        sparePartStock.Quantity,
		CreatedAt:       sparePartStock.CreatedAt.Time,
		UpdatedAt:       sparePartStock.UpdatedAt.Time,
	}, nil
}
