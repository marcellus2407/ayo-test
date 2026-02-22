package service

import (
	"bola-api-xyz/internal/domain"
	"bola-api-xyz/internal/repository"
	"errors"
)

type CityService interface {
	Create(city *domain.City, cityRequest domain.CityRequest) error
	GetByID(id uint64) (*domain.City, error)
	Update(city *domain.City, cityRequest domain.CityRequest) error
	Delete(id uint64) error
	List() ([]*domain.City, error)
}

type cityService struct{}

func NewCityService() CityService {
	return &cityService{}
}

func (s *cityService) Create(city *domain.City, cityRequest domain.CityRequest) error {
	if cityRequest.Name == "" {
		return errors.New("city name is required")
	}
	return repository.CreateCity(city, cityRequest)
}

func (s *cityService) GetByID(id uint64) (*domain.City, error) {
	city, err := repository.GetCityByID(id)
	if err != nil {
		return nil, errors.New("city not found")
	}
	return city, nil
}

func (s *cityService) Update(city *domain.City, cityRequest domain.CityRequest) error {
	_, err := repository.GetCityByID(city.ID)
	if err != nil {
		return errors.New("city not found")
	}
	if cityRequest.Name == "" {
		return errors.New("city name is required")
	}
	return repository.UpdateCity(city, cityRequest)
}

func (s *cityService) Delete(id uint64) error {
	_, err := repository.GetCityByID(id)
	if err != nil {
		return errors.New("city not found")
	}
	return repository.DeleteCity(id)
}

func (s *cityService) List() ([]*domain.City, error) {
	return repository.ListCities()
}
