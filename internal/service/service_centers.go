package service

import (
	"aka-backend/internal/apperr"
	"aka-backend/internal/db/sqlc"
	"aka-backend/internal/dto"
	"context"
	"fmt"
)

func (s *Service) CreateServiceCenter(ctx context.Context, req *dto.CreateServiceCenterRequest) (*dto.ServiceCenterResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	createArgs := sqlc.CreateServiceCenterParams{
		BrandID:     req.BrandID,
		Name:        req.Name,
		Address:     req.Address,
		PhoneNumber: req.PhoneNumber,
	}

	createdServiceCenter, err := s.store.CreateServiceCenter(ctx, createArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("CreateServiceCenter(service) -> CreateServiceCenter(repo) params %v: %w", createArgs, err))
	}

	return &dto.ServiceCenterResponse{
		ID:          createdServiceCenter.ID,
		BrandID:     createdServiceCenter.BrandID,
		Name:        createdServiceCenter.Name,
		Address:     createdServiceCenter.Address,
		PhoneNumber: createdServiceCenter.PhoneNumber,
		CreatedAt:   createdServiceCenter.CreatedAt.Time,
		UpdatedAt:   createdServiceCenter.UpdatedAt.Time,
	}, nil
}

func (s *Service) UpdateServiceCenter(ctx context.Context, req *dto.UpdateServiceCenterRequest) (*dto.ServiceCenterResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	updateArgs := sqlc.UpdateServiceCenterParams{
		BrandID:     req.BrandID,
		Name:        req.Name,
		Address:     req.Address,
		PhoneNumber: req.PhoneNumber,
		ID:          req.ID,
	}

	updatedServiceCenter, err := s.store.UpdateServiceCenter(ctx, updateArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("UpdateServiceCenter(service) -> UpdateServiceCenter(repo) params %v: %w", updateArgs, err))
	}

	return &dto.ServiceCenterResponse{
		ID:          updatedServiceCenter.ID,
		BrandID:     updatedServiceCenter.BrandID,
		Name:        updatedServiceCenter.Name,
		Address:     updatedServiceCenter.Address,
		PhoneNumber: updatedServiceCenter.PhoneNumber,
		CreatedAt:   updatedServiceCenter.CreatedAt.Time,
		UpdatedAt:   updatedServiceCenter.UpdatedAt.Time,
	}, nil
}

func (s *Service) DeleteServiceCenter(ctx context.Context, id int64) error {
	if id <= 0 {
		return apperr.Validation("invalid id", map[string]string{
			"id": "id must be > 0",
		})
	}

	if err := s.store.DeleteServiceCenter(ctx, id); err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return s.pgErrToAppErr(pgErr)
		}

		return apperr.Internal("internal error", fmt.Errorf("DeleteServiceCenter(service) -> DeleteServiceCenter(repo) params %v: %w", id, err))
	}

	return nil
}
