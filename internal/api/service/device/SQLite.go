package device

import (
	"context"
	"goapi/internal/api/repository/models"
	"time"
)

// * Implementation of DeviceService for SQLite database *
type DeviceServiceSQLite struct {
	repo models.DeviceRepository
}

func NewDeviceServiceSQLite(repo models.DeviceRepository) *DeviceServiceSQLite {
	return &DeviceServiceSQLite{
		repo: repo,
	}
}

func (ds *DeviceServiceSQLite) Create(device *models.Device, ctx context.Context) error {

	if err := ds.Validate(device); err != nil {
		return DeviceError{Message: "Invalid device: " + err.Error()}
	}
	return ds.repo.Create(device, ctx)
}

func (ds *DeviceServiceSQLite) ReadOne(id string, ctx context.Context) (*models.Device, error) {

	device, err := ds.repo.ReadOne(id, ctx)
	if err != nil {
		return nil, err
	}

	return device, nil
}

func (ds *DeviceServiceSQLite) ReadMany(page int, rowsPerPage int, ctx context.Context) ([]*models.Device, error) {
	return ds.repo.ReadMany(page, rowsPerPage, ctx)
}

func (ds *DeviceServiceSQLite) Update(device *models.Device, ctx context.Context) (int64, error) {

	if err := ds.Validate(device); err != nil {
		return 0, DeviceError{Message: "Invalid device: " + err.Error()}
	}
	return ds.repo.Update(device, ctx)
}

func (ds *DeviceServiceSQLite) Delete(device *models.Device, ctx context.Context) (int64, error) {
	return ds.repo.Delete(device, ctx)
}

func (ds *DeviceServiceSQLite) Validate(device *models.Device) error {
	var errMsg string
	if device.ID == "" || len(device.ID) > 6 {
		errMsg += "ID is required and must be less than or equal to 6 characters. "
	}
	if len(device.Description) > 100 {
		errMsg += "Description must be less than 100 characters. "
	}
	_, err := time.Parse("2006-01-02T15:04:05Z", device.CreatedAt)
	if err != nil {
		errMsg += "CreatedAt must be in the format: 2021-01-01T12:00:00Z. "
	}
	if errMsg != "" {
		return DeviceError{Message: errMsg}
	}
	return nil
}
