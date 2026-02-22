package repository

import (
	"bola-api-xyz/internal/config"
	"bola-api-xyz/internal/domain"
	"bola-api-xyz/internal/helper"
	"errors"
)

func CreateCity(city *domain.City, cityRequest domain.CityRequest) error {
	result, err := config.DB.Exec(
		"INSERT INTO cities (name) VALUES (?)",
		cityRequest.Name,
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}
	city.ID = uint64(id)

	fullCity, err := GetCityByID(city.ID)
	if err != nil {
		return err
	}
	city.Name = fullCity.Name
	city.CreatedAt = fullCity.CreatedAt
	city.UpdatedAt = fullCity.UpdatedAt
	city.DeletedAt = fullCity.DeletedAt

	return nil
}

func GetCityByID(id uint64) (*domain.City, error) {
	row := config.DB.QueryRow(
		"SELECT id, name, created_at, updated_at, deleted_at FROM cities WHERE id = ? AND deleted_at IS NULL",
		id,
	)

	var city domain.City
	var createdAtStr, updatedAtStr string
	var deletedAtStr *string

	err := row.Scan(&city.ID, &city.Name, &createdAtStr, &updatedAtStr, &deletedAtStr)
	if err != nil {
		return nil, errors.New("city not found")
	}

	city.CreatedAt, err = helper.ParseDate1(createdAtStr)
	city.UpdatedAt, err = helper.ParseDate1(updatedAtStr)
	if deletedAtStr != nil {
		t, err := helper.ParseDate1(*deletedAtStr)
		if err != nil {
			return nil, err
		}
		city.DeletedAt = &t
	}

	return &city, nil
}

func UpdateCity(city *domain.City, cityRequest domain.CityRequest) error {
	_, err := config.DB.Exec(
		"UPDATE cities SET name = ?, updated_at = CURRENT_TIMESTAMP WHERE id = ? AND deleted_at IS NULL",
		cityRequest.Name, city.ID,
	)
	if err != nil {
		return err
	}

	updatedCity, err := GetCityByID(city.ID)
	if err != nil {
		return err
	}

	city.Name = updatedCity.Name
	city.CreatedAt = updatedCity.CreatedAt
	city.UpdatedAt = updatedCity.UpdatedAt
	city.DeletedAt = updatedCity.DeletedAt

	return nil
}

func DeleteCity(id uint64) error {
	_, err := config.DB.Exec(
		"UPDATE cities SET deleted_at = CURRENT_TIMESTAMP WHERE id = ? AND deleted_at IS NULL",
		id,
	)
	return err
}

func ListCities() ([]*domain.City, error) {
	rows, err := config.DB.Query(
		"SELECT id, name, created_at, updated_at, deleted_at FROM cities WHERE deleted_at IS NULL",
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cities := []*domain.City{}
	for rows.Next() {
		city := &domain.City{}
		var createdAtStr, updatedAtStr string
		var deletedAtStr *string

		if err := rows.Scan(&city.ID, &city.Name, &createdAtStr, &updatedAtStr, &deletedAtStr); err != nil {
			return nil, err
		}

		city.CreatedAt, err = helper.ParseDate1(createdAtStr)
		city.UpdatedAt, err = helper.ParseDate1(updatedAtStr)

		if deletedAtStr != nil {
			t, err := helper.ParseDate1(*deletedAtStr)
			if err != nil {
				return nil, err
			}
			city.DeletedAt = &t
		}

		cities = append(cities, city)
	}

	return cities, nil
}
