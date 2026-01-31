package service

import (
	"aka-backend/internal/apperr"
	"aka-backend/internal/db/sqlc"
	"aka-backend/internal/dto"
	"context"
	"fmt"
)

func (s *Service) CreateService(ctx context.Context, req *dto.CreateServiceRequest) (*dto.ServiceResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	createArgs := sqlc.CreateServiceParams{
		BrandID: req.BrandID,
		Name:    req.Name,
	}

	createdService, err := s.store.CreateService(ctx, createArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("CreateService(service) -> CreateService(repo) params %v: %w", createArgs, err))
	}

	return &dto.ServiceResponse{
		ID:      createdService.ID,
		BrandID: createdService.BrandID,
		ServiceInformation: dto.ServiceInformation{
			Name: createdService.Name,
		},
		CreatedAt: createdService.CreatedAt.Time,
		UpdatedAt: createdService.UpdatedAt.Time,
	}, nil
}

func (s *Service) UpdateService(ctx context.Context, req *dto.UpdateServiceRequest) (*dto.ServiceResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	updateArgs := sqlc.UpdateServiceParams{
		BrandID: req.BrandID,
		Name:    req.Name,
		ID:      req.ID,
	}

	updatedService, err := s.store.UpdateService(ctx, updateArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("UpdateService(service) -> UpdateService(repo) params %v: %w", updateArgs, err))
	}

	return &dto.ServiceResponse{
		ID:      updatedService.ID,
		BrandID: updatedService.BrandID,
		ServiceInformation: dto.ServiceInformation{
			Name: updatedService.Name,
		},
		CreatedAt: updatedService.CreatedAt.Time,
		UpdatedAt: updatedService.UpdatedAt.Time,
	}, nil
}

func (s *Service) DeleteService(ctx context.Context, id int64) error {
	if id <= 0 {
		return apperr.Validation("invalid id", map[string]string{
			"id": "id must be > 0",
		})
	}

	if err := s.store.DeleteService(ctx, id); err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return s.pgErrToAppErr(pgErr)
		}

		return apperr.Internal("internal error", fmt.Errorf("DeleteService(service) -> DeleteService(repo) params %v: %w", id, err))
	}

	return nil
}
