package service

import (
	"aka-backend/internal/apperr"
	"aka-backend/internal/db/sqlc"
	"aka-backend/internal/dto"
	"context"
	"fmt"
)

func (s *Service) CreateSparePart(ctx context.Context, req *dto.CreateSparePartRequest) (*dto.SparePartResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	createArgs := sqlc.CreateSparePartParams{
		BrandID: req.BrandID,
		Name:    req.Name,
	}

	createdSparePart, err := s.store.CreateSparePart(ctx, createArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("CreateSparePart(service) -> CreateSparePart(repo) params %v: %w", createArgs, err))
	}

	return &dto.SparePartResponse{
		ID:      createdSparePart.ID,
		BrandID: createdSparePart.BrandID,
		SparePartInformation: dto.SparePartInformation{
			Name: createdSparePart.Name,
		},
		CreatedAt: createdSparePart.CreatedAt.Time,
		UpdatedAt: createdSparePart.UpdatedAt.Time,
	}, nil
}

func (s *Service) UpdateSparePart(ctx context.Context, req *dto.UpdateSparePartRequest) (*dto.SparePartResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	updateArgs := sqlc.UpdateSparePartParams{
		BrandID: req.BrandID,
		Name:    req.Name,
		ID:      req.ID,
	}

	updatedSparePart, err := s.store.UpdateSparePart(ctx, updateArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("UpdateSparePart(service) -> UpdateSparePart(repo) params %v: %w", updateArgs, err))
	}

	return &dto.SparePartResponse{
		ID:      updatedSparePart.ID,
		BrandID: updatedSparePart.BrandID,
		SparePartInformation: dto.SparePartInformation{
			Name: updatedSparePart.Name,
		},
		CreatedAt: updatedSparePart.CreatedAt.Time,
		UpdatedAt: updatedSparePart.UpdatedAt.Time,
	}, nil
}

func (s *Service) DeleteSparePart(ctx context.Context, id int64) error {
	if id <= 0 {
		return apperr.Validation("invalid id", map[string]string{
			"id": "id must be > 0",
		})
	}

	if err := s.store.DeleteSparePart(ctx, id); err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return s.pgErrToAppErr(pgErr)
		}

		return apperr.Internal("internal error", fmt.Errorf("DeleteSparePart(service) -> DeleteSparePart(repo) params %v: %w", id, err))
	}

	return nil
}
