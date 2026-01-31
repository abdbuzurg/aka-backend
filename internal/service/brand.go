package service

import (
	"aka-backend/internal/apperr"
	"aka-backend/internal/db/sqlc"
	"aka-backend/internal/dto"
	"context"
	"fmt"
)

func (s *Service) CreateBrand(ctx context.Context, req *dto.CreateBrandRequest) (*dto.BrandResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	createdBrand, err := s.store.CreateBrand(ctx, req.Name)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("CreateBrand(service) -> CreateBrand(repo) params %v: %w", req.Name, err))
	}

	return &dto.BrandResponse{
		ID:        createdBrand.ID,
		Name:      createdBrand.Name,
		CreatedAt: createdBrand.CreatedAt.Time,
		UpdatedAt: createdBrand.UpdatedAt.Time,
	}, nil
}

func (s *Service) UpdateBrand(ctx context.Context, req *dto.UpdateBrandRequest) (*dto.BrandResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	updateBrandArgs := sqlc.UpdateBrandParams{
		Name: req.Name,
		ID:   req.ID,
	}

	updatedBrand, err := s.store.UpdateBrand(ctx, updateBrandArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("UpdateBrand(service) -> UpdateBrand(repo) params %v: %w", updateBrandArgs, err))
	}

	return &dto.BrandResponse{
		ID:        updatedBrand.ID,
		Name:      updatedBrand.Name,
		CreatedAt: updatedBrand.CreatedAt.Time,
		UpdatedAt: updatedBrand.UpdatedAt.Time,
	}, nil
}

func (s *Service) DeleteBrand(ctx context.Context, id int64) error {
	if id <= 0 {
		return apperr.Validation("invalid id", map[string]string{
			"id": "id must be > 0",
		})
	}

	if err := s.store.Queries.DeleteBrand(ctx, id); err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return s.pgErrToAppErr(pgErr)
		}

		return apperr.Internal("internal error", fmt.Errorf("DeleteBrand(service) -> DeleteBrand(repo) params %v: %w", id, err))

	}

	return nil
}
