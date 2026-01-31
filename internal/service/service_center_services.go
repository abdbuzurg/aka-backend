package service

import (
	"aka-backend/internal/apperr"
	"aka-backend/internal/db/sqlc"
	"aka-backend/internal/dto"
	"context"
	"fmt"
)

func (s *Service) CreateServiceBindingToServiceCenter(ctx context.Context, req *dto.CreateServiceBindingToServiceCenterRequest) (*dto.ServiceCenterServiceResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	createArgs := sqlc.CreateServiceBindingToServiceCenterParams{
		ServiceCenterID: req.ServiceCenterID,
		ServiceID:       req.ServiceID,
		BrandID:         req.BrandID,
	}

	createdBinding, err := s.store.CreateServiceBindingToServiceCenter(ctx, createArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("CreateServiceBindingToServiceCenter(service) -> CreateServiceBindingToServiceCenter(repo) params %v: %w", createArgs, err))
	}

	return &dto.ServiceCenterServiceResponse{
		ID:              createdBinding.ID,
		ServiceCenterID: createdBinding.ServiceCenterID,
		ServiceID:       createdBinding.ServiceID,
		BrandID:         createdBinding.BrandID,
		CreatedAt:       createdBinding.CreatedAt.Time,
		UpdatedAt:       createdBinding.UpdatedAt.Time,
	}, nil
}

func (s *Service) DeleteServiceBindingToServiceCenter(ctx context.Context, id int64) error {
	if id <= 0 {
		return apperr.Validation("invalid id", map[string]string{
			"id": "id must be > 0",
		})
	}

	if err := s.store.DeleteServiceBindingToServiceCenter(ctx, id); err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return s.pgErrToAppErr(pgErr)
		}

		return apperr.Internal("internal error", fmt.Errorf("DeleteServiceBindingToServiceCenter(service) -> DeleteServiceBindingToServiceCenter(repo) params %v: %w", id, err))
	}

	return nil
}
