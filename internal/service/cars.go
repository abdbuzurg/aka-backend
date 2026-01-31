package service

import (
	"aka-backend/internal/apperr"
	"aka-backend/internal/db/sqlc"
	"aka-backend/internal/dto"
	"context"
	"fmt"
)

func (s *Service) CreateCar(ctx context.Context, req *dto.CreateCarRequest) (*dto.CarResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	createArgs := sqlc.CreateCarParams{
		BrandID:          req.BrandID,
		Name:             req.Name,
		Model:            req.Model,
		TransmissionType: req.TransmissionType,
		Configuration:    req.Configuration,
		DriveType:        req.DriveType,
	}

	createdCar, err := s.store.CreateCar(ctx, createArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("CreateCar(service) -> CreateCar(repo) params %v: %w", createArgs, err))
	}

	return &dto.CarResponse{
		BrandID: createdCar.BrandID,
		CarInformation: dto.CarInformation{
			ID:               createdCar.ID,
			Name:             createdCar.Name,
			Model:            createdCar.Model,
			TransmissionType: createdCar.TransmissionType,
			Configuration:    createdCar.Configuration,
			DriveType:        stringFromAny(createdCar.DriveType),
		},
		CreatedAt: createdCar.CreatedAt.Time,
		UpdatedAt: createdCar.UpdatedAt.Time,
	}, nil
}

func (s *Service) UpdateCar(ctx context.Context, req *dto.UpdateCarRequest) (*dto.CarResponse, error) {
	if err := s.validator.Struct(req); err != nil {
		return nil, apperr.ValidationFromValidator(err)
	}

	updateArgs := sqlc.UpdateCarParams{
		BrandID:          req.BrandID,
		Name:             req.Name,
		TransmissionType: req.TransmissionType,
		Configuration:    req.Configuration,
		DriveType:        req.DriveType,
		ID:               req.ID,
	}

	updatedCar, err := s.store.UpdateCar(ctx, updateArgs)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("UpdateCar(service) -> UpdateCar(repo) params %v: %w", updateArgs, err))
	}

	return &dto.CarResponse{
		BrandID: updatedCar.BrandID,
		CarInformation: dto.CarInformation{
			ID:               updatedCar.ID,
			Name:             updatedCar.Name,
			Model:            updatedCar.Model,
			TransmissionType: updatedCar.TransmissionType,
			Configuration:    updatedCar.Configuration,
			DriveType:        stringFromAny(updatedCar.DriveType),
		},
		CreatedAt: updatedCar.CreatedAt.Time,
		UpdatedAt: updatedCar.UpdatedAt.Time,
	}, nil
}

func (s *Service) DeleteCarByID(ctx context.Context, id int64) error {
	if id <= 0 {
		return apperr.Validation("invalid id", map[string]string{
			"id": "id must be > 0",
		})
	}

	if err := s.store.DeleteCarByID(ctx, id); err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return s.pgErrToAppErr(pgErr)
		}

		return apperr.Internal("internal error", fmt.Errorf("DeleteCarByID(service) -> DeleteCarByID(repo) params %v: %w", id, err))
	}

	return nil
}

func (s *Service) ListCars(ctx context.Context) ([]dto.CarResponse, error) {
	cars, err := s.store.ListCars(ctx)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("ListCars(service) -> ListCars(repo): %w", err))
	}

	responses := make([]dto.CarResponse, 0, len(cars))
	for _, car := range cars {
		responses = append(responses, dto.CarResponse{
			BrandID: car.BrandID,
			CarInformation: dto.CarInformation{
				ID:               car.ID,
				Name:             car.Name,
				Model:            car.Model,
				TransmissionType: car.TransmissionType,
				Configuration:    car.Configuration,
				DriveType:        stringFromAny(car.DriveType),
			},
			CreatedAt: car.CreatedAt.Time,
			UpdatedAt: car.UpdatedAt.Time,
		})
	}

	return responses, nil
}

func (s *Service) ListCarsByBrandID(ctx context.Context, brandID int64) ([]dto.CarResponse, error) {
	if brandID <= 0 {
		return nil, apperr.Validation("invalid brand_id", map[string]string{
			"brand_id": "brand_id must be > 0",
		})
	}

	cars, err := s.store.ListCarsByBrandID(ctx, brandID)
	if err != nil {
		if pgErr := s.asPgError(err); pgErr != nil {
			return nil, s.pgErrToAppErr(pgErr)
		}

		return nil, apperr.Internal("internal error", fmt.Errorf("ListCarsByBrandID(service) -> ListCarsByBrandID(repo) params %v: %w", brandID, err))
	}

	responses := make([]dto.CarResponse, 0, len(cars))
	for _, car := range cars {
		responses = append(responses, dto.CarResponse{

			BrandID: car.BrandID,
			CarInformation: dto.CarInformation{
				ID:               car.ID,
				Name:             car.Name,
				Model:            car.Model,
				TransmissionType: car.TransmissionType,
				Configuration:    car.Configuration,
				DriveType:        stringFromAny(car.DriveType),
			},
			CreatedAt: car.CreatedAt.Time,
			UpdatedAt: car.UpdatedAt.Time,
		})
	}

	return responses, nil
}
